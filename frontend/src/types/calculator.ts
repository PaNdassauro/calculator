/** Supported binary arithmetic operations. */
export type BinaryOperation = 'add' | 'subtract' | 'multiply' | 'divide' | 'exponent';

/** Supported unary arithmetic operations. */
export type UnaryOperation = 'sqrt' | 'percent';

/** All supported calculator operations. */
export type Operation = BinaryOperation | UnaryOperation;

/** Request payload sent to POST /api/calculate. */
export interface CalculateRequest {
  operation: Operation;
  a: number;
  b?: number;
}

/** Success response returned by POST /api/calculate. */
export interface CalculateResponse {
  operation?: Operation;
  a?: number;
  b?: number;
  result: number;
}

/** Error response returned by the calculator API on 4xx/5xx responses. */
export interface ApiErrorResponse {
  code?: string;
  error: string;
}

/** Single completed calculation step stored in calculator history. */
export interface HistoryEntry {
  id: string;
  expression: string;
  result: string;
  numericResult: number;
}
