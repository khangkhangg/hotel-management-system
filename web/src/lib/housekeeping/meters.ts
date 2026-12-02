import { numberFormat } from '#lib/format.ts';
export type Meter = { id: string; kind: string; unit: string; value: string; readOn: string; today: boolean };

/** A meter figure as people read it: "1042.00" is 1,042. */
export const amount = (value: string | number) => numberFormat({ maximumFractionDigits: 2 }).format(Number(value));
