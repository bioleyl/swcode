import { css } from '@jadis/core';
import { JlAlert, JlButton, JlDialog, JlField, JlInput, JlSegmented, JlSelect } from '@syware/jlib';

import { LOCAL_HOST, NewFolderNameSchema } from '../../../../shared/protocol/project.schema';
import { BASE_STYLES, ScElement } from '../../base/sc-element';
import { childPath } from '../../lib/folders';
import { folderName } from '../../lib/format';
import { hostKey, hostLabel } from '../../lib/host-key';
import { ScFolderBrowser } from '../../molecules/sc-folder-browser';
import { askCreateProject, askFolders, askHosts } from '../../services/daemon-answers';
import { readSetupLink, useSetupLink } from '../../services/setup-link';
import styles from './sc-project-dialog.css?inline';

import type { SegmentedOption } from '@syware/jlib';
import type { HostOption, HostRef } from '../../../../shared/protocol/project.schema';
import type { SetupView } from '../../../../shared/protocol/setup-link.schema';
import type { Answer } from '../../types/answer.types';
import type { NewProject, ProjectSource, SourceView } from '../../types/project.types';

const SOURCES: Readonly<Record<ProjectSource, SourceView>> = {
  existing: {
    confirm: (folder) => `Use ${folderName(folder)}`,
    lead: 'Go to the folder the project works in, then use it.',
  },
  fresh: {
    confirm: (_folder, name) => (name === '' ? 'Create the folder' : `Create ${name}`),
    lead: 'Name the new folder, and go to the one it goes in.',
  },
  link: {
    confirm: (_folder, name) => (name === '' ? 'Set it up' : `Set up ${name}`),
    lead: 'Paste the link the project’s server gave you, then go to the folder its clone goes in.',
  },
};

/** What happens to the folder named, before its path. */
const MAKES: Readonly<Record<ProjectSource, string>> = { existing: '', fresh: 'Makes', link: 'Clones into' };

const NOT_A_LINK = 'This is not a setup link: copy the whole link, which starts with http:// or https://.';
// A link worth asking its server about; the daemon checks it whole.
const SETUP_LINK = /^https?:\/\/\S+\/api\/connect\/[\w-]{20,}$/i;

const LOCAL_OPTION: HostOption = { label: hostLabel(LOCAL_HOST), ref: LOCAL_HOST };

const SOURCE_OPTIONS: SegmentedOption<ProjectSource>[] = [
  { label: 'Existing folder', value: 'existing' },
  { label: 'New folder', value: 'fresh' },
  { label: 'From a link', value: 'link' },
];

const isSource = (value: string): value is ProjectSource => Object.hasOwn(SOURCES, value);
const sourceOf = (value: string): ProjectSource => (isSource(value) ? value : 'existing');

/** What a link is about to do, for the person to agree to: whose server, and what it gets to give. */
const setupNote = (setup: SetupView): string =>
  `${setup.service} at ${setup.server} gives ${setup.person} this project. git clones it and keeps your token for that address, and the project’s agent gets its MCP server’s tools.`;

/**
 * Makes a project: of a folder that exists, of a new one made there, or of a setup link, which clones it there and
 * connects it to its server, on the daemon's computer, one of its WSL distributions or an SSH endpoint. `created`
 * gives the project once the daemon made it.
 */
export class ScProjectDialog extends ScElement {
  static readonly selector = 'sc-project-dialog';

  readonly events = this.useEvents<{ created: NewProject }>();

  private _source: ProjectSource = 'existing';
  // Where the project goes, among the hosts the daemon offers.
  private _host: HostRef = LOCAL_HOST;
  private _hosts: HostOption[] = [LOCAL_OPTION];
  // Set while the daemon makes the project: its answer is for this dialog.
  private _making = false;

  // Counts the folders asked for: an answer is shown only when no other was asked for since.
  private _asked = 0;

  // What the link sets up, once its server said it, and the link it was asked for.
  private _setup: SetupView | undefined;
  private _link = '';

