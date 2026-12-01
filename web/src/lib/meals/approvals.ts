import { formatDay } from '#lib/booking/dates.ts';
import { session } from '#lib/session.svelte.ts';
import { clockTime } from '#lib/today/roles.ts';

/** "Dec 1, 07:10" in hotel time. */
export const when = (iso: string) =>
	`${formatDay(new Date(iso).toLocaleDateString('en-CA', { timeZone: session.timeZone || undefined }))}, ${clockTime(iso, session.timeZone)}`;
