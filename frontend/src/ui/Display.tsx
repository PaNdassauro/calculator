import type { FC } from 'react';
import { Alert } from './Alert';

/** Props for the base `Display` component. */
export interface DisplayProps {
  display: string;
  expression: string;
  error: string | null;
  isLoading: boolean;
}

/**
 * Right-aligned, tabular-numeral calculator readout with fixed display sizing,
 * expression history, subtle loading indicator, and `Alert` error surface.
 */
export const Display: FC<DisplayProps> = ({
  display,
  expression,
  error,
  isLoading,
}) => {
  const rootClasses = ['ui-display', isLoading ? 'ui-display--loading' : '']
    .filter(Boolean)
    .join(' ');

  return (
    <div className={rootClasses}>
      <div className="ui-display__meta">
        {isLoading && (
          <span className="ui-display__loading" aria-live="polite">
            Calculating…
          </span>
        )}
        <span
          className="ui-display__expression"
          data-testid="calculator-expression"
        >
          {expression || '\u00A0'}
        </span>
      </div>
      <div
        className="ui-display__value"
        data-testid="calculator-display"
        aria-live="polite"
      >
        {display}
      </div>
      {error && <Alert>{error}</Alert>}
    </div>
  );
};