  private readonly _refs = this.useRefs((ref) => ({
    browser: ref(ScFolderBrowser),
    cancel: ref<JlButton>('.cancel'),
    confirm: ref<JlButton>('.confirm'),
    dialog: ref(JlDialog),
    host: ref(JlSelect),
    hostField: ref<JlField>('.where'),
    lead: ref('.lead'),
    link: ref<JlInput>('.link jl-input'),
    linkField: ref<JlField>('.link'),
    name: ref<JlInput>('.name jl-input'),
    nameField: ref<JlField>('.name'),
    problem: ref<JlAlert>('.problem'),
    setup: ref<JlAlert>('.setup'),
    sources: ref(JlSegmented),
    target: ref('.target'),
  }));

  templateHtml(): Node {
    return (
      <JlDialog heading="New project" size="lg">
        <div class="body">
          <JlField class="where" label="Where" hidden>
            <JlSelect />
          </JlField>
          <JlSegmented label="Folder" options={SOURCE_OPTIONS} value="existing" />
          <p class="lead" />
          <JlField class="link" label="Setup link" hidden>
            <JlInput autocomplete="off" placeholder="https://…/api/connect/…" />
          </JlField>
          <JlAlert class="setup" hidden />
          <JlField class="name" label="Folder name">
            <JlInput autocomplete="off" placeholder="my-project" />
          </JlField>
          <ScFolderBrowser />
          <p class="target" />
          <JlAlert class="problem" tone="danger" hidden />
        </div>
        <JlButton slot="actions" class="cancel" label="Cancel" />
        <JlButton slot="actions" class="confirm" variant="primary" />
      </JlDialog>
    );
  }

  templateCss(): string {
    return css`${BASE_STYLES}${styles}`;
  }

  onConnect(): void {
    this._refs.cancel.events.register('press', () => this._refs.dialog.close());
    this._refs.confirm.events.register('press', () => void this.make());
    this._refs.browser.events.register('go', (path) => void this.goTo(path));
    this._refs.sources.events.register('change', (value) => this.choose(sourceOf(value)));
    this._refs.name.events.register('input', () => this.render());
    this._refs.link.events.register('input', (link) => void this.readLink(link));
    this._refs.link.events.register('change', (link) => this.checkLink(link));
    this._refs.host.events.register('change', (key) => void this.chooseHost(key));
  }

  /** Opens the dialog; with a setup link, on what it sets up. */
  open(link = ''): void {
    // A clone under way is not let go of for another project: the dialog shows where it is.
    if (this._making) {
      this._refs.dialog.show();
      return;
    }
    this._refs.name.value.set('');
    this._refs.link.value.set(link);
    this.showProblem('');
    this._host = LOCAL_HOST;
    this.renderHosts();
    void this.loadHosts();
    this.choose(link === '' ? 'existing' : 'link');
    void this.goTo(undefined);
    this._refs.dialog.show();
    void this.readLink(link);
  }

  /** Asks the link's server what it sets up, as soon as the link is whole: the folder takes the project's name. */
  private async readLink(typed: string): Promise<void> {
    const link = typed.trim();
    this._link = link;
    this._setup = undefined;
    this.showProblem('');
    this.renderSetup();
    if (!SETUP_LINK.test(link)) {
      this.render();
      return;
    }
    const read = await readSetupLink(link);
    // Another link was pasted meanwhile: its own answer is the one to show.
    if (!this.isConnected || link !== this._link) {
      return;
    }
    if (read.ok) {
      this._setup = read.setup;
      this._refs.name.value.set(read.setup.folder);
    } else {
      this.showProblem(read.problem);
    }
    this.renderSetup();
    this.render();
  }

  /** Says that what was typed is no setup link, once the person is done with it. */
  private checkLink(typed: string): void {
    const link = typed.trim();
    if (link !== '' && !SETUP_LINK.test(link)) {
      this.showProblem(NOT_A_LINK);
    }
  }

  private renderSetup(): void {
    const setup = this._source === 'link' ? this._setup : undefined;
    this._refs.setup.hidden = setup === undefined;
    this._refs.setup.heading.set(setup?.project ?? '');
    this._refs.setup.description.set(setup === undefined ? '' : setupNote(setup));
  }

  /** The hosts to choose from, from the daemon: it lists only this computer when it knows no other. */
  private async loadHosts(): Promise<void> {
    const hosts = await askHosts();
    if (!hosts.ok || !this.isConnected) {
      return;
    }
    this._hosts = hosts.answer;
    this.renderHosts();
  }

