/** What a key press asks of the session tabs: a tab by its place, or the next session that needs the person. */
export type SessionTabKey = { kind: 'tab'; index: number } | { kind: 'nextNeedingYou' };
