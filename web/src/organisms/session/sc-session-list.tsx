import { createElement, css } from '@jadis/core';
import { JlButton, JlCheckbox } from '@syware/jlib';

import { BASE_STYLES, ScElement } from '../../base/sc-element';
import {
  deletableNow,
  deleteSelectedLabel,
  keptSelection,
  runWorking,
  selectAllState,
} from '../../lib/core/session-delete';
import { ScSessionRow } from '../../molecules/sc-session-row';
import { deleteSession, deleteSessions } from '../../services/session-delete';
import { allSessions } from '../../services/session-list';
import styles from './sc-session-list.css?inline';

import type { SessionSummary } from '../../../../shared/protocol/session.schema';
import type { SessionGroup } from '../../types/session-list.types';

/**
 * Sessions in a list, in groups. Where they can be deleted, each row has its delete button, and **Select** turns the
 * list into boxes to tick, so that several go with one question; a session at work cannot be ticked. What is ticked
 * survives the list changing, minus what left it or started working.
 */
export class ScSessionList extends ScElement {
  static readonly selector = 'sc-session-list';

  readonly groups = this.useChange<readonly SessionGroup[]>([], () => this.render());
  /** Whether each row names its session's project: a list of every session's does, a project's own does not. */
  readonly named = this.useChange(false, () => this.render());
  /** Whether its sessions can be deleted, one at its row or several once selected. */
  readonly removable = this.useChange(false, () => this.render());

  private _selecting = false;
  private _selected = new Set<string>();
  private _deletable: readonly SessionSummary[] = [];
  private readonly _rows = new Map<string, ScSessionRow>();

  private readonly _refs = this.useRefs((ref) => ({
    all: ref(JlCheckbox),
    browsing: ref('.browsing'),
    cancel: ref<JlButton>('.cancel'),
    count: ref('.count'),
    deleteSelected: ref<JlButton>('.delete-selected'),
    list: ref('.list'),
    select: ref<JlButton>('.select'),
    selecting: ref('.selecting'),
    toolbar: ref('.toolbar'),
  }));

  templateHtml(): Node {
    return (
      <div class="frame">
        <div class="toolbar" hidden>
          <div class="browsing">
            <JlButton class="select" icon="list-checks" variant="ghost" size="sm" label="Select" />
          </div>
          <div class="selecting" hidden>
            <JlCheckbox label="Select all" />
            <span class="count" />
            <span class="spacer" />
            <JlButton class="cancel" size="sm" label="Cancel" />
            <JlButton class="delete-selected" icon="trash" size="sm" />
          </div>
        </div>
        <div class="list" />
      </div>
    );
  }

  templateCss(): string {
    return css`${BASE_STYLES}${styles}`;
  }

  onConnect(): void {
    this._refs.select.events.register('press', () => this.select(true));
    this._refs.cancel.events.register('press', () => this.select(false));
    this._refs.all.events.register('change', (all) => this.selectAll(all));
    this._refs.deleteSelected.events.register('press', () => void this.deleteSelected());
    this.render();
  }

  private render(): void {
    const shown = this.groups.get().flatMap((group) => group.sessions);
    const everyone = allSessions();
    this._deletable = shown.filter((session) => deletableNow(session, everyone));
    this._selected = keptSelection(this._selected, this._deletable);
    this._rows.clear();
    this._refs.list.replaceChildren(...this.groups.get().flatMap((group) => this.groupNodes(group, everyone)));
    this._refs.toolbar.hidden = !this.removable.get() || (this._deletable.length === 0 && !this._selecting);
    this.drawSelection();
  }

  private groupNodes(group: SessionGroup, everyone: readonly SessionSummary[]): Node[] {
    if (group.sessions.length === 0) {
      return [];
    }
    const rows = group.sessions.map((session) => this.rowOf(session, everyone));
    return [
      <section>
        {group.heading === undefined ? [] : [<h2>{group.heading}</h2>]}
        {rows}
      </section>,
    ];
  }

  /** A session's row: a jl-* event does not bubble, so each row has its own listeners. */
  private rowOf(session: SessionSummary, everyone: readonly SessionSummary[]): ScSessionRow {
    const row = createElement(ScSessionRow, {
      props: {
        named: this.named.get(),
        removable: this.removable.get(),
        selected: this._selected.has(session.id),
        selecting: this._selecting,
        session,
        workflowBusy: runWorking(session, everyone),
      },
    });
    row.events.register('remove', (removed) => void deleteSession(removed));
    row.events.register('select', (selected) => this.tick(session.id, selected));
    this._rows.set(session.id, row);
    return row;
  }

  /** The toolbar as the selection stands: the boxes' count, the select-all box, the delete button's words. */
  private drawSelection(): void {
    this._refs.browsing.hidden = this._selecting;
    this._refs.selecting.hidden = !this._selecting;
    const count = this._selected.size;
    const state = selectAllState(count, this._deletable.length);
    this._refs.all.checked.set(state === 'all');
    this._refs.all.indeterminate.set(state === 'some');
    this._refs.all.disabled.set(this._deletable.length === 0);
    this._refs.count.textContent = `${count} selected`;
    this._refs.deleteSelected.label.set(deleteSelectedLabel(count));
    this._refs.deleteSelected.disabled.set(count === 0);
  }

  private select(selecting: boolean): void {
    this._selecting = selecting;
    this._selected.clear();
    this.render();
  }

  private tick(id: string, selected: boolean): void {
    selected ? this._selected.add(id) : this._selected.delete(id);
    this.drawSelection();
  }

  private selectAll(all: boolean): void {
    this._selected = new Set(all ? this._deletable.map((session) => session.id) : []);
    for (const [id, row] of this._rows) {
      row.selected.set(this._selected.has(id));
    }
    this.drawSelection();
  }

  /** Asks once for every ticked session; the rows leave as the daemon deletes them. */
  private async deleteSelected(): Promise<void> {
    const chosen = this._deletable.filter((session) => this._selected.has(session.id));
    if (await deleteSessions(chosen)) {
      this.select(false);
    }
  }
}

ScSessionList.register();
