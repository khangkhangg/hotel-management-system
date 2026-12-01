import type { Info, Quote, RatePlan, RoomType } from './types.ts';

export type RoomCard = { type: RoomType; plans: { plan: RatePlan; quote: Quote }[]; from: number | null; soldOut: boolean; left: number | null };

/** One card per room type with a priced plan. A long stay replaces the nightly plans of its type. */
export function roomCards(info: Info, quotes: Record<string, Quote>): RoomCard[] {
	return info.roomTypes.flatMap((type) => {
		let plans = info.ratePlans.flatMap((plan) => (plan.roomTypeId === type.id && quotes[plan.id] ? [{ plan, quote: quotes[plan.id] }] : []));
		if (plans.some((p) => p.quote.monthly)) plans = plans.filter((p) => p.quote.monthly);
		if (!plans.length) return [];
		const open = plans.filter((p) => !p.quote.soldOut);
		const free = Math.max(0, ...open.map((p) => (p.quote.rooms > 0 ? p.quote.free : 0)));
		return [{ type, plans, from: open.length ? Math.min(...open.map((p) => p.quote.total)) : null, soldOut: !open.length, left: free > 0 && free <= 3 ? free : null }];
	});
}
