import { createElement, css } from '@jadis/core';
import { confirmDialog, JlButton, JlCard, JlListItem } from '@syware/jlib';

import { BASE_STYLES, ScElement } from '../../base/sc-element';
import { TOKEN_WRITTEN, tokenLine } from '../../lib/tokens-view';
import { removeProjectToken, setProjectToken } from '../../services/tokens';
import styles from './sc-project-tokens.css?inline';
import { ScTokenDialog } from './sc-token-dialog';

import type { Project, ProjectToken } from '../../../../shared/protocol/project.schema';

const NOTE = `A token is the password git keeps in ~/.git-credentials for an address, as your own git uses it: swcode reads it there each time, so the one git has is the one used. A server’s headers and environment write it ${TOKEN_WRITTEN}, and this project’s sessions’ sandboxed commands see that login, and no other.`;
const NONE = 'No token yet.';
const REMOVED = 'Its servers no longer get it, and the sessions’ commands no longer see its login.';

/**
 * A project's tokens, in its Config's MCP servers section: each with whose login it is and the servers that name it, a
 * button that changes it and one that removes it; under them, the button that adds one.
 */
export class ScProjectTokens extends ScElement {
  static readonly selector = 'sc-project-tokens';

  readonly project = this.useChange<Project | undefined>(undefined, () => this.render());

  private readonly _refs = this.useRefs((ref) => ({
    add: ref<JlButton>('.add'),
    dialog: ref(ScTokenDialog),
    none: ref('.none'),
    rows: ref('.rows'),
  }));

  templateHtml(): Node {
    return (
      <JlCard class="tokens" heading="Tokens" description={NOTE}>
        <div class="rows" />
        <p class="none">{NONE}</p>
        <div class="actions">
          <JlButton class="add" icon="plus" label="Add a token" />
        </div>
        <ScTokenDialog />
      </JlCard>
    );
  }

  templateCss(): string {
    return css`${BASE_STYLES}${styles}`;
  }

  onConnect(): void {
    this._refs.add.events.register('press', () => this.openDialog(undefined));
    this._refs.dialog.events.register('save', ({ token, replaces }) => this.save(token, replaces));
    this.render();
  }

  private render(): void {
    const tokens = this.project.get()?.tokens ?? [];
    if (!this.isConnected) {
      return;
    }
    this._refs.rows.replaceChildren(...tokens.map((token) => this.rowNode(token)));
    this._refs.rows.hidden = tokens.length === 0;
    this._refs.none.hidden = tokens.length > 0;
  }

  /** A token and its own buttons: jlib's events do not bubble, so each button knows its token. */
  private rowNode(token: ProjectToken): Node {
    const end = createElement('div', { attrs: { class: 'end', slot: 'end' } });
    const change = createElement(JlButton, {
      attrs: { class: 'change' },
      props: { hint: `Change ${token.name}`, icon: 'pencil', size: 'sm', variant: 'ghost' },
    });
    change.events.register('press', () => this.openDialog(token));
    const remove = createElement(JlButton, {
      attrs: { class: 'remove' },
      props: { hint: `Remove ${token.name}`, icon: 'trash', size: 'sm', variant: 'ghost' },
    });
    remove.events.register('press', () => void this.askToRemove(token.name));
    end.append(change, remove);
    const item = createElement(JlListItem, {
      attrs: { class: 'token' },
      props: {
        description: tokenLine(token, this.project.get()?.mcpServers ?? []),
        heading: token.name,
        icon: 'key-round',
      },
    });
    item.append(end);
    return item;
  }

  private openDialog(token: ProjectToken | undefined): void {
    const taken = (this.project.get()?.tokens ?? [])
      .map((each) => each.name)
      .filter((name) => name !== token?.name);
    this._refs.dialog.edit(token, taken);
  }

  private save(token: ProjectToken, replaces: string | undefined): void {
    const projectId = this.project.get()?.id;
    if (projectId === undefined) {
      return;
    }
    setProjectToken(projectId, token, replaces);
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
    removeProjectToken(projectId, name);
  }
}

ScProjectTokens.register();
