import { render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it, vi } from 'vitest';
import { Keypad } from './Keypad';

function createHandlers() {
  return {
    onDigit: vi.fn(),
    onDecimal: vi.fn(),
    onClear: vi.fn(),
    onBackspace: vi.fn(),
    onToggleSign: vi.fn(),
    onBinaryOp: vi.fn(),
    onUnaryOp: vi.fn(),
    onEvaluate: vi.fn(),
  };
}

describe('Keypad', () => {
  it('renders all calculator buttons and calls appropriate handlers', async () => {
    const user = userEvent.setup();
    const handlers = createHandlers();
    render(<Keypad {...handlers} />);

    await user.click(screen.getByRole('button', { name: '7' }));
    expect(handlers.onDigit).toHaveBeenCalledWith('7');

    await user.click(screen.getByRole('button', { name: 'Decimal' }));
    expect(handlers.onDecimal).toHaveBeenCalledTimes(1);

    await user.click(screen.getByRole('button', { name: 'Clear' }));
    expect(handlers.onClear).toHaveBeenCalledTimes(1);

    await user.click(screen.getByRole('button', { name: 'Backspace' }));
    expect(handlers.onBackspace).toHaveBeenCalledTimes(1);

    await user.click(screen.getByRole('button', { name: 'Toggle sign' }));
    expect(handlers.onToggleSign).toHaveBeenCalledTimes(1);

    await user.click(screen.getByRole('button', { name: 'Add' }));
    await user.click(screen.getByRole('button', { name: 'Subtract' }));
    await user.click(screen.getByRole('button', { name: 'Multiply' }));
    await user.click(screen.getByRole('button', { name: 'Divide' }));
    await user.click(screen.getByRole('button', { name: 'Exponent' }));
    expect(handlers.onBinaryOp).toHaveBeenNthCalledWith(1, 'add');
    expect(handlers.onBinaryOp).toHaveBeenNthCalledWith(2, 'subtract');
    expect(handlers.onBinaryOp).toHaveBeenNthCalledWith(3, 'multiply');
    expect(handlers.onBinaryOp).toHaveBeenNthCalledWith(4, 'divide');
    expect(handlers.onBinaryOp).toHaveBeenNthCalledWith(5, 'exponent');

    await user.click(screen.getByRole('button', { name: 'Square root' }));
    await user.click(screen.getByRole('button', { name: 'Percentage' }));
    expect(handlers.onUnaryOp).toHaveBeenNthCalledWith(1, 'sqrt');
    expect(handlers.onUnaryOp).toHaveBeenNthCalledWith(2, 'percent');

    await user.click(screen.getByRole('button', { name: 'Equals' }));
    expect(handlers.onEvaluate).toHaveBeenCalledTimes(1);
  });

  it('disables calculation/input buttons while loading except Clear', () => {
    const handlers = createHandlers();
    render(<Keypad {...handlers} isLoading={true} />);

    expect(screen.getByRole('button', { name: 'Clear' })).toBeEnabled();
    expect(screen.getByRole('button', { name: 'Equals' })).toBeDisabled();
    expect(screen.getByRole('button', { name: '5' })).toBeDisabled();
    expect(screen.getByRole('button', { name: 'Add' })).toBeDisabled();
  });

  it('marks the active pending operator key as pressed', () => {
    const handlers = createHandlers();
    render(<Keypad {...handlers} pendingOp="multiply" />);

    expect(screen.getByRole('button', { name: 'Multiply' })).toHaveAttribute(
      'aria-pressed',
      'true'
    );
    expect(screen.getByRole('button', { name: 'Add' })).not.toHaveAttribute(
      'aria-pressed'
    );
  });
});
