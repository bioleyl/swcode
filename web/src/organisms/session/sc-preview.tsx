import { css } from '@jadis/core';
import { JlAlert, JlButton, JlDialog, JlEmpty, JlSelect } from '@syware/jlib';

import { BASE_STYLES, ScElement } from '../../base/sc-element';
import { mockupUrl, readMockups } from '../../services/mockups';
import styles from './sc-preview.css?inline';

const NO_PROPOSAL = 'No proposal yet';
const NO_PROPOSAL_TEXT =
  'Ask the agent how a screen or a flow should look: it draws one, and this panel shows it.';
const READ_FAILED = 'The proposals could not be read. Try again.';

/**
 * The UI/UX proposals the agent drew for a session, one HTML page in a dialog: the names come from the daemon, the
 * page from the session's mockups folder. The page is shown sandboxed: its scripts do not run, its styles do.
 */
export class ScPreview extends ScElement {
  static readonly selector = 'sc-preview';

  private _sessionId = '';
  // The proposal to show, as the panel asked for it, or the last one shown: a refresh keeps it.
  private _wanted = '';

  private readonly _refs = this.useRefs((ref) => ({
    choose: ref<JlSelect<string>>('.choose'),
    close: ref<JlButton>('.close'),
    dialog: ref(JlDialog),
    empty: ref(JlEmpty),
    frame: ref<HTMLIFrameElement>('.frame'),
    problem: ref(JlAlert),
    refresh: ref<JlButton>('.refresh'),
  }));

  templateHtml(): Node {
    return (
      <JlDialog heading="Preview" description="A UI/UX proposal the agent drew for this session." size="full">
        <div class="body">
          <JlAlert tone="danger" hidden />
          <JlSelect<string> class="choose" label="Proposal" hidden />
          <JlEmpty class="empty" icon="image" heading={NO_PROPOSAL} description={NO_PROPOSAL_TEXT} hidden />
          <iframe class="frame" title="Proposal" attrs={{ referrerpolicy: 'no-referrer', sandbox: '' }} hidden />
        </div>
        <JlButton slot="actions" class="close" label="Close" />
        <JlButton slot="actions" class="refresh" icon="refresh" label="Refresh" />
      </JlDialog>
    );
  }

  templateCss(): string {
    return css`${BASE_STYLES}${styles}`;
  }

  onConnect(): void {
    this._refs.close.events.register('press', () => this._refs.dialog.close());
    this._refs.refresh.events.register('press', () => void this.refresh());
    this._refs.choose.events.register('change', (name) => this.showPage(name));
  }

  /** Opens on the proposals as they are now: the one the panel asked for, else the newest. */
  open(sessionId: string, name = ''): void {
    this._sessionId = sessionId;
    this._wanted = name;
    this.say('');
    this._refs.empty.hidden = true;
    this._refs.frame.hidden = true;
    this._refs.dialog.show();
    void this.refresh();
  }

  private async refresh(): Promise<void> {
    const session = this._sessionId;
    this.say('');
    this._refs.refresh.loading.set(true);
    const names = await readMockups(session);
    if (session !== this._sessionId) {
      return;
    }
    this._refs.refresh.loading.set(false);
    this.draw(names);
  }

  private draw(names: string[] | undefined): void {
    this.say(names === undefined ? READ_FAILED : '');
    const shown = names ?? [];
    this._refs.choose.options.set(shown.map((name) => ({ label: name, value: name })));
    this._refs.choose.hidden = shown.length < 2;
    this._refs.empty.hidden = shown.length > 0 || names === undefined;
    this._refs.frame.hidden = true;
    const first = shown.find((name) => name === this._wanted) ?? shown[0];
    if (first !== undefined) {
      this._refs.choose.value.set(first);
      this.showPage(first);
    }
  }

  private showPage(name: string): void {
    this._wanted = name;
    this._refs.empty.hidden = true;
    this._refs.frame.hidden = false;
    this._refs.frame.src = mockupUrl(this._sessionId, name);
  }

  private say(problem: string): void {
    this._refs.problem.description.set(problem);
    this._refs.problem.hidden = problem === '';
  }
}

ScPreview.register();
