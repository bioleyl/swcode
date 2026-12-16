import { COMPUTER_COLORS } from '../../../../shared/protocol/desktop.schema';

import type { SelectOption } from '@syware/jlib';
import type { ComputerColor } from '../../../../shared/protocol/desktop.schema';

/** A select's value for no colour of one's own: a computer's default, a project's colour picked from its id. */
export const DEFAULT_COLOR = 'default';

/** What each colour is called in a select. */
export const COLOR_LABELS: Readonly<Record<ComputerColor, string>> = {
  amber: 'Amber',
  blue: 'Blue',
  green: 'Green',
  orange: 'Orange',
  pink: 'Pink',
  red: 'Red',
  slate: 'Slate',
  teal: 'Teal',
  violet: 'Violet',
};

/** The colours as a select offers them, after the default, worded by `defaultLabel`. */
export const colorOptions = (defaultLabel: string): SelectOption[] => [
  { label: defaultLabel, value: DEFAULT_COLOR },
  ...COMPUTER_COLORS.map((color) => ({ label: COLOR_LABELS[color], value: color })),
];
