import { createElement, css } from '@jadis/core';
import {
  confirmDialog,
  JlAlert,
  JlButton,
  JlCard,
  JlEmpty,
  JlField,
  JlInput,
  JlLoadState,
  JlOutline,
  JlPage,
  JlSelect,
  JlSwitch,
  JlTabPanel,
  JlTabs,
  toast,
} from '@syware/jlib';

import { ComputerColorSchema } from '../../../../shared/protocol/desktop.schema';
import { MAX_AFTER_EDIT, MAX_TODO_TEXT } from '../../../../shared/protocol/project.schema';
import { BASE_STYLES, ScElement } from '../../base/sc-element';
import { colorOptions, DEFAULT_COLOR } from '../../lib/core/colors';
import { placeText } from '../../lib/hosts';
import { appDefaults } from '../../lib/new-session';
import { presetOf } from '../../lib/presets';
import {
  CONFIG_SECTION_LABELS,
  CONFIG_SECTIONS,
  DEFAULT_PROJECT_TAB,
  isConfigSection,
  isProjectTab,
  PROJECT_TAB_LABELS,
} from '../../lib/project/project-tabs';
import { sessionsInProject } from '../../lib/project-groups';
import { isSkillOn, SKILL_ORIGIN_LABELS } from '../../lib/project-skills';
import { isSwcodeBaseIn } from '../../lib/swcode-base';
import { ScSessionChoices } from '../../molecules/sc-session-choices';
import { ScTodoRow } from '../../molecules/sc-todo-row';
import { ScCodeHealth } from '../../organisms/project/sc-code-health';
import { ScProjectMcp } from '../../organisms/project/sc-project-mcp';
import { ScProjectTokens } from '../../organisms/project/sc-project-tokens';
import { ScProjectAllowed } from '../../organisms/sc-project-allowed';
import { ScProjectSandbox } from '../../organisms/sc-project-sandbox';
import { ScProjectSchedules } from '../../organisms/sc-project-schedules';
import { ScSessionList } from '../../organisms/session/sc-session-list';
import { daemon } from '../../services/daemon';
import { daemonState, daemonStatusBus } from '../../services/daemon-status';
import {
  hrefOf,
  newSessionPath,
  projectSectionPath,
  projectTabPath,
  sessionPath,
} from '../../services/navigation';
import { presetChoices, presetsBus } from '../../services/presets';
import {
  askToRemoveProject,
  findProject,
  projectListBus,
  setProjectAfterEdit,
  setProjectColor,
  setProjectPinned,
  setProjectTrust,
} from '../../services/project-list';
import { setProjectNotifications } from '../../services/project-notifications';
import { foundSkills, readProjectSkills, setProjectSkill } from '../../services/project-skills';
import {
  addProjectTodo,
  removeProjectTodo,
  setProjectTodoDone,
  setProjectTodoText,
} from '../../services/project-todos';
import { allSessions, findSession, sessionListBus } from '../../services/session-list';
import { installSwcodeBase, readSwcodeBase, removeSwcodeBase, swcodeBaseBus } from '../../services/swcode-base';
import styles from './project-page.css?inline';

import type { OutlineItem } from '@syware/jlib';
import type { SessionDefaults } from '../../../../shared/protocol/choices.schema';
import type { Project, ProjectTodo } from '../../../../shared/protocol/project.schema';
import type { ProjectSkill, SwcodeBaseStatus } from '../../../../shared/protocol/skill.schema';
import type { ConfigSection, ProjectTab } from '../../lib/project/project-tabs';
import type { SwcodeBasePlace, SwcodeBaseRead } from '../../types/swcode-base.types';

const APP_NAME = 'swcode';
const NOT_FOUND = 'This project is not on the daemon';
// What the defaults card says it shows: the project's own, or the app's until it has some.
const DEFAULTS_SET = 'Set for this project. The composer still changes them for one session.';
const DEFAULTS_APP =
  'The app’s defaults, until you pick otherwise. The composer still changes them for one session.';
const SKILLS_NOTE =
  'Read in your ~/.agents/skills and the project’s .agents/skills. The agent is told of those on, and each is a / command in the composer.';
// The card of swcode's own skill: what it says, each place's button, as swcode-base is there or not, and what the
// person agrees to before it leaves a place. The daemon installs and removes it with npx skills, on the project's host.
const SWCODE_BASE_NOTE =
  'swcode’s skill of coding rules, installed with npx skills from bioleyl/swcode. A project finds it in its own .agents/skills, or in your ~/.agents/skills, where every project does.';
