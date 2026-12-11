import { describe, expect, it } from 'vitest';

import { formatDate } from './format';

describe('formatDate', () => {
  it('formats an ISO date', () => {
    expect(formatDate('2026-01-02T03:04:05Z')).toContain('2026');
  });

  it('returns an empty string for a missing value', () => {
    expect(formatDate(undefined)).toBe('');
  });
});
