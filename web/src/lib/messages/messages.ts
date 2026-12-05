import { locale } from '#lib/i18n.ts';
export type Rule = {
	kind: string;
	enabled: boolean;
	always: boolean;
	locked: boolean;
	missing: string[];
	days: number;
	timed: boolean;
	channel: 'email' | 'chat';
	sent: number;
	bounced: number;
	filledIn: number;
	reviews: number;
	waiting: number;
};

export type Automatic = { country: string; languages: string[]; canEdit: boolean; items: Rule[] };

export type Template = {
	id: string;
	name: string;
	ruleKind: string | null;
	sent: number;
	updatedAt: string | null;
	updatedBy: string;
	languages: { language: string; checked: boolean }[];
};

export type Text = { language: string; subject: string; body: string; pendingBody: string; checked: boolean; checkedBy: string; checkedAt: string | null; updatedBy: string };

export type TemplateDetail = { id: string; name: string; ruleKind: string | null; languages: string[]; texts: Text[] };

export type Sent = { id: string; guest: string; kind: string; channel: string; status: 'sent' | 'bounced' | 'no_email'; sentAt: string };

/** The fields a text may hold. The server refuses any other. */
export const fields = ['guest name', 'booking code', 'arrival date', 'hotel'];

export const insertField = (body: string, field: string, at: number) => {
	const tag = `{${field}}`;
	return { body: body.slice(0, at) + tag + body.slice(at), caret: at + tag.length };
};

const names = new Intl.DisplayNames([locale], { type: 'language' });

export const languageName = (code: string, country = '') => (code === 'pt' && country === 'BR' ? 'Portuguese (Brazil)' : (names.of(code) ?? code));

/** The one number beside a message that leads somewhere: filled in, reviews left, guests waiting. */
export const countOf = (r: Rule) =>
	r.kind === 'checkin_invite'
		? { key: 'msgs.count.filledIn', n: r.filledIn }
		: r.kind === 'review_request'
			? { key: 'msgs.count.reviews', n: r.reviews }
			: r.kind === 'waiting_list'
				? { key: 'msgs.count.waiting', n: r.waiting }
				: null;

export const rowState =(r: Rule): 'always' | 'on' | 'off' | 'locked' => (r.always ? 'always' : r.enabled ? 'on' : r.locked ? 'locked' : 'off');

/** How many messages wait for a manager to check their text. */
export const lockedCount = (rules: Rule[]) => rules.filter((r) => rowState(r) === 'locked').length;
