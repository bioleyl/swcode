import { css } from '@jadis/core';
import { JlButton, JlEmpty, JlPage } from '@syware/jlib';

import { BASE_STYLES, ScElement } from '../../base/sc-element';
import { SESSION_LIGHTS, sessionLight } from '../../lib/session-lights';
import { ScSessionList } from '../../organisms/session/sc-session-list';
import { hrefOf, NEW_SESSION_PATH } from '../../services/navigation';
import { seenBus, seenSessions } from '../../services/seen-sessions';
import { allSessions } from '../../services/session-list';
import styles from './sessions-page.css?inline';

import type { SessionLight } from '../../lib/session-lights';

const APP_NAME = 'swcode';

/** The groups of the list, in the lights' order (what needs the person first): a new light needs its heading. */
const GROUP_HEADINGS: Readonly<Record<SessionLight, string>> = {
  done: 'Done, not seen',
  seen: 'Recent',
  waiting: 'Needs you',
  working: 'Working',
};

/**
 * Every session on the daemon, lit as the navigation lights them: those that need the person first, then those at
 * work, those done since they last saw them, then the others. On a phone, it is how to switch between sessions.
 * Old sessions are tidied here too: several selected go with one question.
 */
export class SessionsPage extends ScElement {
  static readonly selector = 'sessions-page';

  private readonly _refs = this.useRefs((ref) => ({ empty: ref(JlEmpty), list: ref(ScSessionList) }));

  templateHtml(): Node {
    return (
      <JlPage
        heading="Sessions"
        description="What swcode works on: what needs you comes first."
        appName={APP_NAME}>
        <JlButton
          slot="actions"
          icon="plus"
          variant="primary"
          label="New session"
          href={hrefOf(NEW_SESSION_PATH)}
        />
        <ScSessionList named removable />
        <JlEmpty icon="message" heading="No sessions yet" description="Start one: tell swcode what to work on.">
          <JlButton variant="primary" icon="plus" label="New session" href={hrefOf(NEW_SESSION_PATH)} />
        </JlEmpty>
      </JlPage>
    );
  }

  templateCss(): string {
    return css`${BASE_STYLES}${styles}`;
  }

  onConnect(): void {
    // The seen marks come with each list of the sessions: one bus hears both.
    this.onBus(seenBus, 'changed', () => this.render());
    this.render();
  }

  private render(): void {
    const sessions = allSessions().filter((session) => session.workflowStepId === undefined);
    const seen = seenSessions();
    this._refs.list.groups.set(
      SESSION_LIGHTS.map((light) => ({
        heading: GROUP_HEADINGS[light],
        sessions: sessions.filter((session) => sessionLight(session, seen[session.id]) === light),
      }))
    );
    this._refs.empty.hidden = sessions.length > 0;
  }
}

SessionsPage.register();
