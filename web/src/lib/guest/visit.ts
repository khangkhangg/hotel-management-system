// Where the hotel is and how a guest reaches it, from the owner's own words and fields.
const mapLine = /^\s*Map:\s*(https?:\/\/\S+)\s*$/im;

/** A "Map: https://..." line in the description is a map point, not text a guest should read. */
export function splitMap(description: string): { text: string; mapUrl: string } {
	const m = description.match(mapLine);
	return { text: description.replace(mapLine, '').trim(), mapUrl: m?.[1] ?? '' };
}

export const directionsUrl = (address: string, mapUrl: string): string =>
	mapUrl || (address ? `https://www.google.com/maps/search/?api=1&query=${encodeURIComponent(address)}` : '');

// shortcut: the embed is a Google search-by-text frame, so it follows the address; swap it for a pinned map when the owner enters coordinates.
export const embedUrl = (address: string, mapUrl: string): string =>
	mapUrl ? `https://www.google.com/maps?q=${encodeURIComponent(address || mapUrl)}&output=embed` : '';

export const telHref = (phone: string): string => (phone ? `tel:${phone.replace(/[^\d+]/g, '')}` : '');
export const waHref = (phone: string): string => (phone ? `https://wa.me/${phone.replace(/\D/g, '')}` : '');

export const hoursText = (checkIn: string, checkOut: string) => ({ checkIn: checkIn.slice(0, 5), checkOut: checkOut.slice(0, 5) });
