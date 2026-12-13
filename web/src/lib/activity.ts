import { alertText } from './alerts/alertText.ts';
import { formatDay } from './booking/dates.ts';
import type { Alert } from './booking/types.ts';
import { has, locale, t } from './i18n.ts';
import { roleLabels, type Role } from './nav.ts';

export type Entry = {
	id: string;
	at: string;
	actor: { id: string | null; name: string; role: string };
	viewAs: string;
	action: string;
	target: { type: string; id: string | null; label: string };
	before: Record<string, unknown> | null;
	after: Record<string, unknown> | null;
	reason: string;
	device: string;
	ip?: string;
	place?: string;
	traceId?: string | null;
};

/** What the server stored as a label, unless it is a code or an English constant no reader should see. */
function subject({ type, label }: Entry['target']): string {
	if (['property', 'alert', 'automation', 'message_rule', 'profit_setup'].includes(type)) return '';
	const text = type === 'work_item' ? label.slice(label.indexOf(' ') + 1) : label;
	if (/^[a-z]+(_[a-z]+)+$/.test(text)) return '';
	return text.replace(/\d{4}-\d{2}-\d{2}/g, (d) => formatDay(d));
}

/** Rows written before alerts kept their facts hold only the server's English sentence. */
function alertSentence(e: Entry): string {
	const kind = e.target.label;
	const text = typeof e.after?.text === 'string' ? e.after.text : '';
	const facts = e.after?.facts as Record<string, unknown> | undefined;
	if (text && facts) return alertText({ checkKind: kind, reason: { text, facts } } as unknown as Alert);
	if (text && locale === 'en') return text;
	return has(`activity.alertKind.${kind}`) ? t(`activity.alertKind.${kind}`) : '';
}

export function describeEntry(e: Entry): string {
	if (e.action === 'alert.opened') return t('activity.did.alert.opened', { name: alertSentence(e) });
	if (e.action === 'view_as.changed' && e.after) {
		const to = e.after.viewAs;
		return to ? t('activity.viewTo', { role: roleLabels[to as Role] ?? String(to) }) : t('activity.viewBack');
	}
	// old payment rows were labelled with the method, which is not who the payment was for
	const unnamed = e.action === 'payment.recorded' && /^(cash|card_terminal|bank_transfer|card_online|other)?$/.test(e.target.label);
	const key = unnamed ? 'activity.did.payment.plain' : has(`activity.did.${e.action}`) ? `activity.did.${e.action}` : 'activity.did.other';
	// Sign-ins and passwords are about the person already named.
	const name = unnamed || /^(signin\.|signout$|password\.|view_as\.)/.test(e.action) ? '' : subject(e.target);
	const said = t(key, { name });
	// A sentence without a {name} slot gets the subject after it.
	return !name || said.includes(name) ? said : `${said}: ${name}`;
}

/** The actions the filter offers, with the first meaning "everything". */
export const actionOptions: { id: string; label: string }[] = [
	'', 'user.invited', 'user.invite_revoked', 'user.joined', 'user.role_changed', 'user.deactivated', 'user.reactivated',
	'user.signin_reset', 'password.changed', 'signin.succeeded', 'signin.failed', 'view_as.changed'
].map((id) => ({ id, label: t(`activity.filter.${id || 'all'}`) }));

const word = (field: string, value: unknown) => {
	const v = String(value);
	if (field === 'role') return roleLabels[v as Role] ?? v;
	return has(`status.${v}`) ? t(`status.${v}`).toLocaleLowerCase(locale) : v.replaceAll('_', ' ');
};

/** What changed, in a few words, such as "Role: Front desk to Revenue". Empty when there is nothing to show. */
export function describeChange(e: Entry): string {
	const after = e.after ?? {};
	const before = e.before ?? {};
	for (const field of ['role', 'status']) {
		if (after[field] === undefined || after[field] === null) continue;
		const words = { field: t(`activity.field.${field}`), before: word(field, before[field]), after: word(field, after[field]) };
		return t(before[field] !== undefined ? 'activity.change' : 'activity.changeTo', words);
	}
	return '';
}
