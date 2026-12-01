// Sample hotels for the theme tests: docs/research/booking-themes/FACTS.md.
import type { Offer } from '../offers.ts';
import type { Info, Quote, RatePlan, RoomType } from '../types.ts';

export type Fixture = { info: Info; quotes: Record<string, Quote> };

const type = (id: string, name: string, more: Partial<RoomType> = {}): RoomType => ({ id, name, baseGuests: 2, maxGuests: 3, sizeM2: 24, beds: '1 king bed', amenities: ['Wi-Fi', 'Air conditioning'], photos: [], descriptions: {}, autoDescriptions: [], ...more });
const plan = (id: string, roomTypeId: string, more: Partial<RatePlan> = {}): RatePlan => ({ id, roomTypeId, name: 'Flexible', freeCancelUntilDays: 2, lateCancelPenalty: 'first_night', lateCancelPercent: 0, ...more });
const quote = (total: number, free: number, rooms: number, more: Partial<Quote> = {}): Quote => ({ total, currency: 'USD', soldOut: false, free, rooms, lines: [{ description: '1 night', amount: total }], ...more });

const breakfast: Offer = {
	id: 'bb',
	name: 'Bed and breakfast',
	description: 'Breakfast each morning.',
	total: 13600,
	allergens: ['eggs', 'gluten', 'milk'],
	meals: [{ packageId: 'b', name: 'Breakfast', date: '2026-12-03', from: '07:00', to: '10:00', perPerson: true, items: [], dishes: [], choices: [{ count: 1, dishes: [{ id: 'eggs', name: 'Eggs and bread', allergens: ['eggs', 'gluten'], allergensRecorded: true, isDefault: true }] }] }]
};

const hotel = (over: Partial<Info>): Info => ({
	name: 'Main hotel',
	currency: 'USD',
	defaultLocale: 'en',
	address: '12 Sample Street',
	today: '2026-12-01',
	legal: { name: 'Main hotel (sample seller)', taxCode: '0312345678', address: '12 Sample Street', phone: '+00 000 000 000', email: 'hello@example.com', vatPercent: 8, vatPeriods: [] },
	payments: ['bank_transfer', 'hotel'],
	roomTypes: [],
	ratePlans: [],
	extras: [],
	checkIn: '14:00',
	directSaving: 5,
	sellerName: '',
	site: { color: '#1F5F4F', theme: 'classic', logo: '', texts: {}, auto: {}, amenities: [], photos: [] },
	reviews: { count: 0, average: 0, recent: [] },
	...over
});

const photo = (id: string, caption: string) => ({ id, caption, width: 1600, height: 1067 });

export const full: Fixture = {
	info: hotel({
		roomTypes: [type('deluxe', 'Deluxe', { photos: [photo('d1', 'Deluxe window')], descriptions: { en: 'A quiet room with a king bed and a desk by the window.' } }), type('suite', 'Suite', { sizeM2: 32, maxGuests: 4 })],
		ratePlans: [plan('p1', 'deluxe'), plan('p2', 'suite')],
		site: {
			color: '#1F5F4F',
			theme: 'classic',
			logo: '',
			texts: { en: { tagline: '62 quiet rooms, five minutes from the river', description: 'Main hotel is a small city hotel on a quiet street near the river.', policies: 'No smoking in the rooms.' } },
			auto: {},
			amenities: ['wifi', 'breakfast', 'laundry'],
			photos: [{ id: 'g1', caption: 'Garden court', cover: true }, { id: 'g2', caption: 'River walk' }]
		},
		reviews: {
			count: 3,
			average: 3.7,
			recent: [
				{ rating: 5, comment: 'Clean room, friendly desk, easy check-in.', name: 'Liam Chen', reply: '', createdAt: '2026-11-01' },
				{ rating: 4, comment: 'Good stay. The air conditioner was loud at night.', name: 'Pia Novak', reply: 'Thank you. We have asked our engineer to check it.', createdAt: '2026-11-02' },
				{ rating: 2, comment: 'The room was not ready when we arrived.', name: 'Quinn Ward', reply: '', createdAt: '2026-11-03' }
			]
		}
	}),
	quotes: { p1: quote(12000, 55, 60, { offers: [breakfast] }), p2: quote(30000, 2, 3) }
};

export const sparse: Fixture = {
	info: hotel({
		name: 'The Grand Riverside Guesthouse and Garden Rooms of Old Town',
		address: '',
		legal: { name: '', taxCode: '', address: '', phone: '', email: '', vatPercent: 8, vatPeriods: [] },
		directSaving: 0,
		checkIn: '',
		roomTypes: [type('deluxe', 'Deluxe', { amenities: [] }), type('suite', 'Suite', { amenities: [] })],
		ratePlans: [plan('p1', 'deluxe'), plan('p2', 'suite')]
	}),
	quotes: { p1: quote(12000, 55, 60), p2: quote(30000, 2, 3) }
};

export const dong: Fixture = {
	info: { ...full.info, currency: 'VND' },
	quotes: { p1: quote(2950000, 55, 60), p2: quote(7400000, 2, 3) }
};

export const monthly: Fixture = {
	info: hotel({
		roomTypes: [type('studio', 'Studio')],
		ratePlans: [plan('long', 'studio', { name: 'Monthly stay', monthly: true })],
		longStay: { minNights: 28, maxNights: 365 }
	}),
	quotes: {
		long: quote(426000, 1, 1, {
			lines: [],
			monthly: {
				model: 'all_in', includes: '', rent: 140000, cleaningFee: 6000, deposit: 50000, extras: [], today: 196000, stayCost: 426000,
				periods: [
					{ from: '2027-01-10', to: '2027-02-08', dueOn: '2027-01-10', amount: 146000 },
					{ from: '2027-02-09', to: '2027-03-10', dueOn: '2027-02-09', amount: 140000 },
					{ from: '2027-03-11', to: '2027-04-09', dueOn: '2027-03-11', amount: 140000 }
				],
				freeCancelDays: 7, lateCancelCost: 'first_month', noticeDays: 30, graceDays: 5, lateFee: 0, lateFeePercent: 0, depositReturnDays: 7
			}
		})
	}
};