const SWCODE_BASE_BUTTONS: Readonly<
  Record<SwcodeBasePlace, Record<'absent' | 'present', { icon: string; label: string }>>
> = {
  home: {
    absent: { icon: 'download', label: 'Install for all projects' },
    present: { icon: 'trash', label: 'Remove from your home' },
  },
  project: {
    absent: { icon: 'download', label: 'Install in this project' },
    present: { icon: 'trash', label: 'Remove from this project' },
  },
};
const SWCODE_BASE_REMOVAL: Readonly<Record<SwcodeBasePlace, { confirm: string; heading: string; text: string }>> =
  {
    home: {
      confirm: 'Remove',
      heading: 'Remove swcode-base from your home?',
      text: 'npx skills deletes it from ~/.agents/skills, which every project reads. A project’s own copy stays.',
    },
    project: {
      confirm: 'Remove',
      heading: 'Remove swcode-base from this project?',
      text: 'npx skills deletes it from the project’s .agents/skills and skills-lock.json. The copy in your home stays.',
    },
  };
const UNREACHABLE = 'The daemon did not answer.';
const TODOS_NOTE = 'What this project still has to do. A new session can pin them to its first message.';
const TODO_PLACEHOLDER = 'What needs doing?';
const TODO_DELETE_NOTE = 'It is removed from this project’s todos.';
const UNTRUSTED_NOTE =
  'Its AGENTS.md and its own skills are kept from the agent, and its commands keep their sandbox. Trust a folder whose files you know: the agent follows what they say as your instructions.';
const AFTER_EDIT_NOTE = 'A command run on each file the agent writes; what it says goes back to the agent.';
const AFTER_EDIT_SAVED = 'The check after each edit is saved';
const AFTER_EDIT_CLEARED = 'No check runs after an edit any more';
const NOTIFICATIONS_NOTE = 'Tell me on this device when one of its sessions needs me, ends or fails.';
const LOOK_NOTE = 'How the project shows in the nav and in its sessions’ tabs.';
// How long a section opened from its address is kept in place while the cards above it fill, in frames to wait for the
// page to show and in milliseconds after; what only a person scrolling sends lets it go sooner.
const SHOW_FRAMES = 60;
const KEEP_SECTION_MS = 1_500;
const PERSON_SCROLLS = ['wheel', 'touchmove', 'keydown'] as const;
// A phone's header holds the pin and Remove as icons alone, or the buttons would take two rows.
const PHONE_WIDTH = '(max-width: 720px)';
const REMOVE_LABEL = 'Remove';
const PINS = {
  pinned: { hint: 'Take the project out of the nav’s Pinned', icon: 'pin-off', label: 'Unpin' },
  unpinned: { hint: 'Keep the project at the top of the nav', icon: 'pin', label: 'Pin to nav' },
} as const;
const CONFIG_OUTLINE: OutlineItem<ConfigSection>[] = CONFIG_SECTIONS.map((id) => ({
  id,
  label: CONFIG_SECTION_LABELS[id],
}));
const CONFIG_TAB: ProjectTab = 'config';
const SERVERS_SECTION: ConfigSection = 'mcp';
// A skill's line under its name: where it is, then the start of what it is for.
const MAX_SKILL_LINE = 100;
const ELLIPSIS = '…';
const LINE_SEPARATOR = ' · ';

const clipped = (text: string): string =>
  text.length <= MAX_SKILL_LINE ? text : `${text.slice(0, MAX_SKILL_LINE).trimEnd()}${ELLIPSIS}`;

const skillLineOf = (skill: ProjectSkill): string =>
  [SKILL_ORIGIN_LABELS[skill.origin], clipped(skill.description)]
    .filter((part) => part !== '')
    .join(LINE_SEPARATOR);

/** A failed read, as the skills' or the swcode-base load state tells it. */
class Unread extends Error {}

/**
 * A project, where its folder is, with its pin in the header, in tabs each with its own address: its sessions, the
 * newest first, each with its delete button; its todos; its code health; the skills its sessions find, each turned on
 * or off with its switch, and swcode-base; and its config, one page of sections beside an outline (what new sessions
 * start with, the check after an edit, its colour and pin, what the folder may do, its MCP servers and tokens, its schedules, its notifications),
 * each section with an address of its own.
 */
export class ProjectPage extends ScElement {
  static readonly selector = 'project-page';

  readonly route = this.useAttributes({
    id: () => this.render(),
    section: (section) => this.showSection(isConfigSection(section) ? section : undefined),
    tab: (tab) => this.showTab(isProjectTab(tab) ? tab : DEFAULT_PROJECT_TAB),
  });

