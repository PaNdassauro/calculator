import { act, renderHook } from '@testing-library/react';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import * as calculatorApi from '../api/calculatorApi';
import { useCalculator } from './useCalculator';

describe('useCalculator', () => {
  const calculateSpy = vi.spyOn(calculatorApi, 'calculate');

  beforeEach(() => {
    calculateSpy.mockReset();
  });

  afterEach(() => {
    calculateSpy.mockReset();
  });

  it('initializes with default state', () => {
    const { result } = renderHook(() => useCalculator());

    expect(result.current.display).toBe('0');
    expect(result.current.expression).toBe('');
    expect(result.current.storedValue).toBeNull();
    expect(result.current.pendingOp).toBeNull();
    expect(result.current.waitingForNextOperand).toBe(false);
    expect(result.current.error).toBeNull();
    expect(result.current.isLoading).toBe(false);
  });

  it('handles digit input, decimals, backspace, sign toggle, and clear', () => {
    const { result } = renderHook(() => useCalculator());

    act(() => {
      result.current.inputDigit('4');
      result.current.inputDigit('2');
      result.current.inputDecimal();
      result.current.inputDigit('5');
    });
    expect(result.current.display).toBe('42.5');

    act(() => {
      result.current.handleToggleSign();
    });
    expect(result.current.display).toBe('-42.5');

    act(() => {
      result.current.backspace();
    });
    expect(result.current.display).toBe('-42.');

    act(() => {
      result.current.clear();
    });
    expect(result.current.display).toBe('0');
    expect(result.current.expression).toBe('');
  });

  it('evaluates a binary operation with backend API', async () => {
    calculateSpy.mockResolvedValueOnce(15);
    const { result } = renderHook(() => useCalculator());

    act(() => {
      result.current.inputDigit('1');
      result.current.inputDigit('0');
    });
    await act(async () => {
      await result.current.chooseBinaryOperation('add');
    });
    expect(result.current.storedValue).toBe(10);
    expect(result.current.pendingOp).toBe('add');
    expect(result.current.expression).toBe('10 +');
    expect(result.current.waitingForNextOperand).toBe(true);

    act(() => {
      result.current.inputDigit('5');
    });
    await act(async () => {
      await result.current.evaluate();
    });

    expect(calculateSpy).toHaveBeenCalledWith({
      operation: 'add',
      a: 10,
      b: 5,
    });
    expect(result.current.display).toBe('15');
    expect(result.current.expression).toBe('10 + 5 =');
    expect(result.current.storedValue).toBeNull();
    expect(result.current.pendingOp).toBeNull();
    expect(result.current.waitingForNextOperand).toBe(true);
  });

  it('chains binary operations and switches pending operator without backend call', async () => {
    calculateSpy.mockResolvedValueOnce(5);
    const { result } = renderHook(() => useCalculator());

    act(() => {
      result.current.inputDigit('2');
    });
    await act(async () => {
      await result.current.chooseBinaryOperation('add');
    });
    // Switch operator before entering next operand -> no backend call
    await act(async () => {
      await result.current.chooseBinaryOperation('subtract');
    });
    expect(calculateSpy).not.toHaveBeenCalled();
    expect(result.current.pendingOp).toBe('subtract');
    expect(result.current.expression).toBe('2 −');

    // Switch back to add, enter 3, then chain multiply
    await act(async () => {
      await result.current.chooseBinaryOperation('add');
    });
    act(() => {
      result.current.inputDigit('3');
    });
    await act(async () => {
      await result.current.chooseBinaryOperation('multiply');
    });

    expect(calculateSpy).toHaveBeenCalledWith({
      operation: 'add',
      a: 2,
      b: 3,
    });
    expect(result.current.display).toBe('5');
    expect(result.current.storedValue).toBe(5);
    expect(result.current.pendingOp).toBe('multiply');
    expect(result.current.waitingForNextOperand).toBe(true);
    expect(result.current.expression).toBe('5 ×');
  });

  it('applies standalone unary operation and resets for fresh input', async () => {
    calculateSpy.mockResolvedValueOnce(3);
    const { result } = renderHook(() => useCalculator());

    act(() => {
      result.current.inputDigit('9');
    });
    await act(async () => {
      await result.current.applyUnaryOperation('sqrt');
    });

    expect(calculateSpy).toHaveBeenCalledWith({ operation: 'sqrt', a: 9 });
    expect(result.current.display).toBe('3');
    expect(result.current.expression).toBe('√(9)');
    expect(result.current.waitingForNextOperand).toBe(true);

    act(() => {
      result.current.inputDigit('7');
    });
    expect(result.current.display).toBe('7');
    expect(result.current.expression).toBe('');
  });

  it('applies unary operation during pending binary op while keeping storedValue and pendingOp intact', async () => {
    calculateSpy
      .mockResolvedValueOnce(0.5)
      .mockResolvedValueOnce(100);

    const { result } = renderHook(() => useCalculator());

    act(() => {
      result.current.inputDigit('2');
      result.current.inputDigit('0');
      result.current.inputDigit('0');
    });
    await act(async () => {
      await result.current.chooseBinaryOperation('multiply');
    });
    act(() => {
      result.current.inputDigit('5');
      result.current.inputDigit('0');
    });
    await act(async () => {
      await result.current.applyUnaryOperation('percent');
    });

    expect(result.current.display).toBe('0.5');
    expect(result.current.storedValue).toBe(200);
    expect(result.current.pendingOp).toBe('multiply');

    await act(async () => {
      await result.current.evaluate();
    });

    expect(calculateSpy).toHaveBeenNthCalledWith(1, {
      operation: 'percent',
      a: 50,
    });
    expect(calculateSpy).toHaveBeenNthCalledWith(2, {
      operation: 'multiply',
      a: 200,
      b: 0.5,
    });
    expect(result.current.display).toBe('100');
  });

  it('computes percentage relative to storedValue for addition and subtraction via backend', async () => {
    calculateSpy
      .mockResolvedValueOnce(20)
      .mockResolvedValueOnce(220)
      .mockResolvedValueOnce(20)
      .mockResolvedValueOnce(180);

    const { result } = renderHook(() => useCalculator());

    // 200 + 10% = 220
    act(() => {
      result.current.inputDigit('2');
      result.current.inputDigit('0');
      result.current.inputDigit('0');
    });
    await act(async () => {
      await result.current.chooseBinaryOperation('add');
    });
    act(() => {
      result.current.inputDigit('1');
      result.current.inputDigit('0');
    });
    await act(async () => {
      await result.current.applyUnaryOperation('percent');
    });
    expect(result.current.display).toBe('20');
    await act(async () => {
      await result.current.evaluate();
    });
    expect(result.current.display).toBe('220');

    // 200 - 10% = 180
    act(() => {
      result.current.clear();
      result.current.inputDigit('2');
      result.current.inputDigit('0');
      result.current.inputDigit('0');
    });
    await act(async () => {
      await result.current.chooseBinaryOperation('subtract');
    });
    act(() => {
      result.current.inputDigit('1');
      result.current.inputDigit('0');
    });
    await act(async () => {
      await result.current.applyUnaryOperation('percent');
    });
    await act(async () => {
      await result.current.evaluate();
    });
    expect(result.current.display).toBe('180');

    expect(calculateSpy).toHaveBeenNthCalledWith(1, {
      operation: 'percent',
      a: 200,
      b: 10,
    });
    expect(calculateSpy).toHaveBeenNthCalledWith(2, {
      operation: 'add',
      a: 200,
      b: 20,
    });
    expect(calculateSpy).toHaveBeenNthCalledWith(3, {
      operation: 'percent',
      a: 200,
      b: 10,
    });
    expect(calculateSpy).toHaveBeenNthCalledWith(4, {
      operation: 'subtract',
      a: 200,
      b: 20,
    });
  });

  it('sets error on API failure and recovers on next digit or clear', async () => {
    calculateSpy.mockRejectedValueOnce(new Error('Cannot divide by zero'));
    const { result } = renderHook(() => useCalculator());

    act(() => {
      result.current.inputDigit('8');
    });
    await act(async () => {
      await result.current.chooseBinaryOperation('divide');
    });
    act(() => {
      result.current.inputDigit('0');
    });
    await act(async () => {
      await result.current.evaluate();
    });

    expect(result.current.error).toBe('Cannot divide by zero');
    expect(result.current.isLoading).toBe(false);

    act(() => {
      result.current.inputDigit('4');
    });
    expect(result.current.error).toBeNull();
    expect(result.current.display).toBe('4');
  });

  it('guards against concurrent requests while loading and lets clear reset cleanly', async () => {
    vi.useFakeTimers();
    try {
      let resolvePending: (val: number) => void = () => {};
      calculateSpy.mockImplementationOnce(
        () =>
          new Promise<number>((resolve) => {
            resolvePending = resolve;
          })
      );

      const { result } = renderHook(() => useCalculator());

      act(() => {
        result.current.inputDigit('9');
      });

      let firstPromise: Promise<void> | undefined;
      act(() => {
        firstPromise = result.current.applyUnaryOperation('sqrt');
      });

      // Loading UI stays hidden before 150ms
      expect(result.current.isLoading).toBe(false);
      act(() => {
        vi.advanceTimersByTime(149);
      });
      expect(result.current.isLoading).toBe(false);

      // Concurrent evaluation while in-flight is still ignored
      await act(async () => {
        await result.current.applyUnaryOperation('percent');
      });
      expect(calculateSpy).toHaveBeenCalledTimes(1);

      // Loading indicator appears once request exceeds 150ms
      act(() => {
        vi.advanceTimersByTime(1);
      });
      expect(result.current.isLoading).toBe(true);

      // Clear resets immediately and ignores stale resolution
      act(() => {
        result.current.clear();
      });
      expect(result.current.isLoading).toBe(false);
      expect(result.current.display).toBe('0');

      await act(async () => {
        resolvePending(3);
        await firstPromise;
      });
      expect(result.current.display).toBe('0');
    } finally {
      vi.useRealTimers();
    }
  });

  it('does not show loading state when calculation resolves within 150ms', async () => {
    vi.useFakeTimers();
    try {
      let resolvePending: (val: number) => void = () => {};
      calculateSpy.mockImplementationOnce(
        () =>
          new Promise<number>((resolve) => {
            resolvePending = resolve;
          })
      );

      const { result } = renderHook(() => useCalculator());

      act(() => {
        result.current.inputDigit('9');
      });

      let promise: Promise<void> | undefined;
      act(() => {
        promise = result.current.applyUnaryOperation('sqrt');
      });

      act(() => {
        vi.advanceTimersByTime(100);
      });
      expect(result.current.isLoading).toBe(false);

      await act(async () => {
        resolvePending(3);
        await promise;
      });

      act(() => {
        vi.advanceTimersByTime(200);
      });
      expect(result.current.isLoading).toBe(false);
      expect(result.current.display).toBe('3');
    } finally {
      vi.useRealTimers();
    }
  });

  it('records up to 20 history steps across operations, supports selection, and clears history', async () => {
    calculateSpy.mockImplementation(async ({ operation, a, b = 0 }) => {
      switch (operation) {
        case 'add':
          return a + b;
        case 'multiply':
          return a * b;
        case 'sqrt':
          return Math.sqrt(a);
        default:
          return 0;
      }
    });

    const { result } = renderHook(() => useCalculator());

    // Record 21 calculations to verify 20-step cap
    for (let i = 1; i <= 21; i += 1) {
      act(() => {
        result.current.clear();
        result.current.inputDigit(String(i));
      });
      await act(async () => {
        await result.current.chooseBinaryOperation('add');
      });
      act(() => {
        result.current.inputDigit('1');
      });
      await act(async () => {
        await result.current.evaluate();
      });
    }

    expect(result.current.history).toHaveLength(20);
    expect(result.current.history[0].expression).toBe('21 + 1 =');
    expect(result.current.history[0].result).toBe('22');
    expect(result.current.history[19].expression).toBe('2 + 1 =');

    // Unary & chained operations also record steps
    act(() => {
      result.current.clear();
      result.current.inputDigit('9');
    });
    await act(async () => {
      await result.current.applyUnaryOperation('sqrt');
    });
    expect(result.current.history[0].expression).toBe('√(9) =');
    expect(result.current.history[0].result).toBe('3');

    // Selecting a history entry standalone sets display and waits for next operand
    const oldEntry = result.current.history[1]; // '21 + 1 =' -> '22'
    act(() => {
      result.current.selectHistoryEntry(oldEntry);
    });
    expect(result.current.display).toBe('22');
    expect(result.current.expression).toBe('');

    // Selecting a history entry during a pending binary op supplies operand b
    await act(async () => {
      await result.current.chooseBinaryOperation('multiply');
    });
    act(() => {
      result.current.selectHistoryEntry(result.current.history[0]); // '3'
    });
    await act(async () => {
      await result.current.evaluate();
    });
    expect(result.current.display).toBe('66');

    // Clear history empties history list without clearing display
    act(() => {
      result.current.clearHistory();
    });
    expect(result.current.history).toEqual([]);
    expect(result.current.display).toBe('66');
  });
});
