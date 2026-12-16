const STORAGE_KEY = 'swcode.sidePanel';
const OPEN = 'open';
const CLOSED = 'closed';

/** Below this width the side panel slides over the page from the header's button instead of standing beside it. */
export const SIDE_PANEL_NARROW = '(max-width: 1100px)';

// Without storage, the choice lasts as long as the page.
const memory: { open: boolean | undefined } = { open: undefined };

/**
 * Whether the person chose to show the session page's side panel, as they last left it; nothing until they chose,
 * and the page then shows it while the session has something going on.
 */
export function sidePanelChoice(): boolean | undefined {
  try {
    const kept = localStorage.getItem(STORAGE_KEY);
    return kept === null ? undefined : kept !== CLOSED;
  } catch {
    return memory.open;
  }
}

/** Shows or hides the side panel, and keeps the choice for the next visit. */
export function setSidePanelOpen(open: boolean): void {
  memory.open = open;
  try {
    localStorage.setItem(STORAGE_KEY, open ? OPEN : CLOSED);
  } catch {
    // The choice stays in memory.
  }
}
