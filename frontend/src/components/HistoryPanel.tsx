import type { FC } from 'react';
import type { HistoryEntry } from '../types/calculator';
import { Button, Card } from '../ui';
import { MAX_HISTORY_ENTRIES } from '../utils/history';

/** Props for the collapsible right-side `HistoryPanel`. */
export interface HistoryPanelProps {
  id: string;
  entries: HistoryEntry[];
  onSelect: (entry: HistoryEntry) => void;
  onClear: () => void;
  isLoading?: boolean;
}

/**
 * Displays up to 20 completed calculation steps and lets the user reuse a result.
 */
export const HistoryPanel: FC<HistoryPanelProps> = ({
  id,
  entries,
  onSelect,
  onClear,
  isLoading = false,
}) => {
  return (
    <Card
      as="aside"
      id={id}
      radius="2xl"
      className="history-panel"
      aria-label="Calculation history"
    >
      <div className="history-header">
        <div className="history-title-group">
          <h2 className="history-title">History</h2>
          <span className="history-count">
            {entries.length}/{MAX_HISTORY_ENTRIES}
          </span>
        </div>
        <Button
          variant="ghost"
          aria-label="Clear history"
          className="history-clear"
          onClick={onClear}
          disabled={entries.length === 0}
        >
          Clear
        </Button>
      </div>

      {entries.length === 0 ? (
        <p className="history-empty">No calculations yet</p>
      ) : (
        <ol className="history-list">
          {entries.map((entry) => (
            <li key={entry.id}>
              <button
                type="button"
                className="history-item"
                onClick={() => onSelect(entry)}
                disabled={isLoading}
              >
                <span className="history-item-expression">
                  {entry.expression}
                </span>
                <span className="history-item-result">{entry.result}</span>
              </button>
            </li>
          ))}
        </ol>
      )}
    </Card>
  );
};
