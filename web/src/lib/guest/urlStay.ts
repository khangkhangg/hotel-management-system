const ISO = /^\d{4}-\d{2}-\d{2}$/;

/** The link carries dates that were not used (past or out of order), so the page shows a notice instead of moving them silently. */
export const linkDatesRefused = (params: { get(name: string): string | null }, today: string): boolean => (params.get('checkin') !== null || params.get('checkout') !== null) && stayFromUrl(params, today) === null;

/** The stay a shared link asks for (?checkin=&checkout=&guests=), or null when the dates are missing, past or out of order. */
export function stayFromUrl(params: { get(name: string): string | null }, today: string): { from: string; to: string; adults?: number } | null {
	const from = params.get('checkin') ?? '';
	const to = params.get('checkout') ?? '';
	if (!ISO.test(from) || !ISO.test(to) || from < today || to <= from) return null;
	const guests = Number(params.get('guests'));
	return Number.isInteger(guests) && guests >= 1 && guests <= 20 ? { from, to, adults: guests } : { from, to };
}
