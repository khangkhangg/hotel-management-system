type T = (key: string, params?: Record<string, string | number>) => string;

/** How long until a moment, as "2 h 30 min" or "5 min" in the guest's language; null once it has passed. */
export function timeLeft(until: string, now: number, t: T): string | null {
	const minutes = Math.ceil((Date.parse(until) - now) / 60_000);
	if (minutes <= 0) return null;
	const h = Math.floor(minutes / 60);
	return h > 0 ? t('manage.timeLeft', { h, m: minutes % 60 }) : t('manage.minutesLeft', { m: minutes });
}
