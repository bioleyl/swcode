import { Jadis } from '@jadis/core';
import { JlBadge, JlButton, JlCodeBlock, JlIcon } from '@syware/jlib';

import ComputersDiagram from '../../components/computers-diagram';
import FeatureCard from '../../components/feature-card';
import FlowDiagram from '../../components/flow-diagram';
import ScreenShot from '../../components/screen-shot';
import '../../icons';

import { followHash } from '../../lib/section-scroll';
import { EXTERNAL_URL, INSTALL_COMMAND, PAGE_SELECTOR } from '../../site.constants';
import { linkHref, siteHref } from '../../site-paths';
import pageStyles from '../../styles/page.css?inline';
import {
  HOME_CHAT_POINTS,
  HOME_COMPUTER_POINTS,
  HOME_CONTROL,
  HOME_FEATURES,
  HOME_PHONE_POINTS,
  HOME_PLATFORMS,
  HOME_WORKFLOW_POINTS,
} from './home-page.constants';
import styles from './home-page.css?inline';

import type { HomeCard, Platform } from '../../types/home-page.types';

/** The sizes the screenshots show at: the hero's across the content, the others in half of it. */
const HERO_SHOT_SIZES = '(min-width: 74rem) 72rem, 94vw';
const HALF_SHOT_SIZES = '(min-width: 56rem) 36rem, 94vw';
const PHONE_SHOT_SIZES = '20rem';
const CHECK_ICON_SIZE = 18;

const cardsOf = (cards: ReadonlyArray<HomeCard>): Array<Node> =>
  cards.map((card) => (
    <FeatureCard
      icon={card.icon}
      heading={card.heading}
      text={card.text}
      href={siteHref(`/features#${card.feature}`)}
    />
  ));

const checksOf = (points: ReadonlyArray<string>): Node => (
  <ul class="checks">
    {points.map((point) => (
      <li>
        <JlIcon name="check" size={CHECK_ICON_SIZE} />
        <span>{point}</span>
      </li>
    ))}
  </ul>
);

const platformOf = (platform: Platform): Node => (
  <a class="platform" href={linkHref(platform.href)}>
    <span class="platform-icon">
      <JlIcon name={platform.icon} size={22} />
    </span>
    <strong>{platform.heading}</strong>
    <span class="platform-text">{platform.text}</span>
    <span class="more">
      {platform.action}
      <JlIcon name="arrow-right" size={16} />
    </span>
  </a>
);

/** The home page: what swcode is, what it does, and how to get it. */
export default class HomePage extends Jadis {
  static readonly selector = PAGE_SELECTOR.home;

