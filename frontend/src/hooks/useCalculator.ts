import { useCallback, useEffect, useRef, useState } from 'react';
import { calculate } from '../api/calculatorApi';
import type {
  BinaryOperation,
  HistoryEntry,
  UnaryOperation,
} from '../types/calculator';
import {
  appendDigit,
  deleteLastChar,
  formatNumber,
  formatOperatorSymbol,
  toggleSign,
} from '../utils/formatters';
import { appendHistoryEntry } from '../utils/history';

/** Delay before showing the loading indicator for slow backend calculations. */
export const LOADING_INDICATOR_DELAY_MS = 150;

/** Public state and action handlers returned by `useCalculator`. */
export interface UseCalculatorResult {
  display: string;
  expression: string;
  storedValue: number | null;
  pendingOp: BinaryOperation | null;
  waitingForNextOperand: boolean;
  error: string | null;
  isLoading: boolean;
  history: HistoryEntry[];
  inputDigit: (digit: string) => void;
  inputDecimal: () => void;
  clear: () => void;
  backspace: () => void;
  handleToggleSign: () => void;
  chooseBinaryOperation: (op: BinaryOperation) => Promise<void>;
  applyUnaryOperation: (op: UnaryOperation) => Promise<void>;
  evaluate: () => Promise<void>;
  selectHistoryEntry: (entry: HistoryEntry) => void;
  clearHistory: () => void;
}

/**
 * Manages calculator state, expression formatting, and backend API evaluation.
 */