  // The project whose skills are read, or being read: they are read again only for another one.
  private _skillsOf: string | undefined;
  // Where swcode-base is, as the buttons last drew it, so each knows what it does; none while it is read.
  private _swcodeBase: SwcodeBaseStatus | undefined;
  // The card's load state, taken once its shadow is up: ref takes one component per class.
  private _swcodeBaseState?: JlLoadState;
  // Each skill's switch, by its name, as last drawn.
  private readonly _switches = new Map<string, JlSwitch>();
  // The project and its check after an edit as the field last showed them: it is written again only when they change.
  private _phone = false;
  private _afterEditShown = '';
  // Each todo's row, by its id: a row stays itself when the lists change, so one being edited keeps what was typed.
  private readonly _todoRows = new Map<string, ScTodoRow>();

  private readonly _refs = this.useRefs((ref) => ({
    afterEditForm: ref<HTMLFormElement>('.after-edit-form'),
    afterEditInput: ref<JlInput>('.after-edit-input'),
    allowed: ref(ScProjectAllowed),
    choices: ref(ScSessionChoices),
    color: ref<JlSelect>('.color'),
    defaults: ref<JlCard>('.defaults'),
    empty: ref(JlEmpty),
    health: ref(ScCodeHealth),
    healthTab: ref<JlTabPanel>('.health-tab'),
    list: ref(ScSessionList),
    mcp: ref(ScProjectMcp),
    newSession: ref<JlButton>('.new-session'),
    notifications: ref<JlSwitch>('.notifies'),
    outline: ref<JlOutline<ConfigSection>>('.outline'),
    page: ref(JlPage),
    pin: ref<JlButton>('.pin'),
    pinned: ref<JlSwitch>('.pinned'),
    remove: ref<JlButton>('.remove'),
    reset: ref<JlButton>('.reset'),
    sandbox: ref(ScProjectSandbox),
    schedules: ref(ScProjectSchedules),
    skillList: ref('.skill-list'),
    skillsState: ref(JlLoadState),
    swcodeBaseInHome: ref<JlButton>('.swcode-base .in-home'),
    swcodeBaseInProject: ref<JlButton>('.swcode-base .in-project'),
    tabs: ref(JlTabs),
    todoForm: ref<HTMLFormElement>('.todo-form'),
    todoInput: ref(JlInput),
    todoList: ref('.todo-list'),
    todosEmpty: ref<JlEmpty>('.todos-empty'),
    tokens: ref(ScProjectTokens),
    trust: ref<JlButton>('.trust'),
    untrusted: ref<JlAlert>('.untrusted'),
  }));