  templateHtml(): Node {
    return (
      <>
        <section class="hero">
          <div class="container hero-text">
            <div class="badges">
              <JlBadge tone="accent" label="Open source · MIT" />
              <JlBadge label="Runs on your machine" />
            </div>
            <h1>
              A coding agent for the models <span class="accent">you run yourself</span>.
            </h1>
            <p class="lead">
              swcode puts a local LLM to work in your project. It reads and edits the code, runs the tests and
              fixes what breaks, while you follow along and steer it from your phone or any of your computers.
            </p>
            <div class="actions">
              <JlButton
                size="lg"
                variant="primary"
                icon="book-open"
                label="Get started"
                href={siteHref('/guide')}
              />
              <JlButton size="lg" icon="download" label="Download" href={EXTERNAL_URL.releases} />
            </div>
            <JlCodeBlock class="install" wrap language="bash" heading="Linux and WSL" code={INSTALL_COMMAND} />
          </div>
          <div class="container">
            <ScreenShot
              shot="code"
              eager
              sizes={HERO_SHOT_SIZES}
              alt="swcode in a project: the agent ran the tests it wrote, all four pass, and it sums up its fix; the projects and their sessions beside it."
            />
          </div>
        </section>

        <section class="section">
          <div class="container">
            <div class="heading center">
              <p class="eyebrow">How it works</p>
              <h2>Your model, your machine, your code</h2>
              <p class="lead">
                A small daemon runs the agent next to your projects and talks to the LLM server you already have.
                Your code never leaves for someone else’s cloud.
              </p>
            </div>
            <FlowDiagram />
          </div>
        </section>

        <section class="section alt" id="features">
          <div class="container">
            <div class="heading">
              <p class="eyebrow">Features</p>
              <h2>Everything an agent needs to finish the job</h2>
              <p class="lead">
                Built for the models you can run at home, so it keeps their prompts short, their cache warm and
                their work in view.
              </p>
            </div>
            <div class="grid">{cardsOf(HOME_FEATURES)}</div>
            <div class="actions see-all">
              <JlButton icon="arrow-right" label="See every feature" href={siteHref('/features')} />
            </div>
          </div>
        </section>

        <section class="section">
          <div class="container split">
            <div class="story">
              <p class="eyebrow">Workflows</p>
              <h2>A team of agents, drawn once</h2>
              <p class="lead">
                A product owner writes the tickets, a developer builds each one, a reviewer sends it back until the
                tests pass. Draw the team, hand it a brief, and read what each step reported.
              </p>
              {checksOf(HOME_WORKFLOW_POINTS)}
              <JlButton
                variant="ghost"
                icon="arrow-right"
                label="How workflows work"
                href={siteHref('/features#workflows')}
              />
            </div>
            <ScreenShot
              shot="workflow"
              sizes={HALF_SHOT_SIZES}
              alt="The workflow editor: Start, PO, Dev, Review with its Fix needed and Passed outputs, PO check and End."
            />
          </div>
        </section>

        <section class="section alt">
          <div class="container">
            <div class="heading">
              <p class="eyebrow">You stay in control</p>
              <h2>An agent that asks before it leaves its lane</h2>
              <p class="lead">
                Decide how much it does on its own, keep its commands in a sandbox, and take back anything a turn
                did.
              </p>
            </div>
            <div class="grid four">{cardsOf(HOME_CONTROL)}</div>
          </div>
        </section>

        <section class="section">
          <div class="container split reverse">
            <ComputersDiagram />
            <div class="story">
              <p class="eyebrow">Every computer, one app</p>
              <h2>All your machines, their models and their agents, in one place</h2>
              <p class="lead">
                Run swcode on the workstation with the big GPU, the mini PC that serves another model, the laptop
                with the project. One app holds them all and switches between them.
              </p>
              {checksOf(HOME_COMPUTER_POINTS)}
              <JlButton
                variant="ghost"
                icon="arrow-right"
                label="Add a computer"
                href={siteHref('/guide#computers')}
              />
            </div>
          </div>
        </section>

        <section class="section alt">
          <div class="container split">
            <div class="story">
              <p class="eyebrow">On your phone</p>
              <h2>Start it at your desk, steer it from the couch</h2>
              <p class="lead">
                Every session follows you to your phone: read what the agent did, answer its question, approve a
                command, send the next task.
              </p>
              {checksOf(HOME_PHONE_POINTS)}
              <JlButton variant="ghost" icon="arrow-right" label="Pair a phone" href={siteHref('/guide#phone')} />
            </div>
            <ScreenShot
              shot="phone"
              sizes={PHONE_SHOT_SIZES}
              alt="The same coding session on a phone, with the agent's summary and the composer."
            />
          </div>
        </section>

        <section class="section">
          <div class="container split reverse">
            <ScreenShot
              shot="chat"
              sizes={HALF_SHOT_SIZES}
              alt="A chat: a table comparing ETag and Last-Modified, then a Go handler written on request."
            />
            <div class="story">
              <p class="eyebrow">Code or chat</p>
              <h2>A chat beside the work</h2>
              <p class="lead">
                A Code session puts the agent to work in a project. A Chat is a conversation with your model in no
                project at all.
              </p>
              {checksOf(HOME_CHAT_POINTS)}
            </div>
          </div>
        </section>

        <section class="section alt">
          <div class="container">
            <div class="heading">
              <p class="eyebrow">Get it</p>
              <h2>Wherever you work</h2>
            </div>
            <div class="grid four">{HOME_PLATFORMS.map(platformOf)}</div>
          </div>
        </section>

        <section class="section cta">
          <div class="container cta-box">
            <div>
              <h2>Up and running in a few minutes</h2>
              <p class="lead">
                Point swcode at your LLM server, open a project, and ask for the change you want. The guide walks
                you through it.
              </p>
            </div>
            <div class="actions">
              <JlButton
                size="lg"
                variant="primary"
                icon="book-open"
                label="Read the guide"
                href={siteHref('/guide')}
              />
              <JlButton size="lg" icon="code-xml" label="Source on GitHub" href={EXTERNAL_URL.repo} />
            </div>
          </div>
        </section>
      </>
    );
  }

  templateCss(): string {
    return pageStyles + styles;
  }

  onConnect(): void {
    if (this.shadowRoot) {
      followHash(this.shadowRoot, this.killSignal);
    }
  }
}

HomePage.register();
