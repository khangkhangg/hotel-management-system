/** Which record a risk reason was read from: the key of `risk.source.*`. */
const sourceOf: Record<string, string> = {
	disposable_email: 'email',
	many_for_email: 'email',
	many_from_address: 'address',
	last_minute_card: 'payment',
	long_stay: 'stay',
	odd_name: 'name'
};

/** The facts a score was built from, named once each. */
export const sourcesOf = (reasons: { code: string }[]) => [...new Set(reasons.map((r) => sourceOf[r.code]).filter(Boolean))];

const known: Record<string, string> = { direct: 'Direct', website: 'Booking page', booking_com: 'Booking.com', expedia: 'Expedia', agoda: 'Agoda', airbnb: 'Airbnb' };

/** A booking channel as a person reads it. A channel the hotel added reads as its own words. */
export const channelName = (c: string) => known[c] ?? c.charAt(0).toUpperCase() + c.slice(1).replaceAll('_', ' ');
