import { describe, expect, it } from 'vitest';
import type { HistoryEntry } from '../types/calculator';
import { appendHistoryEntry, MAX_HISTORY_ENTRIES } from './history';

function makeEntry(n: number): HistoryEntry {
  return {
    id: `hist-${n}`,
    expression: `${n} + 1 =`,
    result: String(n + 1),
    numericResult: n + 1,
  };
}

describe('appendHistoryEntry', () => {
  it('prepends newest entry first without mutating the original array', () => {
    const first = makeEntry(1);
    const second = makeEntry(2);
    const original = [first];

    const updated = appendHistoryEntry(original, second);

    expect(updated).toEqual([second, first]);
    expect(original).toEqual([first]);
  });

  it('caps history at MAX_HISTORY_ENTRIES (20) by dropping the oldest entry', () => {
    let entries: HistoryEntry[] = [];
    for (let i = 1; i <= MAX_HISTORY_ENTRIES + 1; i += 1) {
      entries = appendHistoryEntry(entries, makeEntry(i));
    }

    expect(entries).toHaveLength(20);
    expect(entries[0].id).toBe('hist-21');
    expect(entries[19].id).toBe('hist-2');
    expect(entries.find((e) => e.id === 'hist-1')).toBeUndefined();
  });
});
