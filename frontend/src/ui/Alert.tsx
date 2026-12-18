import type { FC, ReactNode } from 'react';

/** Props for the `Alert` error banner. */
export interface AlertProps {
  children: ReactNode;
  className?: string;
}

/**
 * Accessible alert banner (`role="alert"`) using tinted danger background and danger text.
 */
export const Alert: FC<AlertProps> = ({ children, className }) => {
  const classes = ['ui-alert', className ?? ''].filter(Boolean).join(' ');
  return (
    <div className={classes} role="alert">
      {children}
    </div>
  );
};