  private showProblem(text: string): void {
    this._refs.problem.description.set(text);
    this._refs.problem.hidden = text === '';
  }

  /** Another host: its folders, from its usual folder, take the browser's place. */
  private async chooseHost(key: string): Promise<void> {
    this._host = this._hosts.find((option) => hostKey(option.ref) === key)?.ref ?? LOCAL_HOST;
    this.showProblem('');
    await this.goTo(undefined);
  }

  /** The hosts to choose from: shown once there is more than this computer. */
  private renderHosts(): void {
    this._refs.host.options.set(
      this._hosts.map((option) => ({ label: option.label, value: hostKey(option.ref) }))
    );
    this._refs.host.value.set(hostKey(this._host));
    this._refs.hostField.hidden = this._hosts.length < 2;
  }

  private choose(source: ProjectSource): void {
    this._source = source;
    this._refs.sources.value.set(source);
    this._refs.nameField.hidden = source === 'existing';
    this._refs.linkField.hidden = source !== 'link';
    this._refs.lead.textContent = SOURCES[source].lead;
    this.showProblem('');
    this.renderSetup();
    this.render();
    if (source === 'fresh') {
      this._refs.name.focus();
    }
    if (source === 'link') {
      this._refs.link.focus();
    }
  }

  /** Asks for a folder's subfolders; without a path, for the folder projects usually go in. */
  private async goTo(path: string | undefined): Promise<void> {
    this._refs.browser.loading();
    this.render();
    this._asked += 1;
    const asked = this._asked;
    const folders = await askFolders(this._host, path);
    // Another folder or host was picked meanwhile: its own answer is the one to show.
    if (!this.isConnected || !this._refs.dialog.open.get() || asked !== this._asked) {
      return;
    }
    if (!folders.ok) {
      this._refs.browser.failed(folders.problem);
      this.render();
      return;
    }
    this._refs.browser.show(folders.answer);
    this.render();
  }

  private async make(): Promise<void> {
    const folder = this._refs.browser.path;
    if (folder === undefined) {
      return;
    }
    this._making = true;
    this.showProblem('');
    this.render();
    const created = this._source === 'link' ? await this.setUp(folder) : await this.create(folder);
    this._making = false;
    if (!this.isConnected) {
      return;
    }
    if (!created.ok) {
      this.showProblem(created.problem);
      this.render();
      return;
    }
    this._refs.dialog.close();
    this.events.emit('created', created.answer);
  }

  private async create(folder: string): Promise<Answer<NewProject>> {
    const newFolder = this._source === 'fresh' ? this.newName() : undefined;
    const created = await askCreateProject(folder, this._host, newFolder);
    return created.ok ? { answer: { project: created.answer }, ok: true } : created;
  }

  /** Has the daemon set the link's project up in the folder. */
  private async setUp(folder: string): Promise<Answer<NewProject>> {
    const used = await useSetupLink({ folder, host: this._host, link: this._link, name: this.newName() ?? '' });
    if (!used.ok) {
      return used;
    }
    const { project, prompt, warning } = used;
    return { answer: { project, prompt, ...(warning === undefined ? {} : { warning }) }, ok: true };
  }

  /** The new folder's name, once it is one: a name, not a path. */
  private newName(): string | undefined {
    const parsed = NewFolderNameSchema.safeParse(this._refs.name.value.get());
    return parsed.success ? parsed.data : undefined;
  }

  /** Whether what was chosen is enough to make the project. */
  private ready(): boolean {
    if (this._refs.browser.path === undefined) {
      return false;
    }
    const named = this.newName() !== undefined;
    const enough: Readonly<Record<ProjectSource, boolean>> = {
      existing: true,
      fresh: named,
      link: named && this._setup !== undefined,
    };
    return enough[this._source];
  }

  private render(): void {
    const folder = this._refs.browser.path;
    const name = this._refs.name.value.get().trim();
    const made = this._source !== 'existing' && folder !== undefined && name !== '';
    this._refs.confirm.label.set(SOURCES[this._source].confirm(folder ?? '', name));
    this._refs.confirm.disabled.set(!this.ready() || this._making);
    this._refs.confirm.loading.set(this._making);
    this._refs.target.textContent = made ? `${MAKES[this._source]} ${childPath(folder, name)}` : '';
  }
}

ScProjectDialog.register();
