import { z } from 'zod';

/** The UI proposals an agent drew for a session, newest first: the names of the pages in its mockups folder. */
export const MockupListSchema = z.object({ names: z.array(z.string()) });
export type MockupList = z.infer<typeof MockupListSchema>;
