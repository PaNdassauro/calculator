import { render, screen } from '@testing-library/react';
import { describe, expect, it } from 'vitest';
import { Display } from './Display';

describe('Display', () => {
  it('renders display value and expression with consistent size for short and long numbers', () => {
    const { rerender } = render(
      <Display
        display="42"
        expression="40 + 2 ="
        error={null}
        isLoading={false}
      />
    );

    const shortValueEl = screen.getByTestId('calculator-display');
    expect(shortValueEl).toHaveTextContent('42');
    expect(shortValueEl).toHaveAttribute('aria-live', 'polite');
    expect(shortValueEl.className).toBe('ui-display__value');
    expect(screen.getByTestId('calculator-expression')).toHaveTextContent(
      '40 + 2 ='
    );
    expect(screen.queryByRole('alert')).not.toBeInTheDocument();
    expect(screen.queryByText(/calculating/i)).not.toBeInTheDocument();

    rerender(
      <Display
        display="1234567890123456"
        expression=""
        error={null}
        isLoading={false}
      />
    );
    const longValueEl = screen.getByTestId('calculator-display');
    expect(longValueEl).toHaveTextContent('1234567890123456');
    expect(longValueEl.className).toBe('ui-display__value');
  });

  it('shows loading indicator and Alert error when provided', () => {
    render(
      <Display
        display="0"
        expression="5 ÷"
        error="Division by zero"
        isLoading={true}
      />
    );

    expect(screen.getByText(/calculating/i)).toBeInTheDocument();
    expect(screen.getByRole('alert')).toHaveTextContent('Division by zero');
  });
});
