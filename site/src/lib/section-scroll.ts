/** How a section comes into view: smoothly when the person asked for it, at once when the page opens on it. */
const SMOOTH: ScrollIntoViewOptions = { behavior: 'smooth', block: 'start' };
const INSTANT: ScrollIntoViewOptions = { behavior: 'instant', block: 'start' };

/** The section the address names (`#install`), in a page's own shadow root, where the browser does not look. */
const sectionOf = (root: ShadowRoot, hash: string): Element | null =>
  hash.length > 1 ? root.getElementById(decodeURIComponent(hash.slice(1))) : null;

/**
 * Brings the section the address names into view, now and whenever the address's hash changes while the page shows:
 * the browser looks for an id in the document only, and a page's sections live in its shadow root.
 */
export function followHash(root: ShadowRoot, signal: AbortSignal): void {
  sectionOf(root, window.location.hash)?.scrollIntoView(INSTANT);
  window.addEventListener('hashchange', () => sectionOf(root, window.location.hash)?.scrollIntoView(SMOOTH), {
    signal,
  });
}
