import type { FC, HTMLAttributes } from 'react';

/** Props for the surface `Card` container. */
export interface CardProps extends HTMLAttributes<HTMLElement> {
  as?: 'div' | 'section' | 'article' | 'aside';
  radius?: 'xl' | '2xl';
}

/**
 * Surface container using `--surface`, `--shadow-line`, and zero borders.
 */
export const Card: FC<CardProps> = ({
  as: Component = 'div',
  radius = 'xl',
  className,
  children,
  ...rest
}) => {
  const classes = [
    'ui-card',
    radius === '2xl' ? 'ui-card--2xl' : '',
    className ?? '',
  ]
    .filter(Boolean)
    .join(' ');

  return (
    <Component className={classes} {...rest}>
      {children}
    </Component>
  );
};
