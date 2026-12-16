import { createElement, css } from '@jadis/core';
import { JlAlert, JlButton, JlCard, JlDrawer, JlField, JlPage, JlSelect } from '@syware/jlib';

import { BASE_STYLES, ScElement } from '../../base/sc-element';
import { NEW_DRAFT_PLACES } from '../../lib/drafts';
import { folderName } from '../../lib/format';
import { hostLabel } from '../../lib/host-key';
import { appDefaults, CONCISE_AT_FIRST, startingChoices } from '../../lib/new-session';
import { presetOf, presetStatusOf } from '../../lib/presets';
import { preferredProject } from '../../lib/project-groups';
import { skillsOn } from '../../lib/project-skills';
import { sessionsOf } from '../../lib/session-kinds';
import { ScTodoRow } from '../../molecules/sc-todo-row';
import { ScComposer } from '../../organisms/sc-composer';
import { ScSidePanel } from '../../organisms/sc-side-panel';
import { daemon, daemonBus } from '../../services/daemon';
import { daemonState, daemonStatusBus } from '../../services/daemon-status';
import { presetChoices, presetsBus } from '../../services/presets';
import {
  architectureBus,
  decideArchitecture,
  fixArchitectureProblem,
  keptArchitecture,
  readArchitecture,
} from '../../services/project-architecture';
import { allProjects, askForProject, findProject, projectListBus } from '../../services/project-list';
import { foundSkills, projectSkillsBus, readProjectSkills } from '../../services/project-skills';
import { allSessions, sessionListBus } from '../../services/session-list';
import { SIDE_PANEL_NARROW, setSidePanelOpen, sidePanelChoice } from '../../services/side-panel';
import { workflowsBus, workflowsFor } from '../../services/workflows';
import styles from './home-page.css?inline';

import type { SelectOption } from '@syware/jlib';
import type { ArchitectureView } from '../../../../shared/protocol/architecture.schema';
import type { SessionDefaults } from '../../../../shared/protocol/choices.schema';
import type { Project, ProjectTodo } from '../../../../shared/protocol/project.schema';
import type { PromptDraft } from '../../types/composer.types';

const APP_NAME = 'swcode';
// Without a project yet, a session goes in the daemon's folder, which then becomes one. jlib's select takes an empty
// value for nothing chosen: this choice has a value of its own.
const DAEMON_FOLDER = 'daemon-folder';
const TODOS_NOTE = 'The ones you tick are given to the agent with your first message.';

/** A project in the picker: its name, and its host when it is not this computer. */
const projectLabel = (project: Project): string =>
  project.host.kind === 'local' ? project.name : `${project.name} (${hostLabel(project.host)})`;

const projectOption = (project: Project): SelectOption => ({ label: projectLabel(project), value: project.id });

/**
 * Where a session starts: the project to work in, and the first message, which creates it; the composer's / commands
 * are the skills that project has on.
 */
export class HomePage extends ScElement {
  static readonly selector = 'home-page';

  // What the person picked here, for this session alone: the project's defaults, then the app's, give the rest.
  private _picks: Partial<SessionDefaults> = {};
  // The workflow the session starts, if one: '' for none.
  private _workflow = '';
  // The project in the address (/new/<id>), then the one the person picks.
  private _chosen: string | undefined;
  // The project whose skills this page read for the composer: they are read again for another one.
  private _skillsOf: string | undefined;
  // The project whose todos are shown, and the ones the person pinned to this session.
  private _todosOf: string | undefined;
  private _pinned = new Set<string>();
  // The project whose structure this page asked for, so a late answer of another one is dropped.
  private _architectureOf: string | undefined;
  // What the side panel shows of the project's structure, drawn again only when it changes.
  private _architecture: ArchitectureView | undefined;
  // Whether the page is narrow enough that the panel slides over it, in a drawer, rather than standing beside it.
  private _panelNarrow = false;

  readonly route = this.useAttributes({
    project: (id) => {
      this._chosen = id ?? undefined;
      this.renderProjects();
    },
  });

  // The message a session was asked for with, until the daemon made the session or refused it.
  private _sent: PromptDraft | undefined;

