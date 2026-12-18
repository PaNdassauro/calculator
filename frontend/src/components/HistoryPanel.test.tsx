import { render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it, vi } from 'vitest';
import type { HistoryEntry } from '../types/calculator';
import { HistoryPanel } from './HistoryPanel';

const SAMPLE_ENTRIES: HistoryEntry[] = [
  { id: 'hist-2', expression: '√(9) =', result: '3', numericResult: 3 },
  { id: 'hist-1', expression: '2 + 3 =', result: '5', numericResult: 5 },
];

describe('HistoryPanel', () => {
  it('renders empty state and disables Clear history when empty', () => {
    render(
      <HistoryPanel
        id="calculator-history"
        entries={[]}
        onSelect={vi.fn()}
        onClear={vi.fn()}
      />
    );

    expect(screen.getByText('No calculations yet')).toBeInTheDocument();
    expect(screen.getByText('0/20')).toBeInTheDocument();
    expect(screen.getByRole('button', { name: 'Clear history' })).toBeDisabled();
  });

  it('renders entries and calls onSelect and onClear', async () => {
    const user = userEvent.setup();
    const onSelect = vi.fn();
    const onClear = vi.fn();

    render(
      <HistoryPanel
        id="calculator-history"
        entries={SAMPLE_ENTRIES}
        onSelect={onSelect}
        onClear={onClear}
      />
    );

    expect(screen.getByText('2/20')).toBeInTheDocument();
    await user.click(screen.getByRole('button', { name: /2 \+ 3 =/i }));
    expect(onSelect).toHaveBeenCalledWith(SAMPLE_ENTRIES[1]);

    await user.click(screen.getByRole('button', { name: 'Clear history' }));
    expect(onClear).toHaveBeenCalledTimes(1);
  });
});
