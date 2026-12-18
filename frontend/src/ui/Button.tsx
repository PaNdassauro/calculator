import type { ButtonHTMLAttributes, FC } from 'react';

/** Visual variants defined by the design system for `Button`. */
export type ButtonVariant = 'primary' | 'neutral' | 'ghost' | 'danger';

/** Props for the base `Button` component. */
export interface ButtonProps extends ButtonHTMLAttributes<HTMLButtonElement> {
  variant?: ButtonVariant;
  active?: boolean;
}

/**
 * Base design-system button with token-driven variants, press motion, and focus halo.
 */
export const Button: FC<ButtonProps> = ({
  variant = 'neutral',
  active = false,
  className,
  type = 'button',
  children,
  ...rest
}) => {
  const classes = [
    'ui-button',
    `ui-button--${variant}`,
    active ? 'ui-button--active' : '',
    className ?? '',
  ]
    .filter(Boolean)
    .join(' ');

  return (
    <button type={type} className={classes} {...rest}>
      {children}
    </button>
  );
};
