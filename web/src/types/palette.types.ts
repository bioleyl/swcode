/** What a command of the palette does, by id. */
export type PaletteAction = 'device' | 'new-chat' | 'new-project' | 'new-session' | 'theme';

/** What a command of the palette stands for: one of its actions, a session, a project or a settings topic, or an
 * event a session's conversation says the search words in. */
export type PaletteTarget =
  | { kind: 'action'; action: PaletteAction }
  | { kind: 'session'; id: string }
  | { kind: 'match'; id: string; eventId: string }
  | { kind: 'project'; id: string }
  | { kind: 'topic'; id: string };

export type PaletteTargetMap = { [Target in PaletteTarget as Target['kind']]: Target };
