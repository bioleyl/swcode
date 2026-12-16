/** What the dialog asks before sessions are deleted: the question, then what goes and what stays. */
export interface DeleteQuestion {
  heading: string;
  text: string;
}

/** Whether a selection holds chats only, coding sessions only, or both: what their deletion takes differs. */
export type DeletedKinds = 'chats' | 'code' | 'mixed';

/** A select-all box over a list: nothing ticked, some, or every row that can be ticked. */
export type SelectAllState = 'none' | 'some' | 'all';