  templateHtml(): Node {
    return (
      <JlPage appName={APP_NAME} width="standard">
        <JlButton slot="actions" class="pin" variant="ghost" />
        <JlButton slot="actions" class="remove" icon="trash" variant="ghost" hint="Remove the project" />
        <JlButton slot="actions" class="new-session" icon="plus" variant="primary" label="New session" />
        <JlAlert class="untrusted" tone="warn" heading="You have not trusted this folder" hidden>
          {UNTRUSTED_NOTE}
          <JlButton slot="actions" class="trust" label="Trust this folder" size="sm" />
        </JlAlert>
        <JlTabs label="Project">
          <JlTabPanel
            name="sessions"
            label={PROJECT_TAB_LABELS.sessions.label}
            icon={PROJECT_TAB_LABELS.sessions.icon}>
            <ScSessionList class="sessions" removable />
            <JlEmpty
              icon="message"
              heading="No sessions yet"
              description="A new session works in this project’s folder."
            />
          </JlTabPanel>
          <JlTabPanel name="todos" label={PROJECT_TAB_LABELS.todos.label} icon={PROJECT_TAB_LABELS.todos.icon}>
            <JlCard class="todos" heading="Todos" description={TODOS_NOTE}>
              <form class="todo-form">
                <JlField label="New todo">
                  <JlInput
                    class="todo-input"
                    autocomplete="off"
                    placeholder={TODO_PLACEHOLDER}
                    maxlength={String(MAX_TODO_TEXT)}
                  />
                </JlField>
                <JlButton type="submit" icon="plus" label="Add" />
              </form>
              <div class="todo-list" />
              <JlEmpty
                class="todos-empty"
                icon="list-checks"
                heading="No todos yet"
                description="Add what this project needs doing."
              />
            </JlCard>
          </JlTabPanel>
          <JlTabPanel
            class="health-tab"
            name="health"
            label={PROJECT_TAB_LABELS.health.label}
            icon={PROJECT_TAB_LABELS.health.icon}>
            <ScCodeHealth />
          </JlTabPanel>
          <JlTabPanel name="skills" label={PROJECT_TAB_LABELS.skills.label} icon={PROJECT_TAB_LABELS.skills.icon}>
            <div class="side">
              <JlCard class="skills" heading="Skills" description={SKILLS_NOTE}>
                <JlLoadState skeleton="rows" count={3}>
                  <div class="skill-list" />
                  <JlEmpty
                    slot="empty"
                    icon="book-open"
                    heading="No skills here"
                    description="A skill is a folder with its SKILL.md, in .agents/skills of the project or of your home."
                  />
                </JlLoadState>
              </JlCard>
              <JlCard class="swcode-base" heading="swcode-base" description={SWCODE_BASE_NOTE}>
                <JlLoadState class="base-state" skeleton="rows" count={1}>
                  <div class="base-actions">
                    <JlButton class="in-project" variant="ghost" />
                    <JlButton class="in-home" variant="ghost" />
                  </div>
                </JlLoadState>
              </JlCard>
            </div>
          </JlTabPanel>
          <JlTabPanel name="config" label={PROJECT_TAB_LABELS.config.label} icon={PROJECT_TAB_LABELS.config.icon}>
            <div class="config">
              <JlOutline<ConfigSection> class="outline" label="Config" items={CONFIG_OUTLINE} />
              <div class="config-sections">
                <section data-section="sessions">
                  <JlCard class="defaults" heading={CONFIG_SECTION_LABELS.sessions}>
                    <ScSessionChoices />
                    <JlButton
                      class="reset"
                      variant="ghost"
                      size="sm"
                      icon="refresh"
                      label="Use the app’s defaults"
                    />
                  </JlCard>
                </section>
                <section data-section="after-edit">
                  <JlCard
                    class="after-edit"
                    heading={CONFIG_SECTION_LABELS['after-edit']}
                    description={AFTER_EDIT_NOTE}>
                    <form class="after-edit-form">
                      <JlField label="Command" hint="{file} stands for the file the agent wrote. Empty for none.">
                        <JlInput
                          class="after-edit-input"
                          autocomplete="off"
                          placeholder="npx biome check --write {file}"
                          maxlength={String(MAX_AFTER_EDIT)}
                        />
                      </JlField>
                      <JlButton type="submit" label="Save" />
                    </form>
                  </JlCard>
                </section>
                <section data-section="look">
                  <JlCard class="look" heading={CONFIG_SECTION_LABELS.look} description={LOOK_NOTE}>
                    <div class="rows">
                      <JlField label="Colour" orientation="horizontal">
                        <JlSelect class="color" options={colorOptions('Picked for it')} />
                      </JlField>
                      <JlSwitch class="pinned" label="Pinned at the top of the nav" />
                    </div>
                  </JlCard>
                </section>
                <section data-section="trust">
                  <ScProjectSandbox />
                </section>
                <section data-section="allowed">
                  <ScProjectAllowed />
                </section>
                <section data-section="mcp">
                  <ScProjectMcp />
                  <ScProjectTokens />
                </section>
                <section data-section="schedules">
                  <ScProjectSchedules />
                </section>
                <section data-section="notifications">
                  <JlCard class="notifications">
                    <JlSwitch
                      class="notifies"
                      label={CONFIG_SECTION_LABELS.notifications}
                      description={NOTIFICATIONS_NOTE}
                    />
                  </JlCard>
                </section>
              </div>
            </div>
          </JlTabPanel>
        </JlTabs>
      </JlPage>
    );
  }

  templateCss(): string {
    return css`${BASE_STYLES}${styles}`;
  }

