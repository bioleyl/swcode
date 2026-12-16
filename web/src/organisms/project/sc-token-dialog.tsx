import { css } from '@jadis/core';
import { JlAlert, JlButton, JlDialog, JlField, JlInput } from '@syware/jlib';

import { MAX_TOKEN_NAME } from '../../../../shared/protocol/project.schema';
import { BASE_STYLES, ScElement } from '../../base/sc-element';
import { TOKEN_WRITTEN, tokenFormOf, tokenOf } from '../../lib/tokens-view';
import styles from './sc-token-dialog.css?inline';

import type { ProjectToken } from '../../../../shared/protocol/project.schema';

const NAME_HINT = `A server’s headers and environment write it ${TOKEN_WRITTEN}, such as Authorization: Bearer ${TOKEN_WRITTEN}.`;
const ADDRESS_HINT =
  'The address git keeps the login for in ~/.git-credentials: its password is the token. swcode reads it there each time it needs it.';

/**
 * Adds a token to a project or changes one: a name, and the address whose login git keeps. `save` gives the token, and
 * the name of the one it replaces (nothing for a new one); the list sends it and closes the dialog.
 */
export class ScTokenDialog extends ScElement {
  static readonly selector = 'sc-token-dialog';

  readonly events = this.useEvents<{ save: { token: ProjectToken; replaces?: string } }>();

  // The token changed, nothing for a new one; the names of the project's others.
  private _replaces: string | undefined;
  private _taken: readonly string[] = [];

  private readonly _refs = this.useRefs((ref) => ({
    address: ref<JlInput>('.address'),
    cancel: ref<JlButton>('.cancel'),
    dialog: ref(JlDialog),
    name: ref<JlInput>('.name'),
    problem: ref(JlAlert),
    save: ref<JlButton>('.save'),
  }));

  templateHtml(): Node {
    return (
      <JlDialog heading="Token">
        <div class="body">
          <JlField label="Name" hint={NAME_HINT}>
            <JlInput
              class="name"
              autocomplete="off"
              placeholder="AILAB_TOKEN"
              maxlength={String(MAX_TOKEN_NAME)}
            />
          </JlField>
          <JlField label="Address" hint={ADDRESS_HINT}>
            <JlInput class="address" type="url" autocomplete="off" placeholder="https://git.example.com" />
          </JlField>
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
  }

  /** Opens on a token to change, or empty for a new one (`taken`: the names of the project's other tokens). */
  edit(token: ProjectToken | undefined, taken: readonly string[]): void {
    this._replaces = token?.name;
    this._taken = taken;
    this._refs.dialog.heading.set(token === undefined ? 'Add a token' : `Change ${token.name}`);
    const form = tokenFormOf(token);
    this._refs.name.value.set(form.name);
    this._refs.address.value.set(form.address);
    this.refuse('');
    this._refs.dialog.show();
  }

  close(): void {
    this._refs.dialog.close();
  }

  private refuse(problem: string): void {
    this._refs.problem.description.set(problem);
    this._refs.problem.hidden = problem === '';
  }

  private submit(): void {
    const read = tokenOf(
      { address: this._refs.address.value.get(), name: this._refs.name.value.get() },
      this._taken
    );
    if (!read.ok) {
      this.refuse(read.problem);
      return;
    }
    this.events.emit('save', {
      token: read.token,
      ...(this._replaces === undefined ? {} : { replaces: this._replaces }),
    });
  }
}

ScTokenDialog.register();
