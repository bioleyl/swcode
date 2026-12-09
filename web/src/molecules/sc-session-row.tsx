import { createElement, css } from '@jadis/core';
import { JlBadge, JlButton, JlCheckbox, JlListItem } from '@syware/jlib';

import { BASE_STYLES, ScElement } from '../base/sc-element';
import { ago } from '../lib/format';
import { sessionHost, sessionPlaceName } from '../lib/session-kinds';
import { canDeleteSession, deleteHintOf, liveStatus, SESSION_STATUS_LOOKS } from '../lib/session-status';
import { hrefOf, sessionPath } from '../services/navigation';
import styles from './sc-session-row.css?inline';

import type { SessionSummary } from '../../../shared/protocol/session.schema';

const SESSION_ICON = 'message';

/**
 * A session in a list: its title, where and when it last worked, its state; the row opens it. Where the list tidies
 * them (a project's page), a button at its end deletes it, once the session no longer works. While its list
 * selects, a box at its start takes its place, and pressing the row ticks it rather than opening it.
 */
export class ScSessionRow extends ScElement {
  static readonly selector = 'sc-session-row';

  /** `remove`: its delete button pressed; the list asks first. `select`: its box ticked or not. */
  readonly events = this.useEvents<{ remove: SessionSummary; select: boolean }>();

  readonly session = this.useChange<SessionSummary | undefined>(undefined, (session) => this.render(session));
  /** Whether the row has its delete button. */
  readonly removable = this.useChange(false, () => this.render(this.session.get()));
  /** Whether the row names the session's project: a list of every session's does, a project's own does not. */
  readonly named = this.useChange(false, () => this.render(this.session.get()));
  /** Whether a workflow run's step session works: its run cannot be deleted until it stops. */
  readonly workflowBusy = this.useChange(false, () => this.render(this.session.get()));
  /** Whether its list selects sessions to delete them together: the row then has its box. */
  readonly selecting = this.useChange(false, () => this.render(this.session.get()));
  /** Whether its box is ticked. */
  readonly selected = this.useChange(false, (selected) => this._box?.checked.set(selected));

  /**
   * Made only while selecting: the item hides its icon for anything in its start slot, `hidden` or not, and the box's
   * name would be one more text matching the session's title.
   */
  private _box: JlCheckbox | undefined;

  private readonly _refs = this.useRefs((ref) => ({
    badge: ref(JlBadge),
    remove: ref(JlButton),
    row: ref(JlListItem),
  }));

  templateHtml(): Node {
    return (
      <JlListItem icon={SESSION_ICON}>
        <JlBadge slot="end" />
        <JlButton slot="end" icon="trash" variant="ghost" size="sm" hidden />
      </JlListItem>
    );
  }

  onConnect(): void {
    this._refs.remove.events.register('press', () => {
      const session = this.session.get();
      if (!session) {
        return;
      }
      this.events.emit('remove', session);
    });
    // A press on the box itself is the box's: the row hears only presses elsewhere on it.
    this._refs.row.events.register('press', () => {
      if (this._box && !this._box.disabled.get()) {
        this._box.toggle();
      }
    });
  }

  templateCss(): string {
    return css`${BASE_STYLES}${styles}`;
  }

  /** Where the session works: its host, after its project when the row names it (a chat is only a chat). */
  private where(session: SessionSummary): string {
    if (!this.named.get() || session.kind === 'chat') {
      return sessionHost(session);
    }
    return `${sessionPlaceName(session)} · ${sessionHost(session)}`;
  }

  private render(session: SessionSummary | undefined): void {
    if (!session) {
      return;
    }
    this._refs.row.heading.set(session.title);
    this._refs.row.description.set(`${this.where(session)} · ${ago(session.updatedAt, new Date())}`);
    this._refs.badge.showStatus(SESSION_STATUS_LOOKS[liveStatus(session)]);
    const busy = this.workflowBusy.get();
    this.renderSelecting(session, busy);
    const remove = this._refs.remove;
    remove.hidden = !this.removable.get() || this.selecting.get();
    remove.disabled.set(!canDeleteSession(session) || busy);
    remove.hint.set(
      busy ? 'A step of this workflow is working: stop it before deleting it' : deleteHintOf(session)
    );
  }

  /** A selecting row is no link: it has its box, which a session that cannot be deleted yet keeps unticked. */
  private renderSelecting(session: SessionSummary, busy: boolean): void {
    const selecting = this.selecting.get();
    const row = this._refs.row;
    row.href.set(selecting ? '' : hrefOf(sessionPath(session.id)));
    row.interactive.set(selecting);
    row.icon.set(selecting ? '' : SESSION_ICON);
    if (!selecting) {
      this._box?.remove();
      this._box = undefined;
      return;
    }
    const box = this._box ?? this.makeBox();
    box.disabled.set(!canDeleteSession(session) || busy);
    box.replaceChildren(<span class="sr-only">{`Select “${session.title}”`}</span>);
  }

  private makeBox(): JlCheckbox {
    const box = createElement(JlCheckbox, { attrs: { slot: 'start' }, props: { checked: this.selected.get() } });
    box.events.register('change', (selected) => this.events.emit('select', selected));
    this._refs.row.append(box);
    this._box = box;
    return box;
  }
}

ScSessionRow.register();