  onConnect(): void {
    const { choices } = this._refs;
    this._refs.tabs.events.register('change', (tab) => this.pickTab(tab));
    this._refs.remove.events.register('press', () => askToRemoveProject(this.route.id ?? ''));
    this._refs.trust.events.register('press', () => setProjectTrust(this.route.id ?? '', true));
    this._refs.reset.events.register('press', () => this.saveDefaults(undefined));
    this._refs.notifications.events.register('change', (on) => setProjectNotifications(this.route.id ?? '', on));
    this._refs.pin.events.register('press', () => this.togglePin());
    this.watchPhoneWidth();
    this._refs.pinned.events.register('change', (pinned) => setProjectPinned(this.route.id ?? '', pinned));
    this._refs.color.events.register('change', (color) => this.saveColor(color));
    this._refs.health.events.register('counted', (count) =>
      this._refs.healthTab.badge.set(count === 0 ? '' : String(count))
    );
    this.wireOutline();
    this.watchServers();
    this._refs.skillsState.events.register('retry', () => this.loadSkills(this.route.id ?? ''));
    this._refs.swcodeBaseInProject.events.register('press', () => void this.changeSwcodeBase('project'));
    this._refs.swcodeBaseInHome.events.register('press', () => void this.changeSwcodeBase('home'));
    this.on(this._refs.todoForm, 'submit', (event) => {
      event.preventDefault();
      this.addTodo();
    });
    this.on(this._refs.afterEditForm, 'submit', (event) => {
      event.preventDefault();
      this.saveAfterEdit();
    });
    choices.events.register('preset', (preset) => this.changeDefault({ preset }));
    choices.events.register('mode', (mode) => this.changeDefault({ mode }));
    choices.events.register('thinking', (thinking) => this.changeDefault({ thinking }));
    choices.events.register('concise', (concise) => this.changeDefault({ concise }));
    this.onBus(projectListBus, 'changed', () => this.render());
    this.onBus(sessionListBus, 'changed', () => this.render());
    this.onBus(presetsBus, 'changed', () => this.render());
    this.onBus(daemonStatusBus, 'changed', () => this.render());
    this.onBus(swcodeBaseBus, 'changed', (read) => this.redrawSwcodeBase(read));
    this.render();
  }

  private project(): Project | undefined {
    return findProject(this.route.id ?? '');
  }

  /** What the project's new sessions start with now: its own defaults, else the app's. */
  private defaultsOf(project: Project): SessionDefaults {
    const state = daemonState();
    return project.defaults ?? appDefaults(state.kind === 'ready' ? state.status.thinking : undefined);
  }

  /** One choice changed: the project keeps all four from then on, the others as they showed. */
  private changeDefault(choice: Partial<SessionDefaults>): void {
    const project = this.project();
    if (!project) {
      return;
    }
    this.saveDefaults({ ...this.defaultsOf(project), ...choice });
  }

  private saveDefaults(defaults: SessionDefaults | undefined): void {
    const projectId = this.route.id ?? '';
    daemon.send({ projectId, type: 'setProjectDefaults', ...(defaults === undefined ? {} : { defaults }) });
  }

  private render(): void {
    const project = this.project();
    this._refs.page.heading.set(project?.name ?? NOT_FOUND);
    this._refs.page.description.set(project ? placeText(project.host, project.path) : '');
    this._refs.tabs.hidden = !project;
    this._refs.newSession.href.set(project ? hrefOf(newSessionPath(project.id)) : '');
    this._refs.newSession.hidden = !project;
    this._refs.remove.hidden = !project;
    this._refs.pin.hidden = !project;
    const sessions = project ? sessionsInProject(project, allSessions()) : [];
    this._refs.list.groups.set([{ sessions }]);
    this._refs.empty.hidden = !project || sessions.length > 0;
    if (!project) {
      return;
    }
    this.renderDefaults(project);
    this.renderAfterEdit(project);
    this._refs.untrusted.hidden = project.untrusted !== true;
    this._refs.sandbox.project.set(project);
    this._refs.allowed.project.set(project);
    this._refs.schedules.project.set(project);
    this._refs.mcp.project.set(project);
    this._refs.tokens.project.set(project);
    this._refs.notifications.checked.set(project.notificationsOff !== true);
    this._refs.health.project.set(project);
    this.renderLook(project);
    this.renderTodos(project);
    this.renderSkills(project);
    if (this._skillsOf !== project.id) {
      this.forgetSkills();
      this.loadSkills(project.id);
      this.loadSwcodeBase(project.id);
    }
  }

  /** The pin in the header and the Config tab's colour and switch, as the project has them. */
  private renderLook(project: Project): void {
    const look = PINS[project.pinned === true ? 'pinned' : 'unpinned'];
    this._refs.pin.icon.set(look.icon);
    this._refs.pin.label.set(this._phone ? '' : look.label);
    this._refs.pin.hint.set(look.hint);
    this._refs.pinned.checked.set(project.pinned === true);
    this._refs.color.value.set(project.color ?? DEFAULT_COLOR);
  }

  /** On a phone the header's pin and Remove show their icons alone; wider, their words too. */
  private watchPhoneWidth(): void {
    const query = window.matchMedia(PHONE_WIDTH);
    const follow = (phone: boolean): void => {
      this._phone = phone;
      this._refs.remove.label.set(phone ? '' : REMOVE_LABEL);
      const project = findProject(this.route.id ?? '');
      if (project !== undefined) {
        this.renderLook(project);
      }
    };
    follow(query.matches);
    query.addEventListener('change', (event) => follow(event.matches), { signal: this.killSignal });
  }

