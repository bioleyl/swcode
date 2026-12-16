import { css } from '@jadis/core';
import { JlAlert, JlButton, JlDialog, JlField, JlInput, JlSegmented, JlTextarea } from '@syware/jlib';

import { MAX_MCP_SERVER_NAME } from '../../../../shared/protocol/project.schema';
import { BASE_STYLES, ScElement } from '../../base/sc-element';
import { formOf, SERVER_KINDS, serverOf } from '../../lib/mcp-view';
import styles from './sc-mcp-server-dialog.css?inline';

import type { McpServerConfig } from '../../../../shared/protocol/project.schema';
import type { McpServerForm, McpServerKind } from '../../types/mcp.types';

const NAME_HINT = 'The model calls its tools mcp_<name>_<tool>.';
const COMMAND_HINT = 'Started on the project’s host, in its folder: npx, uvx, or a path there.';
const ARGS_HINT = 'One a line.';
const ENV_HINT = 'NAME=value, one a line, on top of the host’s own environment.';
const URL_HINT = 'Reached from the computer swcode runs on.';
const HEADERS_HINT = 'Name: value, one a line, such as Authorization: Bearer …';
const ARGS_PLACEHOLDER = '-y\n@modelcontextprotocol/server-filesystem\n.';
const TEXT_ROWS = 3;

/**
 * Adds an MCP server to a project or changes one: a program started on the project's host with its arguments and
 * environment, or an address with its headers. `save` gives the server, and the name of the one it replaces (nothing
 * for a new one); the list sends it and closes the dialog.
 */
export class ScMcpServerDialog extends ScElement {
  static readonly selector = 'sc-mcp-server-dialog';

  readonly events = this.useEvents<{ save: { server: McpServerConfig; replaces?: string } }>();

  // The server changed, nothing for a new one; the names of the project's others.
  private _replaces: string | undefined;
  private _taken: readonly string[] = [];

  private readonly _refs = this.useRefs((ref) => ({
    address: ref('.address'),
    args: ref<JlTextarea>('.args'),
    cancel: ref<JlButton>('.cancel'),
    command: ref<JlInput>('.command'),
    dialog: ref(JlDialog),
    env: ref<JlTextarea>('.env'),
    headers: ref<JlTextarea>('.headers'),
    kind: ref<JlSegmented<McpServerKind>>('.kind'),
    name: ref<JlInput>('.name'),
    problem: ref(JlAlert),
    program: ref('.program'),
    save: ref<JlButton>('.save'),
    url: ref<JlInput>('.url'),
  }));

  templateHtml(): Node {
    return (
      <JlDialog heading="MCP server">
        <div class="body">
          <JlField label="Name" hint={NAME_HINT}>
            <JlInput class="name" autocomplete="off" placeholder="files" maxlength={String(MAX_MCP_SERVER_NAME)} />
          </JlField>
          <JlSegmented<McpServerKind> class="kind" block label="What it is" options={SERVER_KINDS} />
          <div class="program">
            <JlField label="Command" hint={COMMAND_HINT}>
              <JlInput class="command" autocomplete="off" placeholder="npx" />
            </JlField>
            <JlField label="Arguments" hint={ARGS_HINT}>
              <JlTextarea class="args" rows={TEXT_ROWS} placeholder={ARGS_PLACEHOLDER} />
            </JlField>
            <JlField label="Environment" hint={ENV_HINT}>
              <JlTextarea class="env" rows={TEXT_ROWS} placeholder="API_KEY=…" />
            </JlField>
          </div>
          <div class="address" hidden>
            <JlField label="Address" hint={URL_HINT}>
              <JlInput class="url" type="url" autocomplete="off" placeholder="https://example.com/mcp" />
            </JlField>
            <JlField label="Headers" hint={HEADERS_HINT}>
              <JlTextarea class="headers" rows={TEXT_ROWS} />
            </JlField>
          </div>
          <JlAlert tone="danger" hidden />
        </div>
        <JlButton slot="actions" class="cancel" label="Cancel" />
        <JlButton slot="actions" class="save" variant="primary" label="Save" />
      </JlDialog>
    );
  }

  templateCss(): string {
    return css`${BASE_STYLES}${styles}`;
  }

  onConnect(): void {
    this._refs.cancel.events.register('press', () => this.close());
    this._refs.save.events.register('press', () => this.submit());
    this._refs.kind.events.register('change', (kind) => this.showKind(kind));
  }

  /** Opens on a server to change, or empty for a new one (`taken`: the names of the project's other servers). */
  edit(server: McpServerConfig | undefined, taken: readonly string[]): void {
    this._replaces = server?.name;
    this._taken = taken;
    this._refs.dialog.heading.set(server === undefined ? 'Add an MCP server' : `Change ${server.name}`);
    this.fill(formOf(server));
    this.refuse('');
    this._refs.dialog.show();
  }

  close(): void {
    this._refs.dialog.close();
  }

  private fill(form: McpServerForm): void {
    this._refs.name.value.set(form.name);
    this._refs.kind.value.set(form.kind);
    this._refs.command.value.set(form.command);
    this._refs.args.value.set(form.args);
    this._refs.env.value.set(form.env);
    this._refs.url.value.set(form.url);
    this._refs.headers.value.set(form.headers);
    this.showKind(form.kind);
  }

  private showKind(kind: McpServerKind | ''): void {
    this._refs.program.hidden = kind === 'address';
    this._refs.address.hidden = kind !== 'address';
  }

  private refuse(problem: string): void {
    this._refs.problem.description.set(problem);
    this._refs.problem.hidden = problem === '';
  }

  private formRead(): McpServerForm {
    return {
      args: this._refs.args.value.get(),
      command: this._refs.command.value.get(),
      env: this._refs.env.value.get(),
      headers: this._refs.headers.value.get(),
      kind: this._refs.kind.value.get() === 'address' ? 'address' : 'program',
      name: this._refs.name.value.get(),
      url: this._refs.url.value.get(),
    };
  }

  private submit(): void {
    const read = serverOf(this.formRead(), this._taken);
    if (!read.ok) {
      this.refuse(read.problem);
      return;
    }
    this.events.emit('save', {
      server: read.server,
      ...(this._replaces === undefined ? {} : { replaces: this._replaces }),
    });
  }
}

ScMcpServerDialog.register();