  private readonly _refs = this.useRefs((ref) => ({
    composer: ref(ScComposer),
    newProject: ref<JlButton>('.new-project'),
    panel: ref(ScSidePanel),
    panelDrawer: ref(JlDrawer),
    panelSlot: ref('.panel-slot'),
    panelToggle: ref<JlButton>('.panel-toggle'),
    problem: ref(JlAlert),
    project: ref(JlSelect),
    todoList: ref('.todo-list'),
    todos: ref(JlCard),
  }));

  templateHtml(): Node {
    return (
      <>
        <div class="layout">
          <div class="column">
            <JlPage
              heading="New session"
              description="Tell swcode what to work on: it works in the project’s folder."
              appName={APP_NAME}
              width="form">
              <JlButton class="panel-toggle" slot="actions" variant="ghost" size="sm" />
              <div class="where">
                <JlField label="Project">
                  <JlSelect />
                </JlField>
                <JlButton class="new-project" icon="folder-plus" label="New project" />
              </div>
              <JlCard class="todos" heading="Todos" description={TODOS_NOTE} hidden>
                <div class="todo-list" />
              </JlCard>
              <ScComposer concise={CONCISE_AT_FIRST} draftPlace={NEW_DRAFT_PLACES.code} worktreeOffered={true} />
              <JlAlert tone="danger" hidden />
            </JlPage>
          </div>
          <div class="panel-slot">
            <ScSidePanel />
          </div>
        </div>
        <JlDrawer class="panel-drawer" heading="New session" placement="right" size="sm" />
      </>
    );
  }

  templateCss(): string {
    return css`${BASE_STYLES}${styles}`;
  }

  onConnect(): void {
    const composer = this._refs.composer;
    this.wireComposer(composer);
    this.wirePanel();
    this.watchPanelWidth();
    this.wireBuses();
    this.renderProjects();
    composer.focusText();
  }

  /** What the composer says, and what it changes of the session to start. */
  private wireComposer(composer: ScComposer): void {
    composer.events.register('send', (draft) => this.start(draft));
    composer.events.register('mode', (mode) => this.pick({ mode }));
    composer.events.register('thinking', (thinking) => this.pick({ thinking }));
    composer.events.register('concise', (concise) => this.pick({ concise }));
    composer.events.register('preset', (preset) => this.pick({ preset }));
    composer.events.register('workflow', (workflow) => {
      this._workflow = workflow;
      // A workflow's steps work in the project's folder: a worktree would leave them apart.
      composer.worktree.set(false);
    });
    this._refs.newProject.events.register('press', () => askForProject());
    this._refs.project.events.register('change', (value) => {
      this._chosen = value;
      this.renderChoices();
    });
  }

  /** What the page redraws when the daemon, a project, a session, a preset or a workflow changes, and a refused send. */
  private wireBuses(): void {
    this.onBus(daemonStatusBus, 'changed', () => this.renderProjects());
    this.onBus(projectListBus, 'changed', () => this.renderProjects());
    this.onBus(sessionListBus, 'changed', () => this.renderProjects());
    this.onBus(presetsBus, 'changed', () => this.renderProjects());
    this.onBus(workflowsBus, 'changed', () => this.renderChoices());
    this.onBus(projectSkillsBus, 'changed', () => this.renderSkills());
    this.onBus(architectureBus, 'changed', (projectId) => {
      if (this.chosenProject()?.id === projectId) {
        this.showArchitecture(keptArchitecture(projectId));
      }
    });
    this.onBus(daemonBus, 'message', (message) => {
      if (message.type !== 'problem') {
        return;
      }
      this.showProblem(message.message);
      // The session was refused: the message that was to start it goes back in the field.
      if (this._sent !== undefined) {
        this._refs.composer.putBack(this._sent);
        this._sent = undefined;
      }
    });
  }

  /** Creates the session and starts it on the message; the app opens it once the daemon made it. */
  private start(draft: PromptDraft): void {
    this.showProblem('');
    this._sent = draft;
    const project = findProject(this._refs.project.value.get());
    const choices = this.choicesFor(project);
    const pinned = this.pinnedTodos(project);
    daemon.send({
      concise: choices.concise,
      mode: choices.mode,
      prompt: draft.text,
      thinking: choices.thinking,
      type: 'createSession',
      ...(draft.pictures.length === 0 ? {} : { pictures: draft.pictures }),
      ...(choices.preset === '' ? {} : { preset: choices.preset }),
      ...(pinned.length === 0
        ? {}
        : { pinnedTodoIds: pinned.map((todo) => todo.id), pinnedTodos: pinned.map((todo) => todo.text) }),
      ...(project === undefined ? {} : { host: project.host, workspace: project.path }),
      ...(this._refs.composer.worktree.get() ? { worktree: true } : {}),
      ...(this._workflow === '' ? {} : { workflowId: this._workflow }),
    });
  }