  private togglePin(): void {
    const project = this.project();
    if (project) {
      setProjectPinned(project.id, project.pinned !== true);
    }
  }

  /** A colour chosen: one of the computers', or the one picked from the project's id again. */
  private saveColor(chosen: string): void {
    const color = ComputerColorSchema.safeParse(chosen);
    setProjectColor(this.route.id ?? '', color.success ? color.data : undefined);
  }

  /**
   * The Config tab's outline: an entry pressed scrolls to its section, and the section read is the address's, so a
   * reload or a link comes back to it.
   */
  private wireOutline(): void {
    const sections = new Map(
      CONFIG_SECTIONS.map((id) => [id, this.getElement<HTMLElement>(`section[data-section="${id}"]`)])
    );
    this._refs.outline.watch(sections);
    this._refs.outline.events.register('select', (id) => {
      sections.get(id)?.scrollIntoView({ behavior: 'smooth', block: 'start' });
      this.keepSection(id);
    });
    this._refs.outline.events.register('change', (id) => this.keepSection(id));
  }

  private keepSection(section: ConfigSection): void {
    history.replaceState(history.state, '', hrefOf(projectSectionPath(this.route.id ?? '', CONFIG_TAB, section)));
  }

  /** The section the address names, scrolled to once the tab shows it. */
  private showSection(section: ConfigSection | undefined): void {
    if (section === undefined) {
      return;
    }
    this._refs.outline.value.set(section);
    const target = this.getElement<HTMLElement>(`section[data-section="${section}"]`);
    const sections = this.getElement<HTMLElement>('.config-sections');
    const kept = new AbortController();
    const keep = (): void => target.scrollIntoView({ block: 'start' });
    // The page shows a frame or more after its address changed: the section is scrolled to once it is laid out.
    const whenShown = (frames: number): void => {
      if (target.getClientRects().length > 0) {
        keep();
        return;
      }
      if (frames > 0) {
        requestAnimationFrame(() => whenShown(frames - 1));
      }
    };
    whenShown(SHOW_FRAMES);
    // The cards above it fill as their data comes and push it down: it is kept in place a moment, unless the person
    // scrolls.
    const resized = new ResizeObserver(() => keep());
    resized.observe(sections);
    const release = (): void => {
      resized.disconnect();
      kept.abort();
    };
    for (const type of PERSON_SCROLLS) {
      window.addEventListener(type, release, { once: true, signal: kept.signal });
    }
    setTimeout(release, KEEP_SECTION_MS);
  }

  /** The tab the page shows: the one its address names, or the sessions when it names none yet. */
  private showTab(tab: ProjectTab): void {
    this._refs.tabs.value.set(tab);
  }

  /** The MCP servers are read, which starts them, only while their section is in view. */
  private watchServers(): void {
    const seen = new IntersectionObserver((entries) =>
      this._refs.mcp.active.set(entries.at(-1)?.isIntersecting === true)
    );
    seen.observe(this.getElement<HTMLElement>(`section[data-section="${SERVERS_SECTION}"]`));
    this.killSignal.addEventListener('abort', () => seen.disconnect(), { once: true });
  }

  /** A tab picked: the address follows, without leaving the page and what it holds. */
  private pickTab(tab: string): void {
    if (!isProjectTab(tab)) {
      return;
    }
    history.replaceState(history.state, '', hrefOf(projectTabPath(this.route.id ?? '', tab)));
  }

  /** Another project's skills leave at once: its switches would turn them on or off for that one. */
  private forgetSkills(): void {
    this._switches.clear();
    this._refs.skillList.replaceChildren();
    this._refs.skillsState.state.set('loading');
  }

  /** Reads the skills the project's sessions find, on its host: what failed shows in their card, with Try again. */
  private loadSkills(projectId: string): void {
    this._skillsOf = projectId;
    void this._refs.skillsState.load({
      draw: () => this.drawSkills(findProject(projectId)),
      fetch: () => this.fetchSkills(projectId),
      isEmpty: (skills) => skills.length === 0,
    });
  }

  private async fetchSkills(projectId: string): Promise<readonly ProjectSkill[]> {
    const read = await readProjectSkills(projectId);
    if (read === undefined) {
      return this.failSkills(UNREACHABLE);
    }
    if (read.problem !== undefined) {
      return this.failSkills(read.problem);
    }
    return read.skills;
  }

  private failSkills(problem: string): never {
    this._refs.skillsState.errorText.set(problem);
    throw new Unread(problem);
  }

