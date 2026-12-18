import { render, screen } from '@testing-library/react';
import { describe, expect, it } from 'vitest';
import { Alert } from './Alert';

describe('Alert', () => {
  it('renders an accessible alert banner', () => {
    render(<Alert>Division by zero</Alert>);
    const alert = screen.getByRole('alert');
    expect(alert).toHaveClass('ui-alert');
    expect(alert).toHaveTextContent('Division by zero');
  });
});
