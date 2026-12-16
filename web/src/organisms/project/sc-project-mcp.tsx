import { createElement, css } from '@jadis/core';
import { confirmDialog, JlAlert, JlBadge, JlButton, JlCard, JlListItem } from '@syware/jlib';

import { BASE_STYLES, ScElement } from '../../base/sc-element';
import { anyStarting, configLine, SERVER_STATES, serverLine, statusOf } from '../../lib/mcp-view';
import { reachServersAgain, readServers, removeProjectMcpServer, setProjectMcpServer } from '../../services/mcp';
import { ScMcpServerDialog } from './sc-mcp-server-dialog';
import styles from './sc-project-mcp.css?inline';

import type { McpServerConfig, McpStatus, Project } from '../../../../shared/protocol/project.schema';

const NOTE =
  'The main agent of this project’s sessions has the tools of these servers beside its own, and asks before it calls one. A program runs on the project’s host, in its folder; an address is reached from the computer swcode runs on.';
const NONE = 'No MCP server yet.';
const UNREACHABLE = 'The daemon did not answer.';
const REMOVED = 'Its tools leave the project’s sessions from their next turn.';
// How long before the list is read again while a server is still being reached.
const STARTING_POLL_MS = 1500;

/**
 * A project's MCP servers, in its Config's MCP servers section: each with where it stands, a button that changes it and
 * one that removes it; under them, the buttons that add one and start them all again. It reads where they stand,
 * which starts them, while its section is in view.
 */
export class ScProjectMcp extends ScElement {
  static readonly selector = 'sc-project-mcp';

  readonly project = this.useChange<Project | undefined>(undefined, () => this.projectChanged());

  /** Whether its section is in view. */
  readonly active = this.useChange(false, (active) => (active ? void this.load() : this.stopPolling()));

  // Where the servers stood when last asked, and the project asked about.
  private _status: { projectId: string; status: McpStatus } | undefined;
  // The project and servers the rows show: a change of them only is read again.
  private _shown = '';
  private _poll: ReturnType<typeof setTimeout> | undefined;

  private readonly _refs = this.useRefs((ref) => ({
    add: ref<JlButton>('.add'),
    again: ref<JlButton>('.again'),
    dialog: ref(ScMcpServerDialog),
    feedback: ref(JlAlert),
    none: ref('.none'),
    rows: ref('.rows'),
  }));

  templateHtml(): Node {
    return (
      <JlCard class="servers" heading="MCP servers" description={NOTE}>
        <JlAlert tone="danger" hidden />
        <div class="rows" />
        <p class="none">{NONE}</p>
        <div class="actions">
          <JlButton class="add" icon="plus" label="Add a server" />
          <JlButton class="again" icon="refresh" variant="ghost" label="Start them again" />
        </div>
        <ScMcpServerDialog />
      </JlCard>
    );
  }

  templateCss(): string {
    return css`${BASE_STYLES}${styles}`;
  }

  onConnect(): void {
    this._refs.add.events.register('press', () => this.openDialog(undefined));
    this._refs.again.events.register('press', () => void this.reachAgain());
    this._refs.dialog.events.register('save', ({ server, replaces }) => this.save(server, replaces));
    this.render();
    if (this.active.get()) {
      void this.load();
    }
  }

  onDisconnect(): void {
    this.stopPolling();
  }

  /** The project's servers or tokens changed, or another project shows: their rows, and where they stand read again. */
  private projectChanged(): void {
    const project = this.project.get();
    // Its tokens too: a server that names one is reached again when they change.
    const shown =
      project === undefined
        ? ''
        : `${project.id}\n${JSON.stringify(project.mcpServers ?? [])}\n${JSON.stringify(project.tokens ?? [])}`;
    if (shown === this._shown) {
      return;
    }
    this._shown = shown;
    this.render();
    if (this.active.get()) {
      void this.load();
    }
  }