export function useCalculator(): UseCalculatorResult {
  const [display, setDisplay] = useState<string>('0');
  const [expression, setExpression] = useState<string>('');
  const [storedValue, setStoredValue] = useState<number | null>(null);
  const [pendingOp, setPendingOp] = useState<BinaryOperation | null>(null);
  const [waitingForNextOperand, setWaitingForNextOperand] = useState<boolean>(false);
  const [error, setError] = useState<string | null>(null);
  const [isLoading, setIsLoading] = useState<boolean>(false);
  const [history, setHistory] = useState<HistoryEntry[]>([]);

  const isLoadingRef = useRef<boolean>(false);
  const requestIdRef = useRef<number>(0);
  const historyIdRef = useRef<number>(0);
  const loadingTimerRef = useRef<ReturnType<typeof setTimeout> | null>(null);
  const waitingForNextOperandRef = useRef<boolean>(false);
  const errorRef = useRef<string | null>(null);

  const clearLoadingTimer = useCallback(() => {
    if (loadingTimerRef.current !== null) {
      clearTimeout(loadingTimerRef.current);
      loadingTimerRef.current = null;
    }
  }, []);

  useEffect(() => () => clearLoadingTimer(), [clearLoadingTimer]);

  const beginRequest = useCallback((): number => {
    const requestId = ++requestIdRef.current;
    isLoadingRef.current = true;
    clearLoadingTimer();
    loadingTimerRef.current = setTimeout(() => {
      loadingTimerRef.current = null;
      if (requestIdRef.current === requestId && isLoadingRef.current) {
        setIsLoading(true);
      }
    }, LOADING_INDICATOR_DELAY_MS);
    return requestId;
  }, [clearLoadingTimer]);

  const endRequest = useCallback(
    (requestId: number) => {
      if (requestId === requestIdRef.current) {
        clearLoadingTimer();
        isLoadingRef.current = false;
        setIsLoading(false);
      }
    },
    [clearLoadingTimer]
  );

  const updateWaiting = useCallback((next: boolean) => {
    waitingForNextOperandRef.current = next;
    setWaitingForNextOperand(next);
  }, []);

  const updateError = useCallback((next: string | null) => {
    errorRef.current = next;
    setError(next);
  }, []);

  const recordHistory = useCallback(
    (expressionText: string, numericResult: number, formattedResult: string) => {
      const id = `hist-${++historyIdRef.current}`;
      setHistory((prev) =>
        appendHistoryEntry(prev, {
          id,
          expression: expressionText,
          result: formattedResult,
          numericResult,
        })
      );
    },
    []
  );

  const inputDigit = useCallback(
    (digit: string) => {
      if (isLoadingRef.current) {
        return;
      }
      const shouldReplace =
        waitingForNextOperandRef.current || errorRef.current !== null;
      waitingForNextOperandRef.current = false;
      errorRef.current = null;
      setDisplay((prev) => appendDigit(prev, digit, shouldReplace));
      setWaitingForNextOperand(false);
      setError(null);
      if (pendingOp === null && shouldReplace) {
        setExpression('');
      }
    },
    [pendingOp]
  );

  const inputDecimal = useCallback(() => {
    if (isLoadingRef.current) {
      return;
    }
    const shouldReplace =
      waitingForNextOperandRef.current || errorRef.current !== null;
    waitingForNextOperandRef.current = false;
    errorRef.current = null;
    setDisplay((prev) => appendDigit(prev, '.', shouldReplace));
    setWaitingForNextOperand(false);
    setError(null);
    if (pendingOp === null && shouldReplace) {
      setExpression('');
    }
  }, [pendingOp]);

  const clear = useCallback(() => {
    requestIdRef.current += 1;
    clearLoadingTimer();
    isLoadingRef.current = false;
    setDisplay('0');
    setExpression('');
    setStoredValue(null);
    setPendingOp(null);
    updateWaiting(false);
    updateError(null);
    setIsLoading(false);
  }, [clearLoadingTimer, updateError, updateWaiting]);

  const backspace = useCallback(() => {
    if (isLoadingRef.current) {
      return;
    }
    if (errorRef.current !== null) {
      updateError(null);
    }
    if (waitingForNextOperandRef.current) {
      return;
    }
    setDisplay((prev) => deleteLastChar(prev));
  }, [updateError]);

  const handleToggleSign = useCallback(() => {
    if (isLoadingRef.current) {
      return;
    }
    if (errorRef.current !== null) {
      updateError(null);
    }
    setDisplay((prev) => toggleSign(prev));
  }, [updateError]);

  const chooseBinaryOperation = useCallback(
    async (op: BinaryOperation) => {
      if (isLoadingRef.current) {
        return;
      }
      updateError(null);

      if (pendingOp !== null && storedValue !== null && !waitingForNextOperandRef.current) {
        const operandBText = display;
        const requestId = beginRequest();

        try {
          const result = await calculate({
            operation: pendingOp,
            a: storedValue,
            b: Number(operandBText),
          });
          if (requestId !== requestIdRef.current) {
            return;
          }
          const formatted = formatNumber(result);
          recordHistory(
            `${formatNumber(storedValue)} ${formatOperatorSymbol(pendingOp)} ${operandBText} =`,
            result,
            formatted
          );
          setDisplay(formatted);
          setStoredValue(result);
          setPendingOp(op);
          updateWaiting(true);
          setExpression(`${formatted} ${formatOperatorSymbol(op)}`);
        } catch (err) {
          if (requestId !== requestIdRef.current) {
            return;
          }
          updateError(
          err instanceof Error
            ? err.message
            : 'ERROR: The calculation could not be completed. Please try again.'
        );
        } finally {
          endRequest(requestId);
        }
        return;
      }

      const nextStored =
        pendingOp !== null && storedValue !== null ? storedValue : Number(display);
      setStoredValue(nextStored);
      setPendingOp(op);
      updateWaiting(true);
      setExpression(`${formatNumber(nextStored)} ${formatOperatorSymbol(op)}`);
    },
    [
      pendingOp,
      storedValue,
      display,
      beginRequest,
      endRequest,
      recordHistory,
      updateError,
      updateWaiting,
    ]
  );

  const applyUnaryOperation = useCallback(
    async (op: UnaryOperation) => {
      if (isLoadingRef.current) {
        return;
      }
      updateError(null);

      const currentValue = Number(display);
      const isRelativePercent =
        op === 'percent' &&
        storedValue !== null &&
        (pendingOp === 'add' || pendingOp === 'subtract');
      const requestId = beginRequest();

      try {
        const result = await calculate(
          isRelativePercent
            ? { operation: 'percent', a: storedValue, b: currentValue }
            : { operation: op, a: currentValue }
        );
        if (requestId !== requestIdRef.current) {
          return;
        }
        const formattedResult = formatNumber(result);
        const formattedInput = formatNumber(currentValue);
        const unaryExpression = isRelativePercent
          ? `${formattedInput}% of ${formatNumber(storedValue)}`
          : op === 'sqrt'
            ? `√(${formattedInput})`
            : `${formattedInput}%`;
        recordHistory(`${unaryExpression} =`, result, formattedResult);
        setDisplay(formattedResult);
        updateWaiting(pendingOp === null);
        if (pendingOp === null) {
          setExpression(unaryExpression);
        }
      } catch (err) {
        if (requestId !== requestIdRef.current) {
          return;
        }
        updateError(
          err instanceof Error
            ? err.message
            : 'ERROR: The calculation could not be completed. Please try again.'
        );
      } finally {
        endRequest(requestId);
      }
    },
    [
      display,
      pendingOp,
      storedValue,
      beginRequest,
      endRequest,
      recordHistory,
      updateError,
      updateWaiting,
    ]
  );

  const evaluate = useCallback(async () => {
    if (isLoadingRef.current) {
      return;
    }
    if (pendingOp === null || storedValue === null) {
      return;
    }

    updateError(null);
    const operandA = storedValue;
    const operandBText = display;
    const operandB = Number(operandBText);
    const activeOp = pendingOp;

    const requestId = beginRequest();

    try {
      const result = await calculate({
        operation: activeOp,
        a: operandA,
        b: operandB,
      });
      if (requestId !== requestIdRef.current) {
        return;
      }
      const formattedResult = formatNumber(result);
      const evalExpression = `${formatNumber(operandA)} ${formatOperatorSymbol(activeOp)} ${operandBText} =`;
      recordHistory(evalExpression, result, formattedResult);
      setDisplay(formattedResult);
      setExpression(evalExpression);
      setStoredValue(null);
      setPendingOp(null);
      updateWaiting(true);
    } catch (err) {
      if (requestId !== requestIdRef.current) {
        return;
      }
      updateError(
        err instanceof Error
          ? err.message
          : 'ERROR: The calculation could not be completed. Please try again.'
      );
    } finally {
      endRequest(requestId);
    }
  }, [
    pendingOp,
    storedValue,
    display,
    beginRequest,
    endRequest,
    recordHistory,
    updateError,
    updateWaiting,
  ]);

  const selectHistoryEntry = useCallback(
    (entry: HistoryEntry) => {
      if (isLoadingRef.current) {
        return;
      }
      updateError(null);
      setDisplay(entry.result);
      if (pendingOp === null) {
        setExpression('');
        updateWaiting(true);
      } else {
        updateWaiting(false);
      }
    },
    [pendingOp, updateError, updateWaiting]
  );

  const clearHistory = useCallback(() => {
    setHistory([]);
  }, []);

  return {
    display,
    expression,
    storedValue,
    pendingOp,
    waitingForNextOperand,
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
  };
}
