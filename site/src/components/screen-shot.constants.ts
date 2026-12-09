/** The size of a desktop shot (2880 × 1800 at twice the pixels) and of a feature's (1280 × 800, also twice). */
const DESKTOP_SHOT = { height: 1800, width: 2880 } as const;
const FEATURE_SHOT = { height: 1600, width: 2560, widths: [960, 1440, 2560] } as const;

/**
 * The screenshots `npm run screenshots` takes at the root (docs/) and scripts/make-images.ts makes into WebP, each at
 * the widths `srcset` offers (the last its full size, for the picture opened full screen), its own proportions, and
 * the title its full-screen view shows.
 */
export const SHOT = {
  changes: { file: 'screenshot-changes', title: 'What a turn changed', ...FEATURE_SHOT },
  chat: { file: 'screenshot-chat', title: 'A chat', ...DESKTOP_SHOT, widths: [960, 1440, 2880] },
  code: { file: 'screenshot-code', title: 'A coding session', ...DESKTOP_SHOT, widths: [960, 1440, 2160, 2880] },
  permission: { file: 'screenshot-permission', title: 'A permission asked', ...FEATURE_SHOT },
  phone: {
    file: 'screenshot-phone',
    height: 2532,
    title: 'On a phone',
    width: 1170,
    widths: [390, 780, 1170],
  },
  question: { file: 'screenshot-question', title: 'A question for you', ...FEATURE_SHOT },
  review: { file: 'screenshot-review', title: 'Review and commit', ...FEATURE_SHOT },
  subagents: { file: 'screenshot-subagents', title: 'Subagents at work', ...FEATURE_SHOT },
  workflow: { file: 'screenshot-workflow', title: 'The workflow editor', ...FEATURE_SHOT },
} as const;

export const SHOT_NAMES = [
  'changes',
  'chat',
  'code',
  'permission',
  'phone',
  'question',
  'review',
  'subagents',
  'workflow',
] as const;
export type ShotName = (typeof SHOT_NAMES)[number];

export const SHOT_THEMES = ['light', 'dark'] as const;
export type ShotTheme = (typeof SHOT_THEMES)[number];

/** The dark picture shows where the system asks for it; jlib's tokens follow the same setting. */
/** A picture opened full screen fills the window's width: the browser takes its biggest file there. */
export const FULL_SCREEN_SIZES = '100vw';

export const DARK_MEDIA = '(prefers-color-scheme: dark)';
