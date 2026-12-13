import en from '../../../messages/en.json' with { type: 'json' };
import { roomWord } from '../alerts/alertText.ts';
import { formatMoney, zeroDecimal } from '../booking/money.ts';
import { has, locale, status, t } from '../i18n.ts';
import { formatWait } from '../today/today.ts';

export type Note = { id: string; level: string; key: string; title: string; body: string; actionURL: string; count: number; openedAt: string | null; resolvedAt: string | null };
export type Row = Note & { ids: string[] };

// shortcut: the server stores English sentences, so they are matched back here; store a code and its values once these sentences change often.
const patterns = Object.entries(en as Record<string, string>)
	.filter(([key]) => key.startsWith('notify.say.') || key.startsWith('alerts.text.'))
	// Longer fixed wording first, so "{name}, room {room}" wins over "{name}".
	.sort(([, a], [, b]) => b.replace(/\{\w+\}/g, '').length - a.replace(/\{\w+\}/g, '').length)
	.map(([key, english]) => {
		const source = english.replace(/[.*+?^$()|[\]\\]/g, '\\$&').replace(/\{(\w+)\}/g, '(?<$1>.+?)');
		return { key, match: new RegExp(`^${source}$`) };
	});

// The server writes money in English ("₫400,000"), so it is written again the way the pages write it.
const signs: Record<string, string> = { $: 'USD', '€': 'EUR', '£': 'GBP', '¥': 'JPY', '₩': 'KRW', '₫': 'VND', 'A$': 'AUD', 'CA$': 'CAD' };
const amounts = /(-?)(CA\$|A\$|[$€£¥₩₫]|\b[A-Z]{3} )(\d{1,3}(?:,\d{3})*(?:\.\d{1,2})?)([KMB]\b)?/g;
const localAmounts = (text: string) =>
	text.replace(amounts, (_, sign: string, mark: string, digits: string, size = '') => {
		const code = signs[mark] ?? mark.trim();
		const value = Number(digits.replace(/,/g, '')) * ({ K: 1e3, M: 1e6, B: 1e9 }[size as 'K'] ?? 1);
		return formatMoney((sign ? -1 : 1) * Math.round(value * (zeroDecimal.has(code) ? 1 : 100)), code);
	});

function say(text: string): string {
	if (locale === 'en') return localAmounts(text);
	for (const { key, match } of patterns) {
		const found = match.exec(text);
		if (!found) continue;
		const values = { ...found.groups };
		if (values.roomStatus) values.roomStatus = roomWord(values.roomStatus);
		if (values.status) values.status = status(values.status).toLocaleLowerCase(locale);
		return localAmounts(t(key, values));
	}
	return localAmounts(text);
}

const waiting = (n: Note) => /^(?<subject>.+) has waited (?<minutes>\d+) minutes past the (?<target>\d+) minute target\./.exec(n.body)?.groups;
const kindOf = (n: Note) => (n.key.startsWith('workitem:') && has(`team.kind.${n.key.split(':')[1]}`) ? n.key.split(':')[1] : '');

/** The notifications in the staff language, with repeats of one kind of late item as one row. */
export function notificationRows(items: Note[]): Row[] {
	const groups = new Map<string, Note[]>();
	for (const n of items) {
		const late = kindOf(n) && waiting(n) && !n.openedAt && !n.resolvedAt;
		const id = late ? `${n.level}:${kindOf(n)}` : n.id;
		groups.set(id, [...(groups.get(id) ?? []), n]);
	}
	return [...groups.values()].map((group) => {
		const [first] = group;
		const ids = group.map((n) => n.id);
		const kind = kindOf(first) ? t(`team.kind.${kindOf(first)}`) : '';
		if (group.length > 1) {
			const late = group.map((n) => waiting(n)!);
			const minutes = Math.max(...late.map((w) => Number(w.minutes)));
			return { ...first, ids, count: 1, title: t('notify.group', { kind, n: group.length }), body: t('notify.groupBody', { subjects: late.map((w) => w.subject).join(', '), wait: formatWait(minutes) }) };
		}
		const nobody = ' Nobody is on duty for it.';
		const alone = first.body.endsWith(nobody);
		const sentence = alone ? first.body.slice(0, -nobody.length) : first.body;
		const wait = waiting(first);
		const said = wait ? t('notify.waited', { subject: wait.subject, wait: formatWait(Number(wait.minutes)), target: wait.target }) : say(sentence);
		const body = alone ? `${said} ${say(nobody.trim())}` : said;
		return { ...first, ids, title: kind ? `${kind}: ${say(first.title)}` : say(first.title), body };
	});
}