  /** The project's open todos the person pinned, in the order the project lists them. */
  private pinnedTodos(project: Project | undefined): ProjectTodo[] {
    if (!project) {
      return [];
    }
    return project.todos.filter((todo) => !todo.done && this._pinned.has(todo.id));
  }

  private pick(choice: Partial<SessionDefaults>): void {
    this._picks = { ...this._picks, ...choice };
    this.renderChoices();
  }

  /** What the session starts with in a project: the person's picks, its defaults, the app's. */
  private choicesFor(project: Project | undefined): SessionDefaults {
    const state = daemonState();
    const app = appDefaults(state.kind === 'ready' ? state.status.thinking : undefined);
    return startingChoices(app, project?.defaults, this._picks);
  }

  private renderProjects(): void {
    const state = daemonState();
    const projects = allProjects();
    const selected = preferredProject(projects, sessionsOf('code', allSessions()), this._chosen);
    const daemonFolder = state.kind === 'ready' ? folderName(state.status.workspace) : 'the daemon’s folder';
    this._refs.project.options.set(
      projects.length === 0 ? [{ label: daemonFolder, value: DAEMON_FOLDER }] : projects.map(projectOption)
    );
    this._refs.project.value.set(selected?.id ?? DAEMON_FOLDER);
    this.renderChoices();
  }

  /** The composer's choices, as the session would start with them in the project chosen. */
  private renderChoices(): void {
    const state = daemonState();
    const project = findProject(this._refs.project.value.get());
    const choices = this.choicesFor(project);
    const main = presetStatusOf(
      state.kind === 'ready' ? state.status : undefined,
      presetOf(presetChoices(), choices.preset)
    );
    const composer = this._refs.composer;
    composer.seesPictures.set(main?.vision ?? false);
    composer.preset.set(choices.preset);
    composer.mode.set(choices.mode);
    composer.thinking.set(choices.thinking);
    composer.concise.set(choices.concise);
    const offered = project === undefined ? [] : workflowsFor(project.id);
    if (this._workflow !== '' && !offered.some((workflow) => workflow.id === this._workflow)) {
      this._workflow = '';
    }
    composer.workflows.set(offered);
    composer.workflowOffered.set(project !== undefined);
    composer.workflow.set(this._workflow);
    this._refs.panel.daemon.set(state);
    this._refs.panel.main.set(main);
    this.renderSkills();
    this.renderTodos();
    this.renderArchitecture();
  }

  /** The skills of the project chosen, which the first message may run: read on its host once it is chosen. */
  private renderSkills(): void {
    const project = findProject(this._refs.project.value.get());
    this._refs.composer.skills.set(project ? skillsOn(foundSkills(project.id), project) : []);
    if (!project || project.id === this._skillsOf) {
      return;
    }
    this._skillsOf = project.id;
    void readProjectSkills(project.id);
  }

  /** The open todos of the project chosen, each pinned or not; another project's pins are let go at once. */
  private renderTodos(): void {
    const project = findProject(this._refs.project.value.get());
    const open = project?.todos.filter((todo) => !todo.done) ?? [];
    if (project?.id !== this._todosOf) {
      this._pinned.clear();
      this._todosOf = project?.id;
    }
    this._refs.todos.hidden = open.length === 0;
    this._refs.todoList.replaceChildren(...open.map((todo) => this.pinRowOf(todo)));
  }

  private pinRowOf(todo: ProjectTodo): Node {
    const row = createElement(ScTodoRow, { props: { checked: this._pinned.has(todo.id), todo } });
    row.events.register('change', (checked) => this.pin(todo.id, checked));
    return row;
  }

  private pin(todoId: string, pinned: boolean): void {
    pinned ? this._pinned.add(todoId) : this._pinned.delete(todoId);
  }

