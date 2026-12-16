// The shapes of api/internal/guestbooking that the guest pages read.
import type { Monthly } from './monthly.ts';
import type { Offer } from './offers.ts';

export type RoomPhoto = { id: string; caption: string; width: number; height: number };

export type RoomType = {
	id: string;
	name: string;
	baseGuests: number;
	maxGuests: number;
	sizeM2: number;
	beds: string;
	amenities: string[];
	photos?: RoomPhoto[];
	descriptions?: Record<string, string>;
	autoDescriptions?: string[];
};

export type RatePlan = {
	id: string;
	roomTypeId: string;
	name: string;
	freeCancelUntilDays: number;
	lateCancelPenalty: string;
	lateCancelPercent: number;
	monthly?: boolean;
};

export type Info = {
	name: string;
	currency: string;
	defaultLocale: string;
	address: string;
	today?: string; timeZone?: string;
	visit?: { mapUrl: string; whatsapp: string; checkOut: string; deskHours?: string; distances?: { label: string; amount: number; unit: "km" | "min" }[] };
	legal: { name: string; taxCode: string; address: string; phone: string; email: string; vatPercent: number; vatPeriods: { from: string; to: string; percent: number }[] };
	payments: string[];
	bankDeposit?: number;
	roomTypes: RoomType[];
	ratePlans: RatePlan[];
	longStay?: { minNights: number; maxNights: number };
	extras: { id: string; name: string; unit: string; price: number }[];
	services?: { id: string; name: string; description: string; unit: string; price: number }[]; // asked for after booking
	checkIn: string;
	directSaving: number;
	sellerName: string;
	site: {
		color: string;
		theme?: string;
		logo: string;
		policyAck?: boolean;
		indexable?: boolean;
		policyVersion?: string;
		texts: Record<string, Record<string, string>>;
		auto: Record<string, string[]>;
		amenities: string[];
		photos: { id: string; caption: string; width: number; height: number; cover?: boolean }[];
	};
	reviews: { count: number; average: number; recent: { rating: number; comment: string; name: string; reply: string; createdAt: string }[] };
};

export type Quote = { total: number; currency: string; soldOut: boolean; free: number; rooms: number; lines: { description: string; amount: number }[]; monthly?: Monthly; offers?: Offer[] };

export type Made = { code: string; total?: number; currency: string; status: string; checkoutUrl?: string; bankDetails?: string; depositNow?: number; holdUntil?: string; card?: string; monthly?: Monthly; room?: string; from?: string; to?: string; requests?: string; arrivalTime?: string; paymentKind?: string; rooms?: number; lines?: { description: string; amount: number }[] };
