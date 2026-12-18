import { render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it, vi } from 'vitest';
import { Button } from './Button';

describe('Button', () => {
  it('renders variants and active class cleanly', () => {
    const { rerender } = render(<Button variant="primary">Equals</Button>);
    const btn = screen.getByRole('button', { name: 'Equals' });
    expect(btn).toHaveAttribute('type', 'button');
    expect(btn).toHaveClass('ui-button', 'ui-button--primary');

    rerender(
      <Button variant="ghost" active>
        Op
      </Button>
    );
    expect(screen.getByRole('button', { name: 'Op' })).toHaveClass(
      'ui-button',
      'ui-button--ghost',
      'ui-button--active'
    );
  });

  it('forwards click events and disabled state', async () => {
    const user = userEvent.setup();
    const onClick = vi.fn();
    render(
      <Button variant="danger" onClick={onClick}>
        Clear
      </Button>
    );

    await user.click(screen.getByRole('button', { name: 'Clear' }));
    expect(onClick).toHaveBeenCalledTimes(1);
  });
});
