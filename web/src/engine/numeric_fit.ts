const STEPPER_COUNT = 3;

function lengthPx(raw: string): number {
  const value = raw.trim();
  if (value.endsWith('rem')) {
    const root = parseFloat(getComputedStyle(document.documentElement).fontSize) || 16;
    return parseFloat(value) * root;
  }
  return parseFloat(value) || 0;
}

export function stepperChromeWidth(wrapper: HTMLElement): number {
  const style = getComputedStyle(wrapper);
  const target = lengthPx(style.getPropertyValue('--lg-size-control'));
  const gap = parseFloat(style.columnGap) || 0;
  const padding = (parseFloat(style.paddingLeft) || 0) + (parseFloat(style.paddingRight) || 0);
  const border =
    (parseFloat(style.borderLeftWidth) || 0) + (parseFloat(style.borderRightWidth) || 0);
  return STEPPER_COUNT * target + STEPPER_COUNT * gap + padding + border;
}

export function valueOverflowsControl(input: {
  readonly valueWidth: number;
  readonly paddingWidth: number;
  readonly chromeWidth: number;
  readonly controlWidth: number;
}): boolean {
  return input.valueWidth + input.paddingWidth + input.chromeWidth > input.controlWidth;
}

export function unstackedControlWidth(
  row: HTMLElement,
  control: HTMLElement,
  label: HTMLElement,
): number {
  const rowStyle = getComputedStyle(row);
  const inner =
    row.clientWidth -
    parseFloat(rowStyle.paddingLeft) -
    parseFloat(rowStyle.paddingRight) -
    parseFloat(rowStyle.columnGap || '0');
  const grow = parseFloat(getComputedStyle(control).flexGrow) || 0;
  const labelGrow = parseFloat(getComputedStyle(label).flexGrow) || 0;
  if (grow + labelGrow === 0) {
    return 0;
  }
  return (inner * grow) / (grow + labelGrow);
}

export function measureTextWidth(text: string, font: string): number {
  const probe = document.createElement('span');
  probe.style.position = 'absolute';
  probe.style.visibility = 'hidden';
  probe.style.whiteSpace = 'pre';
  probe.style.font = font;
  probe.textContent = text;
  document.body.appendChild(probe);
  const width = probe.getBoundingClientRect().width;
  probe.remove();
  return width;
}

export function numericValueOverflows(
  wrapper: HTMLElement,
  input: HTMLInputElement,
  text: string,
): boolean {
  const row = wrapper.closest<HTMLElement>('.lg-compose-fields__row');
  const control = wrapper.closest<HTMLElement>('.lg-compose-fields__control');
  const label = row?.querySelector<HTMLElement>('.lg-compose-fields__label') ?? null;
  if (row === null || control === null || label === null) {
    return false;
  }
  const style = getComputedStyle(input);
  const font = `${style.fontStyle} ${style.fontWeight} ${style.fontSize} ${style.fontFamily}`;
  return valueOverflowsControl({
    valueWidth: measureTextWidth(text, font),
    paddingWidth:
      parseFloat(style.paddingLeft) +
      parseFloat(style.paddingRight) +
      parseFloat(style.borderLeftWidth) +
      parseFloat(style.borderRightWidth),
    chromeWidth: stepperChromeWidth(wrapper),
    controlWidth: unstackedControlWidth(row, control, label),
  });
}
