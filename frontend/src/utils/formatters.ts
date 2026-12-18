import type { BinaryOperation } from '../types/calculator';

const OPERATOR_SYMBOLS: Record<BinaryOperation, string> = {
  add: '+',
  subtract: '−',
  multiply: '×',
  divide: '÷',
  exponent: '^',
};

/**
 * Formats a numeric calculation result for display, removing floating-point noise
 * and normalizing negative zero to `'0'`.
 */
export function formatNumber(value: number): string {
  if (Object.is(value, -0) || value === 0) {
    return '0';
  }
  if (!Number.isFinite(value)) {
    return value.toString();
  }
  return Number(value.toPrecision(12)).toString();
}

/**
 * Returns the human-readable symbol for a binary operation.
 */
export function formatOperatorSymbol(op: BinaryOperation): string {
  return OPERATOR_SYMBOLS[op];
}

/**
 * Appends a digit or decimal point to the current display string,
 * handling replacement mode, leading zero replacement, and decimal deduplication.
 */
export function appendDigit(current: string, digit: string, replace: boolean): string {
  if (digit === '.') {
    if (replace) {
      return '0.';
    }
    return current.includes('.') ? current : `${current}.`;
  }

  if (replace) {
    return digit;
  }
  if (current === '0') {
    return digit;
  }
  if (current === '-0') {
    return `-${digit}`;
  }
  return `${current}${digit}`;
}

/**
 * Removes the last character from the current display string,
 * reverting single digits (including negative single digits) to `'0'`.
 */
export function deleteLastChar(current: string): string {
  if (current.length <= 1 || (current.length === 2 && current.startsWith('-'))) {
    return '0';
  }
  return current.slice(0, -1);
}

/**
 * Toggles the leading minus sign on the current display string.
 * Leaves `'0'` and `'-0'` unchanged.
 */
export function toggleSign(current: string): string {
  if (current === '0' || current === '-0') {
    return current;
  }
  return current.startsWith('-') ? current.slice(1) : `-${current}`;
}
