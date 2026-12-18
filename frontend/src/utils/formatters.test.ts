import { describe, expect, it } from 'vitest';
import {
  appendDigit,
  deleteLastChar,
  formatNumber,
  formatOperatorSymbol,
  toggleSign,
} from './formatters';

describe('formatNumber', () => {
  it('formats normal integers and decimals cleanly', () => {
    expect(formatNumber(42)).toBe('42');
    expect(formatNumber(-3.5)).toBe('-3.5');
    expect(formatNumber(0.1 + 0.2)).toBe('0.3');
  });

  it('normalizes zero and negative zero to "0"', () => {
    expect(formatNumber(0)).toBe('0');
    expect(formatNumber(-0)).toBe('0');
  });

  it('formats very large, very small, and non-finite numbers cleanly', () => {
    expect(formatNumber(1e25)).toBe('1e+25');
    expect(formatNumber(1e-10)).toBe('1e-10');
    expect(formatNumber(Infinity)).toBe('Infinity');
    expect(formatNumber(NaN)).toBe('NaN');
  });
});

describe('formatOperatorSymbol', () => {
  it('maps each binary operation to its display symbol', () => {
    expect(formatOperatorSymbol('add')).toBe('+');
    expect(formatOperatorSymbol('subtract')).toBe('−');
    expect(formatOperatorSymbol('multiply')).toBe('×');
    expect(formatOperatorSymbol('divide')).toBe('÷');
    expect(formatOperatorSymbol('exponent')).toBe('^');
  });
});

describe('appendDigit', () => {
  it('replaces initial "0" and handles "-0"', () => {
    expect(appendDigit('0', '5', false)).toBe('5');
    expect(appendDigit('-0', '5', false)).toBe('-5');
    expect(appendDigit('12', '3', false)).toBe('123');
  });

  it('handles replace mode for digits and decimal point', () => {
    expect(appendDigit('99', '4', true)).toBe('4');
    expect(appendDigit('99', '.', true)).toBe('0.');
  });

  it('prevents duplicate decimal points', () => {
    expect(appendDigit('0', '.', false)).toBe('0.');
    expect(appendDigit('12.3', '.', false)).toBe('12.3');
  });
});

describe('deleteLastChar', () => {
  it('removes the last character and reverts single digits to "0"', () => {
    expect(deleteLastChar('123')).toBe('12');
    expect(deleteLastChar('-12')).toBe('-1');
    expect(deleteLastChar('5')).toBe('0');
    expect(deleteLastChar('-5')).toBe('0');
    expect(deleteLastChar('0')).toBe('0');
  });
});

describe('toggleSign', () => {
  it('toggles leading minus sign and leaves "0" and "-0" unchanged', () => {
    expect(toggleSign('0')).toBe('0');
    expect(toggleSign('-0')).toBe('-0');
    expect(toggleSign('42')).toBe('-42');
    expect(toggleSign('-42')).toBe('42');
  });
});
