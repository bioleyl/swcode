import { describe, expect, it } from 'vitest';

import { mockupOf } from '../src/lib/mockups';

describe('mockupOf', () => {
  it('names a proposal from its page, whatever slash the host writes', () => {
    expect(mockupOf('mockups/dashboard.html')).toBe('dashboard');
    expect(mockupOf('mockups\\onboarding.html')).toBe('onboarding');
  });

  it('is nothing for a page that is no proposal', () => {
    expect(mockupOf('src/app.ts')).toBeUndefined();
    expect(mockupOf('mockups/notes.txt')).toBeUndefined();
    expect(mockupOf('mockups/plans/a.html')).toBeUndefined();
    expect(mockupOf('mockups/.html')).toBeUndefined();
  });
});
