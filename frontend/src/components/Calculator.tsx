import { useEffect, useState, type FC } from 'react';
import { useCalculator } from '../hooks/useCalculator';
import type { BinaryOperation } from '../types/calculator';
import { Button, Card, Display } from '../ui';
import { HistoryPanel } from './HistoryPanel';
import { Keypad } from './Keypad';

const KEY_BINARY_OP_MAP: Record<string, BinaryOperation> = {
  '+': 'add',
  '-': 'subtract',
  '*': 'multiply',
  '/': 'divide',
  '^': 'exponent',
};

/**
 * Top-level calculator component connecting state, display, keypad,
 * and keyboard shortcuts.
 */
export const Calculator: FC = () => {
  const [isHistoryOpen, setIsHistoryOpen] = useState<boolean>(false);

  const {
    display,
    expression,
    pendingOp,
    error,
    isLoading,
    history,
    inputDigit,
    inputDecimal,
    clear,
    backspace,
    handleToggleSign,
    chooseBinaryOperation,
    applyUnaryOperation,
    evaluate,
    selectHistoryEntry,
    clearHistory,
  } = useCalculator();

  useEffect(() => {
    const handleKeyDown = (event: KeyboardEvent) => {
      if (event.ctrlKey || event.metaKey || event.altKey) {
        return;
      }

      const { key } = event;

      if (/^[0-9]$/.test(key)) {
        event.preventDefault();
        inputDigit(key);
        return;
      }

      if (key === '.') {
        event.preventDefault();
        inputDecimal();
        return;
      }

      const binaryOp = KEY_BINARY_OP_MAP[key];
      if (binaryOp) {
        event.preventDefault();
        void chooseBinaryOperation(binaryOp);
        return;
      }

      if (key === '%') {
        event.preventDefault();
        void applyUnaryOperation('percent');
        return;
      }

      if (key === 'Enter' || key === '=') {
        event.preventDefault();
        void evaluate();
        return;
      }

      if (key === 'Backspace') {
        event.preventDefault();
        backspace();
        return;
      }

      if (key === 'Escape') {
        event.preventDefault();
        clear();
      }
    };

    window.addEventListener('keydown', handleKeyDown);
    return () => {
      window.removeEventListener('keydown', handleKeyDown);
    };
  }, [
    inputDigit,
    inputDecimal,
    chooseBinaryOperation,
    applyUnaryOperation,
    evaluate,
    backspace,
    clear,
  ]);

  return (
    <div className="calculator-workspace">
      <Card
        as="section"
        radius="2xl"
        className="calculator-body"
        aria-label="Calculator"
      >
        <div className="calculator-header">
          <h1 className="calculator-title">Calculator</h1>
          <Button
            variant="ghost"
            active={isHistoryOpen}
            aria-expanded={isHistoryOpen}
            aria-controls="calculator-history"
            aria-label="Toggle history"
            className="history-toggle"
            onClick={() => setIsHistoryOpen((open) => !open)}
          >
            <span>History</span>
            {history.length > 0 && (
              <span className="history-badge">{history.length}</span>
            )}
          </Button>
        </div>
        <Display
          display={display}
          expression={expression}
          error={error}
          isLoading={isLoading}
        />
        <Keypad
          onDigit={inputDigit}
          onDecimal={inputDecimal}
          onClear={clear}
          onBackspace={backspace}
          onToggleSign={handleToggleSign}
          onBinaryOp={chooseBinaryOperation}
          onUnaryOp={applyUnaryOperation}
          onEvaluate={evaluate}
          pendingOp={pendingOp}
          isLoading={isLoading}
        />
      </Card>

      {isHistoryOpen && (
        <HistoryPanel
          id="calculator-history"
          entries={history}
          onSelect={selectHistoryEntry}
          onClear={clearHistory}
          isLoading={isLoading}
        />
      )}
    </div>
  );
};
