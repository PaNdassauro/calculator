import type { FC } from 'react';
import type { BinaryOperation, UnaryOperation } from '../types/calculator';
import { Key } from '../ui';

/** Props for the calculator keypad component. */
export interface KeypadProps {
  onDigit: (digit: string) => void;
  onDecimal: () => void;
  onClear: () => void;
  onBackspace: () => void;
  onToggleSign: () => void;
  onBinaryOp: (op: BinaryOperation) => void;
  onUnaryOp: (op: UnaryOperation) => void;
  onEvaluate: () => void;
  pendingOp?: BinaryOperation | null;
  isLoading?: boolean;
}

/**
 * Renders the 4-column calculator button grid composed of design-system `Key` components.
 */
export const Keypad: FC<KeypadProps> = ({
  onDigit,
  onDecimal,
  onClear,
  onBackspace,
  onToggleSign,
  onBinaryOp,
  onUnaryOp,
  onEvaluate,
  pendingOp = null,
  isLoading = false,
}) => {
  return (
    <div className="calculator-keypad" role="group" aria-label="Calculator keypad">
      <Key kind="clear" aria-label="Clear" onClick={onClear}>
        C
      </Key>
      <Key
        kind="operator"
        aria-label="Backspace"
        onClick={onBackspace}
        disabled={isLoading}
      >
        ⌫
      </Key>
      <Key
        kind="operator"
        aria-label="Toggle sign"
        onClick={onToggleSign}
        disabled={isLoading}
      >
        ±
      </Key>
      <Key
        kind="operator"
        aria-label="Divide"
        active={pendingOp === 'divide'}
        onClick={() => onBinaryOp('divide')}
        disabled={isLoading}
      >
        ÷
      </Key>

      <Key
        kind="operator"
        aria-label="Square root"
        onClick={() => onUnaryOp('sqrt')}
        disabled={isLoading}
      >
        √
      </Key>
      <Key
        kind="operator"
        aria-label="Exponent"
        active={pendingOp === 'exponent'}
        onClick={() => onBinaryOp('exponent')}
        disabled={isLoading}
      >
        xʸ
      </Key>
      <Key
        kind="operator"
        aria-label="Percentage"
        onClick={() => onUnaryOp('percent')}
        disabled={isLoading}
      >
        %
      </Key>
      <Key
        kind="operator"
        aria-label="Multiply"
        active={pendingOp === 'multiply'}
        onClick={() => onBinaryOp('multiply')}
        disabled={isLoading}
      >
        ×
      </Key>

      <Key
        kind="digit"
        aria-label="7"
        onClick={() => onDigit('7')}
        disabled={isLoading}
      >
        7
      </Key>
      <Key
        kind="digit"
        aria-label="8"
        onClick={() => onDigit('8')}
        disabled={isLoading}
      >
        8
      </Key>
      <Key
        kind="digit"
        aria-label="9"
        onClick={() => onDigit('9')}
        disabled={isLoading}
      >
        9
      </Key>
      <Key
        kind="operator"
        aria-label="Subtract"
        active={pendingOp === 'subtract'}
        onClick={() => onBinaryOp('subtract')}
        disabled={isLoading}
      >
        −
      </Key>

      <Key
        kind="digit"
        aria-label="4"
        onClick={() => onDigit('4')}
        disabled={isLoading}
      >
        4
      </Key>
      <Key
        kind="digit"
        aria-label="5"
        onClick={() => onDigit('5')}
        disabled={isLoading}
      >
        5
      </Key>
      <Key
        kind="digit"
        aria-label="6"
        onClick={() => onDigit('6')}
        disabled={isLoading}
      >
        6
      </Key>
      <Key
        kind="operator"
        aria-label="Add"
        active={pendingOp === 'add'}
        onClick={() => onBinaryOp('add')}
        disabled={isLoading}
      >
        +
      </Key>

      <Key
        kind="digit"
        aria-label="1"
        onClick={() => onDigit('1')}
        disabled={isLoading}
      >
        1
      </Key>
      <Key
        kind="digit"
        aria-label="2"
        onClick={() => onDigit('2')}
        disabled={isLoading}
      >
        2
      </Key>
      <Key
        kind="digit"
        aria-label="3"
        onClick={() => onDigit('3')}
        disabled={isLoading}
      >
        3
      </Key>
      <Key
        kind="equals"
        spanRow
        aria-label="Equals"
        onClick={onEvaluate}
        disabled={isLoading}
      >
        =
      </Key>

      <Key
        kind="digit"
        spanCol
        aria-label="0"
        onClick={() => onDigit('0')}
        disabled={isLoading}
      >
        0
      </Key>
      <Key
        kind="digit"
        aria-label="Decimal"
        onClick={onDecimal}
        disabled={isLoading}
      >
        .
      </Key>
    </div>
  );
};