  /** The side panel: its button, its drawer on a narrow page, and what a project's structure offers there. */
  private wirePanel(): void {
    const { panel, panelDrawer, panelToggle } = this._refs;
    panelToggle.events.register('press', () => this.togglePanel());
    panelDrawer.events.register('open', () => this.renderPanel(true));
    panelDrawer.events.register('close', () => this.renderPanel(false));
    panel.events.register('fixProblem', (problem) => {
      const project = this.chosenProject();
      if (project !== undefined) {
        fixArchitectureProblem(project, problem);
      }
    });
    panel.events.register('acceptProblem', (accepted) => void this.acceptProblem(accepted));
  }

  /** Keeps a problem of the chosen project's structure accepted with its reason, and shows it as it now stands. */
  private async acceptProblem({ id, reason }: { id: string; reason: string }): Promise<void> {
    const project = this.chosenProject();
    if (project === undefined) {
      return;
    }
    const view = await decideArchitecture(project.id, id, 'accepted', reason);
    if (view !== undefined) {
      this.showArchitecture(view);
    }
  }

  /** The project chosen here: a session in the daemon's folder works in no project of its own. */
  private chosenProject(): Project | undefined {
    return findProject(this._refs.project.value.get());
  }

  /** The chosen project's structure, for the side panel: read once per project, while its tool is on. */
  private renderArchitecture(): void {
    const project = this.chosenProject();
    if (!project || project.architectureOff === true) {
      this._architectureOf = undefined;
      this.showArchitecture(undefined);
      return;
    }
    const keptView = keptArchitecture(project.id);
    if (keptView !== undefined) {
      this.showArchitecture(keptView);
      return;
    }
    if (this._architectureOf === project.id) {
      return;
    }
    const asked = project.id;
    this._architectureOf = asked;
    void readArchitecture(asked).then((view) => {
      if (this._architectureOf === asked) {
        this.showArchitecture(view);
      }
    });
  }

  /** The structure the panel shows, drawn only when it changes. */
  private showArchitecture(view: ArchitectureView | undefined): void {
    if (view === this._architecture) {
      return;
    }
    this._architecture = view;
    this._refs.panel.architecture.set(view);
  }

  /** Shows or hides the side panel: beside the page, or as a drawer over it when the page is narrow. */
  private togglePanel(): void {
    if (this._panelNarrow) {
      const drawer = this._refs.panelDrawer;
      drawer.open.get() ? drawer.close() : drawer.show();
      return;
    }
    this.showPanel(!(sidePanelChoice() ?? false));
  }

  /** The panel stands beside a wide page and slides over a narrow one, from its button. */
  private watchPanelWidth(): void {
    const query = window.matchMedia(SIDE_PANEL_NARROW);
    this._panelNarrow = query.matches;
    this.placePanel();
    this.renderPanel(sidePanelChoice() ?? false);
    query.addEventListener(
      'change',
      (event) => {
        this._panelNarrow = event.matches;
        this.placePanel();
        this.renderPanel(sidePanelChoice() ?? false);
      },
      { signal: this.killSignal }
    );
  }

  /** Puts the panel where this width shows it: in the page's column, or in the drawer that slides over it. */
  private placePanel(): void {
    const { panel, panelDrawer, panelSlot } = this._refs;
    if (this._panelNarrow) {
      panelDrawer.append(panel);
      return;
    }
    panelDrawer.close();
    panelSlot.append(panel);
  }

  /** Shows or hides the side panel, for this page and the next ones. */
  private showPanel(open: boolean): void {
    setSidePanelOpen(open);
    this.renderPanel(open);
  }

  /** Closed, the panel leaves its room to the page; its button offers the other way. */
  private renderPanel(open: boolean): void {
    this.reflect('panel-closed', !open);
    const shown = this._panelNarrow ? this._refs.panelDrawer.open.get() : open;
    this._refs.panelToggle.icon.set(shown ? 'panel-close' : 'panel-open');
    this._refs.panelToggle.hint.set(shown ? 'Hide the side panel' : 'Show the side panel');
  }

  /** What the daemon refused, under the message: nothing once a new one goes. */
  private showProblem(text: string): void {
    this._refs.problem.description.set(text);
    this._refs.problem.hidden = text === '';
  }
}

HomePage.register();