  private async load(): Promise<void> {
    const projectId = this.project.get()?.id;
    if (projectId === undefined) {
      return;
    }
    this.showStatus(projectId, await readServers(projectId));
  }

  private async reachAgain(): Promise<void> {
    const projectId = this.project.get()?.id;
    if (projectId === undefined) {
      return;
    }
    this._refs.again.loading.set(true);
    const status = await reachServersAgain(projectId);
    this._refs.again.loading.set(false);
    this.showStatus(projectId, status);
  }

  private stopPolling(): void {
    clearTimeout(this._poll);
    this._poll = undefined;
  }

  /** Where the servers stand; read again shortly while one is still being reached. Another project's is dropped. */
  private showStatus(projectId: string, status: McpStatus | undefined): void {
    this.stopPolling();
    if (!this.isConnected || this.project.get()?.id !== projectId) {
      return;
    }
    this._refs.feedback.description.set(status === undefined ? UNREACHABLE : '');
    this._refs.feedback.hidden = status !== undefined;
    this._status = status === undefined ? this._status : { projectId, status };
    this.render();
    if (status !== undefined && this.active.get() && anyStarting(status.servers)) {
      this._poll = setTimeout(() => void this.load(), STARTING_POLL_MS);
    }
  }

  private render(): void {
    const servers = this.project.get()?.mcpServers ?? [];
    if (!this.isConnected) {
      return;
    }
    this._refs.rows.replaceChildren(...servers.map((server) => this.rowNode(server)));
    this._refs.rows.hidden = servers.length === 0;
    this._refs.none.hidden = servers.length > 0;
    this._refs.again.hidden = servers.length === 0;
  }

  /** Where the shown project's servers stood when last asked: nothing for another project's. */
  private shownStatus(): McpStatus | undefined {
    return this._status?.projectId === this.project.get()?.id ? this._status?.status : undefined;
  }

  /** A server and its own buttons: jlib's events do not bubble, so each button knows its server. */
  private rowNode(server: McpServerConfig): Node {
    const status = statusOf(this.shownStatus(), server.name);
    const end = createElement('div', { attrs: { class: 'end', slot: 'end' } });
    if (status !== undefined) {
      const state = SERVER_STATES[status.state];
      end.append(createElement(JlBadge, { props: { label: state.label, tone: state.tone } }));
    }
    const change = createElement(JlButton, {
      attrs: { class: 'change' },
      props: { hint: `Change ${server.name}`, icon: 'pencil', size: 'sm', variant: 'ghost' },
    });
    change.events.register('press', () => this.openDialog(server));
    const remove = createElement(JlButton, {
      attrs: { class: 'remove' },
      props: { hint: `Remove ${server.name}`, icon: 'trash', size: 'sm', variant: 'ghost' },
    });
    remove.events.register('press', () => void this.askToRemove(server.name));
    end.append(change, remove);
    const item = createElement(JlListItem, {
      attrs: { class: 'server' },
      props: {
        description: status === undefined ? configLine(server) : serverLine(status),
        heading: server.name,
        icon: 'plug',
      },
    });
    item.append(end);
    return item;
  }

  private openDialog(server: McpServerConfig | undefined): void {
    const taken = (this.project.get()?.mcpServers ?? [])
      .map((each) => each.name)
      .filter((name) => name !== server?.name);
    this._refs.dialog.edit(server, taken);
  }

  private save(server: McpServerConfig, replaces: string | undefined): void {
    const projectId = this.project.get()?.id;
    if (projectId === undefined) {
      return;
    }
    setProjectMcpServer(projectId, server, replaces);
    this._refs.dialog.close();
  }

  private async askToRemove(name: string): Promise<void> {
    const projectId = this.project.get()?.id;
    const confirmed = await confirmDialog({
      confirmLabel: 'Remove',
      heading: `Remove ${name}?`,
      text: REMOVED,
      tone: 'danger',
    });
    if (!confirmed || projectId === undefined) {
      return;
    }
    removeProjectMcpServer(projectId, name);
  }
}

ScProjectMcp.register();
