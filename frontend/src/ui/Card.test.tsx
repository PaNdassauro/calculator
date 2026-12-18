import { render, screen } from '@testing-library/react';
import { describe, expect, it } from 'vitest';
import { Card } from './Card';

describe('Card', () => {
  it('renders with default xl radius and supports 2xl section rendering', () => {
    const { rerender } = render(<Card data-testid="card">Body</Card>);
    const card = screen.getByTestId('card');
    expect(card.tagName).toBe('DIV');
    expect(card).toHaveClass('ui-card');
    expect(card).not.toHaveClass('ui-card--2xl');

    rerender(
      <Card as="section" radius="2xl" aria-label="Calculator">
        Calc
      </Card>
    );
    const section = screen.getByRole('region', { name: 'Calculator' });
    expect(section.tagName).toBe('SECTION');
    expect(section).toHaveClass('ui-card', 'ui-card--2xl');
  });
});