  /** A switch each, as the project has it: a jl-* event does not bubble, so each switch has its own. */
  private drawSkills(project: Project | undefined): void {
    if (!project || project.id !== this._skillsOf) {
      return;
    }
    this._switches.clear();
    for (const skill of foundSkills(project.id)) {
      const toggle = createElement(JlSwitch, {
        attrs: { 'data-skill': skill.name },
        props: { checked: isSkillOn(project, skill.name), description: skillLineOf(skill), label: skill.name },
      });
      toggle.events.register('change', (on) => setProjectSkill(project.id, skill.name, on));
      this._switches.set(skill.name, toggle);
    }
    this._refs.skillList.replaceChildren(...this._switches.values());
  }

  /** The switches follow the project, in place: the one just pressed keeps its focus. */
  private renderSkills(project: Project): void {
    for (const [name, toggle] of this._switches) {
      toggle.checked.set(isSkillOn(project, name));
    }
  }

  /** The card's load state, made with the page: ref takes one component per class, and there are two here. */
  private swcodeBaseState(): JlLoadState {
    this._swcodeBaseState ??= this.getElement<JlLoadState>('jl-load-state.base-state');
    return this._swcodeBaseState;
  }

  /**
   * Reads where swcode-base is for this project: what failed shows in its card, with Try again. Another project's
   * answer leaves at once: its buttons would act on what that one holds.
   */
  private loadSwcodeBase(projectId: string): void {
    this._swcodeBase = undefined;
    void this.swcodeBaseState().load({
      draw: (status: SwcodeBaseStatus) => this.drawSwcodeBase(status),
      fetch: () => this.fetchSwcodeBase(projectId),
    });
  }

  private async fetchSwcodeBase(projectId: string): Promise<SwcodeBaseStatus> {
    const read = await readSwcodeBase(projectId);
    if (read === undefined) {
      return this.failSwcodeBase(UNREACHABLE);
    }
    if (read.problem !== undefined) {
      return this.failSwcodeBase(read.problem);
    }
    return read;
  }

  private failSwcodeBase(problem: string): never {
    this.swcodeBaseState().errorText.set(problem);
    throw new Unread(problem);
  }

  /** Each place's button: install swcode-base where it is not, take it out where it is. */
  private drawSwcodeBase(status: SwcodeBaseStatus): void {
    this._swcodeBase = status;
    this.drawSwcodeBaseButton('project', status);
    this.drawSwcodeBaseButton('home', status);
  }

  private drawSwcodeBaseButton(place: SwcodeBasePlace, status: SwcodeBaseStatus): void {
    const look = SWCODE_BASE_BUTTONS[place][isSwcodeBaseIn(status, place) ? 'present' : 'absent'];
    const button = this.swcodeBaseButton(place);
    button.label.set(look.label);
    button.icon.set(look.icon);
  }

  private swcodeBaseButton(place: SwcodeBasePlace): JlButton {
    const buttons: Record<SwcodeBasePlace, JlButton> = {
      home: this._refs.swcodeBaseInHome,
      project: this._refs.swcodeBaseInProject,
    };
    return buttons[place];
  }

  /**
   * The daemon answered elsewhere. An answer for this project draws the buttons; one for this computer's home alone
   * (the startup offer) is asked again for this project, whose home may be on another host; another project's
   * changes nothing.
   */
  private redrawSwcodeBase(read: SwcodeBaseRead): void {
    const projectId = this.route.id ?? '';
    if (this._swcodeBase === undefined) {
      return;
    }
    if (read.projectId === undefined) {
      void readSwcodeBase(projectId);
      return;
    }
    if (read.projectId === projectId) {
      this.drawSwcodeBase(read.status);
    }
  }

  /** A place's button pressed: swcode-base goes there, or leaves it once the person agreed. */
  private async changeSwcodeBase(place: SwcodeBasePlace): Promise<void> {
    const status = this._swcodeBase;
    if (status === undefined) {
      return;
    }
    const projectId = this.route.id ?? '';
    if (!isSwcodeBaseIn(status, place)) {
      await this.writeSwcodeBase(place, () => installSwcodeBase(place, projectId));
      return;
    }
    const removal = SWCODE_BASE_REMOVAL[place];
    if (!(await confirmDialog({ confirmLabel: removal.confirm, heading: removal.heading, text: removal.text }))) {
      return;
    }
    await this.writeSwcodeBase(place, () => removeSwcodeBase(place, projectId));
  }

