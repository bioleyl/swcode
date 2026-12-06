import { css } from '@jadis/core';
import { JlDialog } from '@syware/jlib';

import { BASE_STYLES, ScElement } from '../../base/sc-element';
import { folderName } from '../../lib/format';
import { gitLine } from '../../lib/git-state';
import { hostLabel } from '../../lib/host-key';
import { placeText } from '../../lib/hosts';
import styles from './sc-session-info.css?inline';

import type { ArchitectureView } from '../../../../shared/protocol/architecture.schema';
import type { Project } from '../../../../shared/protocol/project.schema';
import type { SessionSummary } from '../../../../shared/protocol/session.schema';
import type { GitState } from '../../types/git-state.types';

const GIT_LABEL = 'Git';
const PROJECT_LABEL = 'Project';
const NOT_READ = 'Not read yet.';
const NO_REPOSITORY = 'This folder is not in a git repository.';
const NAME_LABEL = 'Name';
const COMPUTER_LABEL = 'Computer';
const FOLDER_LABEL = 'Folder';
const WORKTREE_LABEL = 'Worktree';
const LANGUAGES_LABEL = 'Languages';
const FILE = 'file';
const FILES = 'files';

/** One fact of the project: its name, and what it is. */
const fact = (key: string, value: string): Node => (
  <p class="fact">
    <span class="key">{key}</span>
    <span class="value">{value}</span>
  </p>
);

/**
 * Where a session stands, as the header's info button opens: what its folder does in git, the project and the
 * computer it works in, and the languages its structure was read in. The header itself keeps only the title and the
 * state.
 */
export class ScSessionInfo extends ScElement {
  static readonly selector = 'sc-session-info';

  readonly session = this.useChange<SessionSummary | undefined>(undefined, () => this.render());
  readonly git = this.useChange<GitState | undefined>(undefined, () => this.render());
  readonly project = this.useChange<Project | undefined>(undefined, () => this.render());
  readonly architecture = this.useChange<ArchitectureView | undefined>(undefined, () => this.render());

  private readonly _refs = this.useRefs((ref) => ({
    dialog: ref(JlDialog),
    gitHint: ref('.git-hint'),
    gitLine: ref('.git-line'),
    languageFacts: ref('.language-facts'),
    languages: ref('.languages'),
    projectFacts: ref('.facts'),
  }));

  templateHtml(): Node {
    return (
      <JlDialog heading="This session" size="md">
        <section class="git">
          <h2 class="label">{GIT_LABEL}</h2>
          <p class="git-line" />
          <p class="git-hint" hidden />
        </section>
        <section class="project">
          <h2 class="label">{PROJECT_LABEL}</h2>
          <div class="facts" />
        </section>
        <section class="languages" hidden>
          <h2 class="label">{LANGUAGES_LABEL}</h2>
          <div class="language-facts" />
        </section>
      </JlDialog>
    );
  }

  templateCss(): string {
    return css`${BASE_STYLES}${styles}`;
  }

  /** Opens it on a session: what its folder does in git, and where it works. */
  show(
    session: SessionSummary,
    git: GitState | undefined,
    project: Project | undefined,
    architecture: ArchitectureView | undefined
  ): void {
    this.session.set(session);
    this.git.set(git);
    this.project.set(project);
    this.architecture.set(architecture);
    this._refs.dialog.show();
  }

  private render(): void {
    const session = this.session.get();
    if (session === undefined) {
      return;
    }
    this.renderGit(this.git.get());
    this.renderLanguages(this.architecture.get());
    this._refs.projectFacts.replaceChildren(
      fact(NAME_LABEL, this.project.get()?.name ?? folderName(session.workspace)),
      fact(COMPUTER_LABEL, hostLabel(session.host)),
      fact(FOLDER_LABEL, placeText(session.host, session.workspace)),
      ...(session.branch === undefined ? [] : [fact(WORKTREE_LABEL, `Its own, on ${session.branch}`)])
    );
  }

  /** The languages the project's structure was read in, the one with the most files first; hidden when there is none. */
  private renderLanguages(view: ArchitectureView | undefined): void {
    const counts = Object.entries(view?.read ?? {}).sort(([one, a], [two, b]) => b - a || one.localeCompare(two));
    this._refs.languages.hidden = counts.length === 0;
    this._refs.languageFacts.replaceChildren(
      ...counts.map(([language, count]) => fact(language, `${count} ${count === 1 ? FILE : FILES}`))
    );
  }

  /** What git says of the folder: its line and the sentence behind it, or why it could not say. */
  private renderGit(state: GitState | undefined): void {
    if (state === undefined) {
      this.say(NOT_READ, '');
      return;
    }
    if (state.problem !== undefined) {
      this.say(state.problem, '');
      return;
    }
    const line = gitLine(state);
    this.say(line?.text ?? NO_REPOSITORY, line?.hint ?? '');
  }

  private say(text: string, hint: string): void {
    this._refs.gitLine.textContent = text;
    this._refs.gitHint.textContent = hint;
    this._refs.gitHint.hidden = hint === '';
  }
}

ScSessionInfo.register();
