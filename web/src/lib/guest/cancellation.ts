export type Terms = { freeCancelUntilDays: number; lateCancelPenalty: string; lateCancelPercent: number };

/** Which sentence tells a guest what cancelling costs, and the numbers it needs. */
export function cancellationTerms(p: Terms): { key: string; params: Record<string, number> } {
	if (p.freeCancelUntilDays <= 0 && p.lateCancelPenalty === 'full') return { key: 'guest.cancel.none', params: {} };
	if (p.lateCancelPenalty === 'none') return { key: 'guest.cancel.free', params: {} };
	const params: Record<string, number> = { days: p.freeCancelUntilDays };
	if (p.lateCancelPenalty === 'percent') params.percent = p.lateCancelPercent;
	return { key: `guest.cancel.${p.lateCancelPenalty}`, params };
}

/** A rate plan's name for a list: the room type first, unless the plan has the same name, so a hotel never reads "Standard Standard". */
export function planLabel(roomType: string | undefined, plan: string): string {
	return !roomType || roomType.trim().toLowerCase() === plan.trim().toLowerCase() ? plan : `${roomType} ${plan}`;
}

/** What the cancel dialog tells a guest about their money. Card money goes back by itself. Money paid at the desk or by transfer becomes a refund request that staff approve. */
export function cancelNote(v: { penalty: number; refund: number; hotelRefund: number }): { key: string; amount?: number } {
	if (v.penalty > 0) return { key: 'manage.penalty', amount: v.penalty };
	if (v.refund > 0) return { key: 'manage.refundWill', amount: v.refund };
	if (v.hotelRefund > 0) return { key: 'manage.refundByHotel', amount: v.hotelRefund };
	return { key: 'manage.nothingToRefund' };
}

/** One line per distinct rule. When a hotel has more than one, each line names its plans, so "Not refundable" is never nameless. */
export function ruleLines(plans: (Terms & { name: string })[], t: (key: string, params?: Record<string, string | number>) => string): string[] {
	const groups = new Map<string, { text: string; names: string[] }>();
	for (const p of plans) {
		const c = cancellationTerms(p);
		const text = t(c.key, c.params);
		const g = groups.get(text) ?? { text, names: [] };
		// Room types share plan names, and a guest reads each name once.
		if (!g.names.includes(p.name)) g.names.push(p.name);
		groups.set(text, g);
	}
	return [...groups.values()].map((g) => (groups.size > 1 ? `${g.names.join(', ')}: ${g.text}` : g.text));
}
