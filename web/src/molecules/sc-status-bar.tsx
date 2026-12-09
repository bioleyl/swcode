import { css } from '@jadis/core';

import { BASE_STYLES, ScElement } from '../base/sc-element';
import { hostOf } from '../lib/daemon-lines';
import { sessionsLine } from '../lib/view/status-bar';
import { daemonState, daemonStatusBus } from '../services/daemon-status';
import { allSessions, sessionListBus } from '../services/session-list';
import styles from './sc-status-bar.css?inline';

import type { SourceStatus } from '../../../shared/protocol/models.schema';

const UNREACHABLE = 'not answering';

/** An llm-server: a dot that says whether it answers, its name, and its address on hover. */
const sourceNode = (source: SourceStatus): Node => (
  <span class="source" data-reachable={String(source.reachable)} title={`${source.name} · ${hostOf(source.url)}`}>
    <span class="dot" aria-hidden="true" />
    <span class="name">{source.name}</span>
    {source.reachable ? null : <span class="state">{UNREACHABLE}</span>}
  </span>
);

/**
 * The window's foot on a wide screen, in jlib's app shell: the llm-servers and whether they answer, what the sessions
 * are doing across projects, and the build of swcode that runs. The facts the side panel no longer holds.
 */
export class ScStatusBar extends ScElement {
  static readonly selector = 'sc-status-bar';

  private readonly _refs = this.useRefs((ref) => ({
    sessions: ref('.sessions'),
    sources: ref('.sources'),
    version: ref('.version'),
  }));

  templateHtml(): Node {
    return (
      <>
        <span class="sources" />
        <span class="sessions" />
        <span class="version" />
      </>
    );
  }

  templateCss(): string {
    return css`${BASE_STYLES}${styles}`;
  }

  onConnect(): void {
    this.onBus(daemonStatusBus, 'changed', () => this.renderDaemon());
    this.onBus(sessionListBus, 'changed', () => this.renderSessions());
    this.renderDaemon();
    this.renderSessions();
  }

  private renderDaemon(): void {
    const state = daemonState();
    const status = state.kind === 'ready' ? state.status : undefined;
    this._refs.sources.replaceChildren(...(status?.llama.sources ?? []).map(sourceNode));
    this._refs.version.textContent = status?.version === undefined ? '' : `swcode ${status.version}`;
  }

  private renderSessions(): void {
    this._refs.sessions.textContent = sessionsLine(allSessions());
  }
}

ScStatusBar.register();
