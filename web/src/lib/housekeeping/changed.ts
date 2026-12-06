import { formatTime } from '#lib/format.ts';
import { ApiError } from '#lib/api.ts';
import { t } from '#lib/i18n.ts';
import { session } from '#lib/session.svelte.ts';

/** Words for a save that lost to somebody else (409 changed or already_closed), or null for any other error. */
export function changedText(e: unknown, keepsText = false): string | null {
	if (!(e instanceof ApiError) || (e.code !== 'changed' && e.code !== 'already_closed')) return null;
	const name = String(e.detail.changedBy ?? '');
	const at = e.detail.at ? new Date(String(e.detail.at)) : null;
	const time = at && !Number.isNaN(+at) && +at > 0 ? formatTime(at, session.timeZone || 'UTC') : '';
	const who = name && time ? t('conflict.byAt', { name, time }) : name ? t('conflict.by', { name }) : t('conflict.someone');
	return keepsText ? `${who} ${t('conflict.kept')}` : who;
}
