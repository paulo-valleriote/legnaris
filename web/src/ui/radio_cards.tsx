import { useId, type ReactNode } from 'react';

export interface RadioCardOption<T extends string> {
  readonly value: T;
  readonly title: string;
  readonly description: string;
  readonly badge?: ReactNode;
  readonly disabled?: boolean;
}

export interface RadioCardsProps<T extends string> {
  readonly label: string;
  readonly value: T;
  readonly options: readonly RadioCardOption<T>[];
  readonly onChange: (value: T) => void;
}

export function RadioCards<T extends string>({
  label,
  value,
  options,
  onChange,
}: RadioCardsProps<T>) {
  const labelId = useId();
  const groupName = useId();

  return (
    <div className="lg-form-field lg-radio-cards" role="radiogroup" aria-labelledby={labelId}>
      <span className="lg-form-field__label" id={labelId}>
        {label}
      </span>
      <div className="lg-radio-cards__grid">
        {options.map((option) => {
          const checked = option.value === value;
          const classes = [
            'lg-radio-card',
            checked ? 'lg-radio-card--checked' : undefined,
            option.disabled === true ? 'lg-radio-card--disabled' : undefined,
          ]
            .filter((entry): entry is string => entry !== undefined)
            .join(' ');
          return (
            <label key={option.value} className={classes}>
              <input
                className="lg-radio-card__input"
                type="radio"
                name={groupName}
                value={option.value}
                checked={checked}
                disabled={option.disabled}
                onChange={() => onChange(option.value)}
              />
              <span className="lg-radio-card__head">
                <span className="lg-radio-card__title">{option.title}</span>
                {option.badge === undefined ? null : (
                  <span className="lg-radio-card__badge">{option.badge}</span>
                )}
              </span>
              <span className="lg-radio-card__body">{option.description}</span>
            </label>
          );
        })}
      </div>
    </div>
  );
}
