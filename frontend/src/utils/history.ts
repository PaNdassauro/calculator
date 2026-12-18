import type { HistoryEntry } from '../types/calculator';

/** Maximum number of calculation steps retained in history. */
export const MAX_HISTORY_ENTRIES = 20;

/**
 * Prepends a new calculation entry to history (newest first) and caps the list at `maxEntries`.
 */
export function appendHistoryEntry(
  entries: HistoryEntry[],
  entry: HistoryEntry,
  maxEntries: number = MAX_HISTORY_ENTRIES
): HistoryEntry[] {
  return [entry, ...entries].slice(0, maxEntries);
}
