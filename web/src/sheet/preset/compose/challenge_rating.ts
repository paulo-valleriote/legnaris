const FRACTIONS: ReadonlyArray<readonly [number, string]> = [
  [0.125, '1/8'],
  [0.25, '1/4'],
  [0.5, '1/2'],
];

export function challengeRatingText(value: number): string {
  const fraction = FRACTIONS.find(([amount]) => amount === value);
  return fraction === undefined ? String(value) : fraction[1];
}
