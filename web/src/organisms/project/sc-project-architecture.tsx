import { createElement, css } from '@jadis/core';
import { JlAlert, JlButton, JlCard, JlField, JlLoadState, JlSwitch, JlTextarea, toast } from '@syware/jlib';

import { BASE_STYLES, ScElement } from '../../base/sc-element';
import { chooseArchitecture, readArchitecture } from '../../services/project-architecture';
import styles from './sc-project-architecture.css?inline';

import type { JlSwitch as Switch } from '@syware/jlib';
import type {
  ArchitectureChoiceAsked,
  ArchitectureRule,
  ArchitectureView,
} from '../../../../shared/protocol/architecture.schema';
import type { Project } from '../../../../shared/protocol/project.schema';

const NOTE =
  'The structure of this project, read from its code: which folder reaches into which, and what each of the analyses here finds in it. An analysis the project reads is a problem the person decides on, in the session that works in the project; what you decide is kept, and the agent follows it. Nothing is enforced.';
const UNREACHABLE = 'The daemon did not answer.';
const NOT_READ = 'Not read yet.';
const LAYERS_HINT =
  'One layer per line, the first the layer that uses no other, and the folders of a layer by commas. An import that goes against it is a problem of the Layers analysis.';
const FORBIDDEN_HINT =
  'One rule per line, `from -> to`: a folder, or a prefix of one, that may not reach into the other. An import that matches one is a problem of the Forbidden dependencies analysis.';
// The analysis whose order of layers the project declares, and the one whose forbidden dependencies it declares, as
// the daemon names them.
const LAYERING = 'layering';
const FORBIDDEN = 'forbidden';

/**
 * A project's architecture, in its Config › Architecture tab: which analyses the project reads, the order of the
 * layers it declares, the dependencies it forbids, and the button that reads the code again.
 */
export class ScProjectArchitecture extends ScElement {
  static readonly selector = 'sc-project-architecture';

  readonly project = this.useChange<Project | undefined>(undefined, () => this.render());

  // The project the structure was read for, so a late answer of another one is dropped.
  private _readFor: string | undefined;

  private readonly _refs = this.useRefs((ref) => ({
    again: ref<JlButton>('.again'),
    forbidden: ref('.forbidden'),
    forbiddenInput: ref<JlTextarea>('.forbidden-input'),
    keep: ref<JlButton>('.keep-layers'),
    keepForbidden: ref<JlButton>('.keep-forbidden'),
    layers: ref('.layers'),
    layersInput: ref<JlTextarea>('.layers-input'),
    problem: ref(JlAlert),
    rules: ref('.rules'),
    state: ref(JlLoadState),
    when: ref('.when'),
  }));

  templateHtml(): Node {
    return (
      <JlCard class="architecture" description={NOTE} heading="What the code does">
        <JlButton class="again" label="Read the code again" slot="actions" />
        <JlAlert class="problem" hidden tone="warn" />
        <p class="when" />
        <JlLoadState class="state" errorHeading="The structure could not be read" skeleton="lines">
          <div class="rules" />
          <div class="layers" hidden>
            <JlField hint={LAYERS_HINT} label="Layers">
              <JlTextarea class="layers-input" rows={4} />
            </JlField>
            <JlButton class="keep-layers" label="Keep the layers" size="sm" />
          </div>
          <div class="forbidden" hidden>
            <JlField hint={FORBIDDEN_HINT} label="Forbidden dependencies">
              <JlTextarea class="forbidden-input" rows={3} />
            </JlField>
            <JlButton class="keep-forbidden" label="Keep the forbidden dependencies" size="sm" />
          </div>
        </JlLoadState>
      </JlCard>
    );
  }

  templateCss(): string {
    return css`${BASE_STYLES}${styles}`;
  }

  onConnect(): void {
    this._refs.again.events.register('press', () => this.read(true));
    this._refs.keep.events.register('press', () => void this.choose({ layers: this.layersOf() }));
    this._refs.keepForbidden.events.register('press', () => void this.choose({ forbidden: this.forbiddenOf() }));
    this.render();
  }

  private render(): void {
    const project = this.project.get();
    if (!project || !this.isConnected) {
      return;
    }
    if (this._readFor !== project.id) {
      this._readFor = project.id;
      this.read(false);
    }
  }

  /** Reads what the project keeps of its structure; `again` reads the code first, which takes as long as the scan. */
  private read(again: boolean): void {
    const project = this.project.get();
    if (!project) {
      return;
    }
    void this._refs.state.load({
      draw: (view) => this.draw(view),
      fetch: () => this.fetch(project.id, again),
    });
  }

  private async fetch(projectId: string, again: boolean): Promise<ArchitectureView> {
    const view = await readArchitecture(projectId, again);
    if (view === undefined) {
      throw new Error(UNREACHABLE);
    }
    return view;
  }

  private draw(view: ArchitectureView): void {
    this._refs.problem.description.set(view.problem ?? '');
    this._refs.problem.hidden = view.problem === undefined;
    this._refs.when.textContent =
      view.derived === undefined ? NOT_READ : `Read on ${dayOf(view.derived)} · ${view.folders.length} folders`;
    this._refs.rules.replaceChildren(...view.rules.map((rule) => this.rowOf(rule)));
    this._refs.layers.hidden = !readsRule(view.rules, LAYERING);
    this._refs.layersInput.value.set(view.layers.join('\n'));
    this._refs.forbidden.hidden = !readsRule(view.rules, FORBIDDEN);
    this._refs.forbiddenInput.value.set(view.forbidden.join('\n'));
  }

  /** One analysis and its switch: jlib's events do not bubble, so each switch knows its own analysis. */
  private rowOf(rule: ArchitectureRule): Switch {
    const toggle = createElement(JlSwitch, {
      attrs: { class: 'rule' },
      props: { checked: rule.on, description: rule.said, label: rule.label },
    });
    toggle.events.register('change', (on: boolean) => void this.choose({ on, ruleId: rule.id }));
    return toggle;
  }

  /** Says what the project made of an analysis, or of the order of its layers, and draws what comes back. */
  private async choose(choice: ArchitectureChoiceAsked): Promise<void> {
    const project = this.project.get();
    if (!project) {
      return;
    }
    const view = await chooseArchitecture(project.id, choice);
    if (view === undefined) {
      toast({ heading: UNREACHABLE, tone: 'danger' });
      return;
    }
    this.draw(view);
  }

  /** The layers the person wrote, one per line, as the project keeps them. */
  private layersOf(): string[] {
    return this._refs.layersInput.value.get().split('\n');
  }

  /** The dependencies the person forbade, one per line, as the project keeps them. */
  private forbiddenOf(): string[] {
    return this._refs.forbiddenInput.value.get().split('\n');
  }
}

/** Whether the project reads one analysis. */
const readsRule = (rules: ArchitectureRule[], id: string): boolean =>
  rules.some((rule) => rule.id === id && rule.on);

/** A day as the report says it, in the reader's own way of writing one. */
const dayOf = (derived: string): string => new Date(derived).toLocaleDateString();

ScProjectArchitecture.register();
