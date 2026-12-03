/** The first-run wizard: one screen per step, in this order. The server stores the same names. */
export const stepIds = ['basics', 'rooms', 'prices', 'payments', 'contact', 'content', 'preview', 'golive'] as const;
export type StepId = (typeof stepIds)[number];

export type Progress = { started: boolean; step: StepId; skipped: StepId[]; done: boolean };

/** A new hotel that has not finished the wizard sends its owner there on arrival; older hotels never started it. */
export const opensWizard = (p: Progress): boolean => p.started && !p.done;

const known = (id: string | null | undefined): id is StepId => stepIds.includes(id as StepId);

/** The step to show: the one asked for in the address, else where the owner stopped. */
export const startAt = (asked: string | null, saved: StepId): StepId => (known(asked) ? asked : saved);

export const nextStep = (id: StepId): StepId => stepIds[Math.min(stepIds.indexOf(id) + 1, stepIds.length - 1)];
export const prevStep = (id: StepId): StepId => stepIds[Math.max(stepIds.indexOf(id) - 1, 0)];
export const stepNumber = (id: StepId): number => stepIds.indexOf(id) + 1;

/** The room names a number range gives: count rooms from the first number. */
export const roomNumbers = (first: number, count: number): string[] => Array.from({ length: count }, (_, i) => String(first + i));
