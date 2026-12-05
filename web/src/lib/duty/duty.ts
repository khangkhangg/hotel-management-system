import vi from '../../../messages/duty.vi.json';
import { t } from '../i18n.ts';

export type Shift = {
	id: string;
	startedAt: string;
	plannedEnd: string;
	onBreak: boolean;
	breakSeconds: number;
	canUndo: boolean;
};
export type Me = {
	timeZone: string;
	today: string;
	shift: Shift | null;
	autoClosed: { endedAt: string; plannedEnd: string } | null;
};
export type Staff = { phone: string; languages: string[]; skills: string[] };
export type KioskPerson = {
	userId: string;
	name: string;
	role: string;
	clocked: boolean;
	shiftId: string | null;
	since: string | null;
	plannedEnd: string | null;
	overdue: boolean;
	onBreak: boolean;
	hasPin: boolean;
};
export type Leave = {
	id: string;
	day: string;
	halfDay: boolean;
	reason: string;
	state: string;
	declineReason?: string;
};

/** A time of day in the hotel's time zone, on 24 hours. */
export const clockTime = (iso: string, timeZone: string) =>
	new Intl.DateTimeFormat('en-GB', {
		hour: '2-digit',
		minute: '2-digit',
		hourCycle: 'h23',
		timeZone
	}).format(new Date(iso));

/** "38 min", "4 h", "1 h 35 min". */
export function hoursText(minutes: number): string {
	const h = Math.floor(minutes / 60);
	const m = minutes % 60;
	if (h === 0) return `${m} min`;
	return m === 0 ? `${h} h` : `${h} h ${m} min`;
}

/** Minutes left before the planned end. Under 15 minutes is not leaving early. */
export function earlyMinutes(now: Date, plannedEnd: string): number {
	const m = Math.round((Date.parse(plannedEnd) - now.getTime()) / 60000);
	return m >= 15 ? m : 0;
}

/** The phone speaks Vietnamese when that is the first language on the staff record. */
export const isVietnamese = (languages: string[]) => languages[0] === 'vi';

/** The text of the phone screens in a language. A key without a translation shows in English. */
export function textFor(lang: 'en' | 'vi') {
	const words: Record<string, string> = vi;
	return (key: string, params: Record<string, string | number> = {}): string => {
		const text = lang === 'vi' ? words[key] : undefined;
		if (text === undefined) return t(key, params);
		return text.replace(/\{(\w+)\}/g, (whole, name) => (name in params ? String(params[name]) : whole));
	};
}

/** Someone still clocked in after the planned end of their shift. */
export const kioskStale = (p: { clocked: boolean; overdue: boolean }) => p.clocked && p.overdue;

/** The two letters on a name tile. */
export const initials = (name: string) =>
	name
		.split(/\s+/)
		.filter(Boolean)
		.map((w) => w[0])
		.slice(0, 2)
		.join('')
		.toUpperCase();

/** Tells the header chip to read the shift again. */
export const dutyChanged = () => window.dispatchEvent(new Event('duty:changed'));
