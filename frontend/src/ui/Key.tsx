import type { FC } from 'react';
import { Button, type ButtonProps, type ButtonVariant } from './Button';

/** Semantic key roles for the calculator keypad. */
export type KeyKind = 'digit' | 'operator' | 'equals' | 'clear';

const KIND_VARIANT_MAP: Record<KeyKind, ButtonVariant> = {
  digit: 'neutral',
  operator: 'ghost',
  equals: 'primary',
  clear: 'danger',
};

/** Props for a keypad `Key` button. */
export interface KeyProps extends Omit<ButtonProps, 'variant'> {
  kind: KeyKind;
  spanCol?: boolean;
  spanRow?: boolean;
}

/**
 * Keypad button wrapping `Button` with semantic kind mapping and grid span support.
 */
export const Key: FC<KeyProps> = ({
  kind,
  spanCol = false,
  spanRow = false,
  active = false,
  className,
  children,
  ...rest
}) => {
  const classes = [
    'ui-key',
    spanCol ? 'ui-key--span-col' : '',
    spanRow ? 'ui-key--span-row' : '',
    className ?? '',
  ]
    .filter(Boolean)
    .join(' ');

  return (
    <Button
      variant={KIND_VARIANT_MAP[kind]}
      active={active}
      aria-pressed={active ? true : undefined}
      className={classes}
      {...rest}
    >
      {children}
    </Button>
  );
};
