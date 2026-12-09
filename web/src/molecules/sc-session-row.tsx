import { css } from '@jadis/core';
import { JlBadge, JlButton, JlListItem } from '@syware/jlib';

import { BASE_STYLES, ScElement } from '../base/sc-element';
import { ago } from '../lib/format';
import { sessionHost, sessionPlaceName } from '../lib/session-kinds';
import { canDeleteSession, deleteHintOf, liveStatus, SESSION_STATUS_LOOKS } from '../lib/session-status';
import { hrefOf, sessionPath } from '../services/navigation';
import styles from './sc-session-row.css?inline';

import type { SessionSummary } from '../../../shared/protocol/session.schema';

/**
 * A session in a list: its title, where and when it last worked, its state; the row opens it. Where the list tidies
 * them (a project's page), a button at its end deletes it, once the session no longer works.
 */
export class ScSessionRow extends ScElement {
  static readonly selector = 'sc-session-row';

  /** `remove`: its delete button pressed; the list asks first. */
  readonly events = this.useEvents<{ remove: SessionSummary }>();

  readonly session = this.useChange<SessionSummary | undefined>(undefined, (session) => this.render(session));
  /** Whether the row has its delete button. */
  readonly removable = this.useChange(false, () => this.render(this.session.get()));
  /** Whether the row names the session's project: a list of every session's does, a project's own does not. */
  readonly named = this.useChange(false, () => this.render(this.session.get()));
  /** Whether a workflow run's step session works: its run cannot be deleted until it stops. */
  readonly workflowBusy = this.useChange(false, () => this.render(this.session.get()));

  private readonly _refs = this.useRefs((ref) => ({
    badge: ref(JlBadge),
    remove: ref(JlButton),
    row: ref(JlListItem),
  }));

  templateHtml(): Node {
    return (
      <JlListItem icon="message">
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
    this._refs.row.href.set(hrefOf(sessionPath(session.id)));
    this._refs.badge.showStatus(SESSION_STATUS_LOOKS[liveStatus(session)]);
    const remove = this._refs.remove;
    const busy = this.workflowBusy.get();
    remove.hidden = !this.removable.get();
    remove.disabled.set(!canDeleteSession(session) || busy);
    remove.hint.set(
      busy ? 'A step of this workflow is working: stop it before deleting it' : deleteHintOf(session)
    );
  }
}

ScSessionRow.register();
