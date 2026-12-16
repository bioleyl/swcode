/** A page to prerender: the path it answers, and the file of dist/site it is written to. */
export interface PrerenderTarget {
  path: string;
  file: string;
}

/** The components' stylesheet, written once as a file that every shadow root of every page links to. */
export interface StyleFile {
  href: string;
  css: string;
}

export interface RenderedPage {
  head: string;
  body: string;
  /** The stylesheets the page's shadow roots link to. */
  styles: Array<StyleFile>;
}

/** What dist/server/entry-server.js gives the prerender script. */
export interface ServerEntry {
  prerenderTargets(): Array<PrerenderTarget>;
  renderPage(path: string): Promise<RenderedPage>;
  isShell(html: string): boolean;
  pageHtml(shell: string, page: RenderedPage): string;
  sitemapXml(): string;
  robotsTxt(): string;
}