  /**
   * Asks the daemon, the place's button turning meanwhile. What it did shows in place: the bus draws the buttons
   * again, and the Skills card is read again, with swcode-base or without it. A failure is a toast.
   */
  private async writeSwcodeBase(
    place: SwcodeBasePlace,
    write: () => Promise<SwcodeBaseStatus | undefined>
  ): Promise<void> {
    const button = this.swcodeBaseButton(place);
    button.loading.set(true);
    const written = await write();
    button.loading.set(false);
    if (written === undefined) {
      toast({ heading: UNREACHABLE, tone: 'danger' });
      return;
    }
    if (written.problem !== undefined) {
      toast({ heading: written.problem, tone: 'danger' });
      return;
    }
    this.loadSkills(this.route.id ?? '');
  }

  /** The choices a new session starts with, the default preset shown as itself; whose they are, and the way back. */
  private renderDefaults(project: Project): void {
    const defaults = this.defaultsOf(project);
    const presets = presetChoices();
    const panel = this._refs.choices;
    panel.choices.set(presets);
    panel.preset.set(presetOf(presets, defaults.preset)?.id ?? '');
    panel.mode.set(defaults.mode);
    panel.thinking.set(defaults.thinking);
    panel.concise.set(defaults.concise);
    this._refs.defaults.description.set(project.defaults ? DEFAULTS_SET : DEFAULTS_APP);
    this._refs.reset.hidden = !project.defaults;
  }

  /**
   * The project's check after an edit, in its field: written there when the project's own changes, never over what
   * the person is typing, since the page draws itself again at every change of the sessions.
   */
  private renderAfterEdit(project: Project): void {
    const kept = `${project.id}\n${project.afterEdit ?? ''}`;
    if (kept === this._afterEditShown) {
      return;
    }
    this._afterEditShown = kept;
    this._refs.afterEditInput.value.set(project.afterEdit ?? '');
  }

  private saveAfterEdit(): void {
    const project = this.project();
    if (!project) {
      return;
    }
    const command = this._refs.afterEditInput.value.get().trim();
    setProjectAfterEdit(project.id, command);
    toast({ heading: command === '' ? AFTER_EDIT_CLEARED : AFTER_EDIT_SAVED, tone: 'ok' });
  }

  /** The project's todos, each done or not, with its delete button; what it still has to do, or nothing yet. */
  private renderTodos(project: Project): void {
    const ids = new Set(project.todos.map((todo) => todo.id));
    for (const [id, row] of this._todoRows) {
      if (!ids.has(id)) {
        row.remove();
        this._todoRows.delete(id);
      }
    }
    for (const [index, todo] of project.todos.entries()) {
      this.placeTodoRow(project.id, todo, index);
    }
    this._refs.todosEmpty.hidden = project.todos.length > 0;
  }

  /** A todo's row, drawn as the todo is now, at its place in the list: one already there is left where it is. */
  private placeTodoRow(projectId: string, todo: ProjectTodo, index: number): void {
    const row = this._todoRows.get(todo.id) ?? this.todoRowOf(projectId, todo.id);
    const session = todo.sessionId === undefined ? undefined : findSession(todo.sessionId);
    row.todo.set(todo);
    row.checked.set(todo.done);
    row.sessionHref.set(session ? hrefOf(sessionPath(session.id)) : '');
    row.sessionTitle.set(session?.title ?? '');
    const current = this._refs.todoList.children.item(index);
    if (current !== row) {
      this._refs.todoList.insertBefore(row, current);
    }
  }

  private todoRowOf(projectId: string, todoId: string): ScTodoRow {
    const row = createElement(ScTodoRow, { props: { editable: true, removable: true } });
    row.events.register('change', (done) => setProjectTodoDone(projectId, todoId, done));
    row.events.register('remove', () => void this.deleteTodo(projectId, row.todo.get()));
    row.events.register('rename', (text) => setProjectTodoText(projectId, todoId, text));
    this._todoRows.set(todoId, row);
    return row;
  }

  /** The todo typed in the card's form joins the project, at the end of its list. */
  private addTodo(): void {
    const project = this.project();
    const text = this._refs.todoInput.value.get().trim();
    if (!project || text === '') {
      return;
    }
    addProjectTodo(project.id, text);
    this._refs.todoInput.value.set('');
  }

  private async deleteTodo(projectId: string, todo: ProjectTodo | undefined): Promise<void> {
    if (!todo) {
      return;
    }
    const agreed = await confirmDialog({
      confirmLabel: 'Delete',
      heading: `Delete “${todo.text}”?`,
      text: TODO_DELETE_NOTE,
      tone: 'danger',
    });
    if (agreed) {
      removeProjectTodo(projectId, todo.id);
    }
  }
}

ProjectPage.register();
