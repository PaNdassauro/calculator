import { act, fireEvent, render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import type { CalculateRequest } from '../types/calculator';
import { Calculator } from './Calculator';

function createLocalCalculateFetch() {
  return vi.fn(async (_input: RequestInfo | URL, init?: RequestInit) => {
    const body = JSON.parse(String(init?.body)) as CalculateRequest;
    const { operation, a, b = 0 } = body;

    switch (operation) {
      case 'add':
        return new Response(JSON.stringify({ result: a + b }), { status: 200 });
      case 'subtract':
        return new Response(JSON.stringify({ result: a - b }), { status: 200 });
      case 'multiply':
        return new Response(JSON.stringify({ result: a * b }), { status: 200 });
      case 'divide':
        if (b === 0) {
          return new Response(
            JSON.stringify({ error: 'Division by zero is not allowed' }),
            { status: 400 }
          );
        }
        return new Response(JSON.stringify({ result: a / b }), { status: 200 });
      case 'exponent':
        return new Response(JSON.stringify({ result: a ** b }), { status: 200 });
      case 'sqrt':
        if (a < 0) {
          return new Response(
            JSON.stringify({
              error: 'Cannot compute square root of a negative number',
            }),
            { status: 400 }
          );
        }
        return new Response(JSON.stringify({ result: Math.sqrt(a) }), {
          status: 200,
        });
      case 'percent':
        return new Response(
          JSON.stringify({
            result: body.b !== undefined ? a * (body.b / 100) : a / 100,
          }),
          { status: 200 }
        );
    }
  });
}

describe('Calculator integration', () => {
  let fetchMock: ReturnType<typeof createLocalCalculateFetch>;

  beforeEach(() => {
    fetchMock = createLocalCalculateFetch();
    vi.stubGlobal('fetch', fetchMock);
  });

  afterEach(() => {
    vi.unstubAllGlobals();
  });

  it('performs all 7 operations via button clicks', async () => {
    const user = userEvent.setup();
    render(<Calculator />);

    // Add: 12 + 8 = 20
    await user.click(screen.getByRole('button', { name: '1' }));
    await user.click(screen.getByRole('button', { name: '2' }));
    await user.click(screen.getByRole('button', { name: 'Add' }));
    await user.click(screen.getByRole('button', { name: '8' }));
    await user.click(screen.getByRole('button', { name: 'Equals' }));
    expect(screen.getByTestId('calculator-display')).toHaveTextContent('20');

    // Subtract: 20 - 5 = 15
    await user.click(screen.getByRole('button', { name: 'Subtract' }));
    await user.click(screen.getByRole('button', { name: '5' }));
    await user.click(screen.getByRole('button', { name: 'Equals' }));
    expect(screen.getByTestId('calculator-display')).toHaveTextContent('15');

    // Multiply: 15 * 2 = 30
    await user.click(screen.getByRole('button', { name: 'Multiply' }));
    await user.click(screen.getByRole('button', { name: '2' }));
    await user.click(screen.getByRole('button', { name: 'Equals' }));
    expect(screen.getByTestId('calculator-display')).toHaveTextContent('30');

    // Divide: 30 / 6 = 5
    await user.click(screen.getByRole('button', { name: 'Divide' }));
    await user.click(screen.getByRole('button', { name: '6' }));
    await user.click(screen.getByRole('button', { name: 'Equals' }));
    expect(screen.getByTestId('calculator-display')).toHaveTextContent('5');

    // Exponent: 5 ^ 2 = 25
    await user.click(screen.getByRole('button', { name: 'Exponent' }));
    await user.click(screen.getByRole('button', { name: '2' }));
    await user.click(screen.getByRole('button', { name: 'Equals' }));
    expect(screen.getByTestId('calculator-display')).toHaveTextContent('25');

    // Sqrt: √25 = 5
    await user.click(screen.getByRole('button', { name: 'Square root' }));
    expect(screen.getByTestId('calculator-display')).toHaveTextContent('5');

    // Percent: 200 * 50% = 100
    await user.click(screen.getByRole('button', { name: 'Clear' }));
    await user.click(screen.getByRole('button', { name: '2' }));
    await user.click(screen.getByRole('button', { name: '0' }));
    await user.click(screen.getByRole('button', { name: '0' }));
    await user.click(screen.getByRole('button', { name: 'Multiply' }));
    await user.click(screen.getByRole('button', { name: '5' }));
    await user.click(screen.getByRole('button', { name: '0' }));
    await user.click(screen.getByRole('button', { name: 'Percentage' }));
    expect(screen.getByTestId('calculator-display')).toHaveTextContent('0.5');
    await user.click(screen.getByRole('button', { name: 'Equals' }));
    expect(screen.getByTestId('calculator-display')).toHaveTextContent('100');

    // Percent with addition: 200 + 10% = 220
    await user.click(screen.getByRole('button', { name: 'Clear' }));
    await user.click(screen.getByRole('button', { name: '2' }));
    await user.click(screen.getByRole('button', { name: '0' }));
    await user.click(screen.getByRole('button', { name: '0' }));
    await user.click(screen.getByRole('button', { name: 'Add' }));
    await user.click(screen.getByRole('button', { name: '1' }));
    await user.click(screen.getByRole('button', { name: '0' }));
    await user.click(screen.getByRole('button', { name: 'Percentage' }));
    expect(screen.getByTestId('calculator-display')).toHaveTextContent('20');
    await user.click(screen.getByRole('button', { name: 'Equals' }));
    expect(screen.getByTestId('calculator-display')).toHaveTextContent('220');

    // Percent with subtraction: 200 - 10% = 180
    await user.click(screen.getByRole('button', { name: 'Clear' }));
    await user.click(screen.getByRole('button', { name: '2' }));
    await user.click(screen.getByRole('button', { name: '0' }));
    await user.click(screen.getByRole('button', { name: '0' }));
    await user.click(screen.getByRole('button', { name: 'Subtract' }));
    await user.click(screen.getByRole('button', { name: '1' }));
    await user.click(screen.getByRole('button', { name: '0' }));
    await user.click(screen.getByRole('button', { name: 'Percentage' }));
    await user.click(screen.getByRole('button', { name: 'Equals' }));
    expect(screen.getByTestId('calculator-display')).toHaveTextContent('180');
  });

  it('supports chained operations, decimals, backspace, and toggle sign', async () => {
    const user = userEvent.setup();
    render(<Calculator />);

    await user.click(screen.getByRole('button', { name: '1' }));
    await user.click(screen.getByRole('button', { name: 'Decimal' }));
    await user.click(screen.getByRole('button', { name: '5' }));
    await user.click(screen.getByRole('button', { name: '9' }));
    await user.click(screen.getByRole('button', { name: 'Backspace' }));
    expect(screen.getByTestId('calculator-display')).toHaveTextContent('1.5');

    await user.click(screen.getByRole('button', { name: 'Toggle sign' }));
    expect(screen.getByTestId('calculator-display')).toHaveTextContent('-1.5');

    await user.click(screen.getByRole('button', { name: 'Add' }));
    await user.click(screen.getByRole('button', { name: '3' }));
    await user.click(screen.getByRole('button', { name: 'Multiply' }));
    expect(screen.getByTestId('calculator-display')).toHaveTextContent('1.5');

    await user.click(screen.getByRole('button', { name: '4' }));
    await user.click(screen.getByRole('button', { name: 'Equals' }));
    expect(screen.getByTestId('calculator-display')).toHaveTextContent('6');
  });

  it('supports keyboard input and ignores modifier combinations', async () => {
    const user = userEvent.setup();
    render(<Calculator />);

    await user.keyboard('2^3{Enter}');
    expect(screen.getByTestId('calculator-display')).toHaveTextContent('8');

    // Ctrl+5 should be ignored
    await user.keyboard('{Control>}5{/Control}');
    expect(screen.getByTestId('calculator-display')).toHaveTextContent('8');

    await user.keyboard('{Escape}');
    expect(screen.getByTestId('calculator-display')).toHaveTextContent('0');

    await user.keyboard('95{Backspace}+4.5=');
    expect(screen.getByTestId('calculator-display')).toHaveTextContent('13.5');

    await user.keyboard('50%');
    expect(screen.getByTestId('calculator-display')).toHaveTextContent('0.5');

    await user.keyboard('{Escape}200+10%{Enter}');
    expect(screen.getByTestId('calculator-display')).toHaveTextContent('220');
  });

  it('displays API errors and recovers cleanly on next input or clear', async () => {
    const user = userEvent.setup();
    render(<Calculator />);

    await user.click(screen.getByRole('button', { name: '9' }));
    await user.click(screen.getByRole('button', { name: 'Divide' }));
    await user.click(screen.getByRole('button', { name: '0' }));
    await user.click(screen.getByRole('button', { name: 'Equals' }));

    expect(screen.getByRole('alert')).toHaveTextContent(
      'Division by zero is not allowed'
    );

    // Recover by entering valid divisor
    await user.click(screen.getByRole('button', { name: '3' }));
    expect(screen.queryByRole('alert')).not.toBeInTheDocument();
    await user.click(screen.getByRole('button', { name: 'Equals' }));
    expect(screen.getByTestId('calculator-display')).toHaveTextContent('3');

    // Negative square root error cleared by Clear
    await user.click(screen.getByRole('button', { name: 'Toggle sign' }));
    await user.click(screen.getByRole('button', { name: 'Square root' }));
    expect(screen.getByRole('alert')).toHaveTextContent(
      'Cannot compute square root of a negative number'
    );
    await user.click(screen.getByRole('button', { name: 'Clear' }));
    expect(screen.queryByRole('alert')).not.toBeInTheDocument();
    expect(screen.getByTestId('calculator-display')).toHaveTextContent('0');
  });

  it('shows Calculating… only when a response takes longer than 150ms', async () => {
    vi.useFakeTimers();
    try {
      let resolveFetch: (response: Response) => void = () => {};
      fetchMock.mockImplementationOnce(
        () =>
          new Promise<Response>((resolve) => {
            resolveFetch = resolve;
          })
      );

      render(<Calculator />);

      fireEvent.click(screen.getByRole('button', { name: '9' }));
      fireEvent.click(screen.getByRole('button', { name: 'Square root' }));

      expect(screen.queryByText(/calculating/i)).not.toBeInTheDocument();

      act(() => {
        vi.advanceTimersByTime(149);
      });
      expect(screen.queryByText(/calculating/i)).not.toBeInTheDocument();

      act(() => {
        vi.advanceTimersByTime(1);
      });
      expect(screen.getByText(/calculating/i)).toBeInTheDocument();

      await act(async () => {
        resolveFetch(new Response(JSON.stringify({ result: 3 }), { status: 200 }));
        await Promise.resolve();
      });

      expect(screen.queryByText(/calculating/i)).not.toBeInTheDocument();
      expect(screen.getByTestId('calculator-display')).toHaveTextContent('3');
    } finally {
      vi.useRealTimers();
    }
  });

  it('toggles collapsible history panel, records steps, reuses a past result, and clears history', async () => {
    const user = userEvent.setup();
    render(<Calculator />);

    const toggle = screen.getByRole('button', { name: 'Toggle history' });
    expect(toggle).toHaveAttribute('aria-expanded', 'false');
    expect(
      screen.queryByRole('complementary', { name: 'Calculation history' })
    ).not.toBeInTheDocument();

    // Perform two calculations: 4 + 6 = 10, then √(100) = 10
    await user.click(screen.getByRole('button', { name: '4' }));
    await user.click(screen.getByRole('button', { name: 'Add' }));
    await user.click(screen.getByRole('button', { name: '6' }));
    await user.click(screen.getByRole('button', { name: 'Equals' }));

    await user.click(screen.getByRole('button', { name: 'Clear' }));
    await user.click(screen.getByRole('button', { name: '8' }));
    await user.click(screen.getByRole('button', { name: '1' }));
    await user.click(screen.getByRole('button', { name: 'Square root' }));
    expect(screen.getByTestId('calculator-display')).toHaveTextContent('9');

    // Open history panel on the right
    await user.click(toggle);
    expect(toggle).toHaveAttribute('aria-expanded', 'true');
    const historyPanel = screen.getByRole('complementary', {
      name: 'Calculation history',
    });
    expect(historyPanel).toBeInTheDocument();
    expect(screen.getByText('2/20')).toBeInTheDocument();
    expect(screen.getByText('√(81) =')).toBeInTheDocument();
    expect(screen.getByText('4 + 6 =')).toBeInTheDocument();

    // Reuse '4 + 6 = 10' in a new calculation: 10 + 5 = 15
    await user.click(screen.getByRole('button', { name: /4 \+ 6 =/i }));
    expect(screen.getByTestId('calculator-display')).toHaveTextContent('10');
    await user.click(screen.getByRole('button', { name: 'Add' }));
    await user.click(screen.getByRole('button', { name: '5' }));
    await user.click(screen.getByRole('button', { name: 'Equals' }));
    expect(screen.getByTestId('calculator-display')).toHaveTextContent('15');
    expect(screen.getByText('3/20')).toBeInTheDocument();

    // Clear history without resetting display, then collapse panel
    await user.click(screen.getByRole('button', { name: 'Clear history' }));
    expect(screen.getByText('No calculations yet')).toBeInTheDocument();
    expect(screen.getByTestId('calculator-display')).toHaveTextContent('15');

    await user.click(toggle);
    expect(toggle).toHaveAttribute('aria-expanded', 'false');
    expect(
      screen.queryByRole('complementary', { name: 'Calculation history' })
    ).not.toBeInTheDocument();
  });

  it('shows friendly ERROR message instead of raw Failed to fetch when network fails', async () => {
    const user = userEvent.setup();
    fetchMock.mockRejectedValueOnce(new TypeError('Failed to fetch'));

    render(<Calculator />);

    await user.click(screen.getByRole('button', { name: '9' }));
    await user.click(screen.getByRole('button', { name: 'Square root' }));

    const alert = screen.getByRole('alert');
    expect(alert).toHaveTextContent(
      'ERROR: Unable to reach the calculator server. Please make sure the backend is running and try again.'
    );
    expect(alert).not.toHaveTextContent(/Failed to fetch/i);

    await user.click(screen.getByRole('button', { name: 'Clear' }));
    expect(screen.queryByRole('alert')).not.toBeInTheDocument();
  });
});
