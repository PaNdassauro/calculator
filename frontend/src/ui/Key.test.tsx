import { render, screen } from '@testing-library/react';
import { describe, expect, it } from 'vitest';
import { Key } from './Key';

describe('Key', () => {
  it('maps each semantic kind to the corresponding Button variant', () => {
    const { rerender } = render(<Key kind="digit">7</Key>);
    expect(screen.getByRole('button', { name: '7' })).toHaveClass(
      'ui-button--neutral',
      'ui-key'
    );

    rerender(<Key kind="operator">+</Key>);
    expect(screen.getByRole('button', { name: '+' })).toHaveClass(
      'ui-button--ghost',
      'ui-key'
    );

    rerender(<Key kind="equals">=</Key>);
    expect(screen.getByRole('button', { name: '=' })).toHaveClass(
      'ui-button--primary',
      'ui-key'
    );

    rerender(<Key kind="clear">C</Key>);
    expect(screen.getByRole('button', { name: 'C' })).toHaveClass(
      'ui-button--danger',
      'ui-key'
    );
  });

  it('applies grid span classes and aria-pressed when active', () => {
    render(
      <Key kind="operator" active spanCol spanRow>
        +
      </Key>
    );
    const btn = screen.getByRole('button', { name: '+' });
    expect(btn).toHaveClass('ui-key--span-col', 'ui-key--span-row', 'ui-button--active');
    expect(btn).toHaveAttribute('aria-pressed', 'true');
  });
});
