import { css } from '@jadis/core';
import { JlButton, JlDrawer, JlIcon, registerIcons } from '@syware/jlib';
import { Activity } from 'lucide';

import { BASE_STYLES, ScElement } from '../../base/sc-element';
import { shortAge } from '../../lib/project/nav-projects';
import { sessionPlaceName } from '../../lib/session-kinds';
import { LIGHT_LABELS, litIcon, nowSessions, SESSION_ICON, sessionLight } from '../../lib/session-lights';
import { hrefOf, SESSIONS_PATH, sessionPath } from '../../services/navigation';
import styles from './sc-now-sheet.css?inline';

import type { SessionSummary } from '../../../../shared/protocol/session.schema';

registerIcons({ activity: Activity });

const SEPARATOR = ' · ';
const ICON_SIZE = 18;

/**
 * A phone's "what goes on now": a chip for the top bar that counts the sessions that need the person or work, and the
 * sheet it opens from the bottom, those sessions urgency first (each with where it works, its state and its age), the
 * one shown marked, and a way to every session. `step(by)` gives the session before or after the one shown in that
 * order, for a swipe.
 */
export class ScNowSheet extends ScElement {
  static readonly selector = 'sc-now-sheet';

  readonly sessions = this.useChange<SessionSummary[]>([], () => this.render());
  readonly seen = this.useChange<Record<string, string>>({}, () => this.render());
  /** The session the page shows: its row is marked. */
  readonly shown = this.useChange('', () => this.render());

  private readonly _refs = this.useRefs((ref) => ({
    chip: ref<JlButton>('.chip'),
    drawer: ref(JlDrawer),
    rows: ref('.rows'),
  }));

  templateHtml(): Node {
    return (
      <>
        <JlButton class="chip" size="sm" variant="ghost" icon="activity" hidden />
        <JlDrawer placement="bottom" heading="Switch session">
          <ul class="rows" />
          <a class="all" href={hrefOf(SESSIONS_PATH)}>
            All sessions
          </a>
        </JlDrawer>
      </>
    );
  }

  templateCss(): string {
    return css`${BASE_STYLES}${styles}`;
  }

  onConnect(): void {
    this._refs.chip.events.register('press', () => this._refs.drawer.show());
    // A row or the link to every session leads elsewhere: the sheet gets out of the way.
    this.on(this._refs.drawer, 'click', (event) => {
      if ((event.target as Element).closest('a') !== null) {
        this._refs.drawer.close();
      }
    });
    this.render();
  }

  /** The session before (`-1`) or after (`1`) the one shown, in the sheet's order, wrapping round; none when alone. */
  step(by: number): string | undefined {
    const now = this.now();
    const index = now.findIndex((session) => session.id === this.shown.get());
    if (by === 0 || now.length === 0 || (now.length === 1 && index === 0)) {
      return undefined;
    }
    const from = index < 0 ? (by > 0 ? -1 : 0) : index;
    return now[(from + by + now.length) % now.length]?.id;
  }

  private now(): SessionSummary[] {
    return nowSessions(this.sessions.get(), this.seen.get());
  }

  private render(): void {
    const now = this.now();
    const waiting = now.filter((session) => session.status === 'waiting').length;
    const chip = this._refs.chip;
    chip.hidden = now.length === 0;
    chip.label.set(waiting > 0 ? `${waiting} need${waiting === 1 ? 's' : ''} you` : `${now.length} live`);
    chip.hint.set('What goes on now');
    this._refs.rows.replaceChildren(...now.map((session) => this.rowNode(session)));
  }

  private rowNode(session: SessionSummary): Node {
    const light = sessionLight(session, this.seen.get()[session.id]);
    const shown = session.id === this.shown.get();
    const said = [sessionPlaceName(session), LIGHT_LABELS[light], shown ? 'shown' : '']
      .filter((part) => part !== '')
      .join(SEPARATOR);
    return (
      <li>
        <a class="row" href={hrefOf(sessionPath(session.id))} aria-current={shown ? 'page' : undefined}>
          <JlIcon name={litIcon(SESSION_ICON, light)} size={ICON_SIZE} />
          <span class="stated">
            <span class="title">{session.title}</span>
            <span class="said">{said}</span>
          </span>
          <span class="age">{shortAge(session.updatedAt, new Date())}</span>
        </a>
      </li>
    );
  }
}

ScNowSheet.register();
