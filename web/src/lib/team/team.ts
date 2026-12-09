import { has, t, locale } from '#lib/i18n.ts';
import { alertText } from '#lib/alerts/alertText.ts';
import type { Alert } from '#lib/booking/types.ts';

export type Person = { id: string; name: string };
export type Suggestion = { id: string; name: string; reasons: string[] };
export type Item = {
	kind: string;
	id: string;
	subject: string;
	text?: string;
	checkKind?: string;
	facts?: Record<string, unknown>;
	role: string;
	waitingMinutes: number;
	pastTarget: boolean;
	money: number | null;
	owner: Person | null;
	suggested: Suggestion | null;
};
export type Group = { role: string; items: Item[]; nobodyOnDuty: boolean };
export type Room = { roomId: string; number: string; type: string; arrival: string; readyBy: string | null; lateMinutes: number; cleaner: string; first: boolean };
export type Member = { id: string; name: string; role: string; status: string; at?: string };
export type Now = {
	asOf: string;
	waiting: number;
	pastTarget: number;
	onShift: number;
	scheduled: number;
	groups: Group[];
	rooms: Room[];
	housekeepers: string[];
	today: Member[];
	off: string[];
	office: string[];
	roles: Record<string, number>;
};

/** The reason codes of a suggestion as one line: "On desk, speaks English, lightest load". */
export function reasonLine(reasons: string[]): string {
	return reasons
		.map((code) => {
			if (code.startsWith('speaks:')) {
				const tag = code.slice(7);
				let language = tag;
				try {
					language = new Intl.DisplayNames([locale], { type: 'language' }).of(tag) ?? tag;
				} catch {
					// a tag the browser rejects stays as written
				}
				return t('team.reason.speaks', { language });
			}
			return has(`team.reason.${code}`) ? t(`team.reason.${code}`) : '';
		})
		.filter(Boolean)
		.join(', ');
}

/** How long something waited: "9 min", "2 h 15 min". */
export function waitText(minutes: number): string {
	if (minutes < 60) return t('team.minutes', { n: minutes });
	const h = Math.floor(minutes / 60);
	const m = minutes % 60;
	return m ? t('team.hoursMinutes', { h, m }) : t('team.hours', { h });
}

/** Three or more cleaning tasks that differ only by room become the first one, carrying all of them in `same`. */
export function collapseTasks(all: Item[]): (Item & { same?: Item[] })[] {
	const items = all.filter((i, n) => all.findIndex((o) => o.kind === i.kind && o.id === i.id) === n); // the same item never shows twice
	// housekeeping tasks that differ only by room, and alerts with the same words, become one row
	const key = (i: Item) => (i.kind === 'housekeeping_task' ? `${i.owner?.id}|${i.suggested?.id}|${i.pastTarget}` : i.text ? `${i.kind}|${i.text}|${i.owner?.id}` : '');
	const alike = Map.groupBy(items, key);
	return items.flatMap((i) => {
		const same = alike.get(key(i))!;
		if (!key(i) || same.length < 3) return [i];
		return same[0] === i ? [{ ...i, same }] : [];
	});
}

export const groupKey = (role: string) => `team.group.${role}`;

/** An alert row's sentence, written in the staff language when its facts allow. */
export const sentence = (i: Item): string => alertText({ checkKind: i.checkKind ?? '', reason: { text: i.text ?? '', facts: i.facts } } as Alert);
