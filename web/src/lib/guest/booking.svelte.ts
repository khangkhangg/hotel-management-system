// The state and actions of the booking page. Themes draw it and never change it.
import { tick } from 'svelte';
import { page } from '$app/state';
import { goto } from '$app/navigation';
import { api, ApiError } from '#lib/api.ts';
import { captureAttribution } from '#lib/booking/attribution.ts';
import { fullMoney } from '#lib/booking/money.ts';
import { cancellationTerms } from './cancellation.ts';
import { roomCards } from './cards.ts';
import { errorText } from './errors.ts';
import { arrow, direction, pickLocale, translate } from './locale.ts';
import { picksOf, type Offer } from './offers.ts';
import { policyItems } from './policies.ts';
import { splitMap } from './visit.ts';
import { keepStay, keptStay, splitGuests } from './stay.ts';
import type { Info, Made, Quote } from './types.ts';
import { linkDatesRefused, stayFromUrl } from './urlStay.ts';

const saved = (): string | undefined => {
	try {
		return localStorage.getItem('guest-locale') ?? undefined;
	} catch {
		return undefined;
	}
};

/** The ISO day n days after another. */
export const addDays = (iso: string, n: number): string => new Date(Date.parse(`${iso}T00:00:00Z`) + n * 86400000).toISOString().slice(0, 10);

export class Booking {
	readonly slug: string;
	readonly preview: boolean;
	#info: () => Info;
	#seq = 0;
	#hold: ReturnType<typeof setTimeout> | undefined;
	// One key per page, so a double click or a retry finds the booking already made.
	#key = crypto.randomUUID();

	constructor(info: () => Info, slug: string, opts: { preview: boolean }) {
		this.#info = info;
		this.slug = slug;
		this.preview = opts.preview;
		// Set here, not on arrival, so the server draws the same dates as the browser and nothing jumps.
		const today = info().today;
		if (today) {
			const asked = stayFromUrl(page.url.searchParams, today); // a shared link (?checkin=&checkout=&guests=) wins over the default
			[this.#from, this.#to] = [asked?.from ?? addDays(today, 1), asked?.to ?? addDays(today, 2)];
			if (asked?.adults) this.#adults = String(asked.adults);
			this.moved = linkDatesRefused(page.url.searchParams, today);
		}
	}

	arrived = $state(false); // the first search has started

	get info(): Info {
		return this.#info();
	}

	gone = $state(false); // a payment return for a booking that is not there
	moved = $state(false); // the link's dates were in the past or out of order, so the page picked dates itself
	needsProof = $state(false); // the booking page opened with the code only: the booking email opens it
	proofEmail = $state('');
	#look: (() => Promise<void>) | null = null;
	locale = $state('en');
	#step = $state<'room' | 'details' | 'done'>(page.params.code ? 'done' : 'room');
	#from = $state('');
	#to = $state('');
	#adults = $state('2');
	#children = $state('0');
	#roomsAsked = $state('1');
	#ages = $state<string[]>([]);
	#promo = $state('');
	quotes = $state<Record<string, Quote>>({});
	chosen = $state<{ typeId: string; planId: string; offer?: Offer } | null>(null);
	dishPicks = $state<Record<string, string>>({});
	answers = $state<Record<number, string[]>>({});
	consent = $state(false);
	policiesRead = $state(false);
	name = $state('');
	email = $state('');
	phone = $state('');
	kind = $state('');
	/** What the guest wants us to know, and when they expect to arrive. Both are optional. */
	requests = $state('');
	arrival = $state('');
	/** The promo code was not accepted: the rooms shown are at the normal price. */
	promoError = $state(false);
	adultsCapped = $state(false);
	#noPromo = false;
	/** Looked ahead for free dates and found none. */
	noNextDates = $state(false);
	defaultStay = ''; // from + to as first filled in; while they still match, the page says the dates are a starting point
	isDefaultStay = $derived(!!this.defaultStay && this.from + this.to === this.defaultStay);
	searched = $state(false);
	wlName = $state('');
	wlEmail = $state('');
	wlDone = $state(false);
	error = $state('');
	offline = $state(false);
	copied = $state(false);
	moreEmail = $state(false);
	otherEmail = $state('');
	sentTo = $state('');
	lastRoomGone = $state(false);
	holdEnded = $state(false);
	busy = $state(false);
	picked = $state<string[]>([]);
	requoted = $state<Quote | null>(null);
	made = $state<Made | null>(null);
	kept = $state(false); // dates are shown only when this device saw the search

	get step() {
		return this.#step;
	}
	set step(v) {
		if (v !== this.#step && typeof window !== 'undefined') window.scrollTo?.(0, 0); // the new step starts at its top, not where the last one was left
		this.#step = v;
		// Nothing is held while the guest types, so after 15 minutes the page only warns that the room and price may have moved.
		clearTimeout(this.#hold);
		this.holdEnded = false;
		if (v === 'details') this.#hold = setTimeout(() => (this.holdEnded = true), 15 * 60_000);
	}

	get from() {
		return this.#from;
	}
	set from(v) {
		if (v !== this.#from) this.#reset();
		this.moved = false;
		this.#from = v;
	}
	get to() {
		return this.#to;
	}
	set to(v) {
		if (v !== this.#to) this.#reset();
		this.moved = false;
		this.#to = v;
	}
	get adults() {
		return this.#adults;
	}
	set adults(v) {
		// no room sleeps more than the largest one, so the box stops there and says why
		const cap = Math.max(0, ...this.info.roomTypes.map((x) => x.maxGuests ?? 0)) * Math.max(1, Math.floor(+this.#roomsAsked) || 1);
		this.adultsCapped = cap > 0 && +v > cap;
		if (this.adultsCapped) v = String(cap);
		if (v !== this.#adults) this.#reset();
		this.#adults = v;
		// a room needs an adult, so fewer adults than rooms lowers the rooms
		if (+v >= 1 && +this.#roomsAsked > +v) this.#roomsAsked = String(Math.floor(+v));
	}
	get children() {
		return this.#children;
	}
	set children(v) {
		if (v !== this.#children) this.#reset();
		this.#children = v;
		const n = this.nChildren;
		this.#ages = Array.from({ length: n }, (_, i) => this.#ages[i] ?? '5');
	}
	get rooms() {
		return this.#roomsAsked;
	}
	set rooms(v) {
		if (v !== this.#roomsAsked) this.#reset();
		this.#roomsAsked = v;
		// and more rooms than adults raises the adults
		if (+v > +this.#adults) this.#adults = String(Math.min(4, Math.floor(+v)));
	}
	get ages() {
		return this.#ages;
	}
	setAge = (i: number, v: string) => {
		if (v === this.#ages[i]) return;
		this.#reset();
		this.#ages[i] = v;
	};
	get promo() {
		return this.#promo;
	}
	set promo(v) {
		if (v !== this.#promo) this.#reset();
		this.#promo = v;
	}

	// Old totals go away with the search they answered, so a summary never pairs new dates with an old price.
	#reset() {
		this.#seq++;
		this.quotes = {};
		this.searched = false;
		this.wlDone = false;
		this.chosen = null;
		this.picked = [];
		this.requoted = null;
		this.error = '';
		this.promoError = false;
		this.#noPromo = false;
		this.noNextDates = false;
		this.offline = false;
		this.lastRoomGone = false;
		this.busy = false;
	}

	t = (key: string, params: Record<string, string | number> = {}) => translate(this.locale, key, params);
	// An extra is named by the owner in one language; the ones we know read in the guest language.
	extraName = (name: string) => {
		const key = `guest.extra.name.${name.toLowerCase().replace(/[^a-z0-9]+/g, '_')}`;
		const text = this.t(key);
		return text === key ? name : text;
	};
	// Owners save a room amenity under its English name; guests read it in their language when we have one.
	amenity = (name: string) => {
		const key = `guest.amenity.${name.toLowerCase().replace(/[^a-z0-9]+/g, '_')}`;
		const text = this.t(key);
		return text === key ? name : text;
	};
	// Plan names and bed lists are the owner's words; the common ones have a translation, the rest stay as written.
	planName = (name: string) => {
		const key = `guest.plan.${name.toLowerCase().replace(/[^a-z0-9]+/g, '_').replace(/^_|_$/g, '')}`;
		const text = this.t(key);
		return text === key ? name : text;
	};
	bedText = (beds: string) => {
		const parts = beds.split(/\s*(,|\bor\b)\s*/i);
		let out = '';
		for (let i = 0; i < parts.length; i++) {
			if (i % 2) { out += parts[i] === ',' ? ', ' : ` ${this.t('guest.bedOr')} `; continue; }
			const m = /^(\d+)\s+(single|double|king|queen|twin|sofa)(?:\s+beds?)?$/i.exec(parts[i].trim());
			if (!m) return beds;
			out += this.t(`guest.bedKind.${m[2].toLowerCase()}`, { count: +m[1] });
		}
		return out;
	};
	money = (n: number) => fullMoney(n, this.info.currency, this.locale);
	dir = $derived(direction(this.locale));
	arrow = $derived(arrow(this.locale));
	nights = $derived(this.from && this.to ? Math.round((Date.parse(this.to) - Date.parse(this.from)) / 86400000) : 0);
	nRooms = $derived(Math.min(4, Math.max(1, Math.floor(+this.rooms) || 1)));
	nChildren = $derived(Math.max(0, Math.min(8, Math.floor(+this.children) || 0)));
	split = $derived(splitGuests(this.nRooms, +this.adults || 1, +this.children || 0));
	// One age per child, handed to the rooms in order; 5 when the box is empty.
	roomAges = $derived.by(() => {
		let used = 0;
		return (this.split ?? []).map((g) => Array.from({ length: g.children }, () => +(this.ages[used++] || 5)));
	});
	cards = $derived(roomCards(this.info, this.quotes));
	current = $derived(this.requoted ?? (this.chosen ? this.quotes[this.chosen.planId] : undefined));
	typeName = $derived(this.info.roomTypes.find((x) => x.id === this.chosen?.typeId)?.name ?? '');
	plan = $derived(this.info.ratePlans.find((x) => x.id === this.chosen?.planId));
	terms = $derived(this.plan && cancellationTerms(this.plan));
	// A tour agency's link carries its channel id; the hotel then names the seller and ignores the promo code.
	seller = $derived(this.info.sellerName ? (page.url.searchParams.get('seller') ?? '') : '');
	needsConsent = $derived(!!this.chosen?.offer && Object.keys(this.answers).length > 0 && !this.consent);
	/** Why confirm is disabled, in the guest's words, or ''. */
	/** A phone number is optional, but when typed it has 7 to 15 digits. */
	phoneBad = $derived.by(() => {
		const n = this.phone.replace(/\D/g, '').length;
		return this.phone.trim() !== '' && (n < 7 || n > 15);
	});
	missingKeys = $derived(
		[
			!this.name.trim() && 'name',
			!/^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(this.email.trim()) && 'email',
			this.phoneBad && 'phoneBad',
			this.needsConsent && 'consent',
			this.info.site?.policyAck && !this.policiesRead && 'policies',
			!this.kind && !this.current?.monthly && 'payment'
		].filter(Boolean) as string[]
	);
	missing = $derived(this.missingKeys.length ? this.t(`guest.missing.${this.missingKeys[0]}`) : '');
	missingMore = $derived(Math.max(0, this.missingKeys.length - 1));
	touched = $state(false); // the guest has started the form, so an off button may say why
	tried = $state(false); // the guest pressed Confirm with something missing
	why = $derived(this.touched || this.tried ? this.missing : '');
	whyMore = $derived(this.touched || this.tried ? this.missingMore : 0);
	// A long stay is billed by the month.
	limits = $derived(this.info.longStay && this.info.ratePlans.some((p) => p.monthly) ? this.info.longStay : undefined);
	// a nightly stay booked online is 30 nights at most, and the hotel sets the limit for monthly stays
	tooLong = $derived(this.nights > (this.limits?.maxNights ?? 30));
	allSoldOut = $derived(this.searched && !this.tooLong && this.cards.length > 0 && this.cards.every((c) => c.soldOut));
	nightlyOf = (typeId: string) => Math.min(...this.info.ratePlans.filter((p) => p.roomTypeId === typeId && !p.monthly && this.quotes[p.id]).map((p) => this.quotes[p.id].total));

	// The hotel's text comes in the guest's language when the hotel wrote it, then in the hotel's own language, then in English.
	siteLocale = (field: string): string => {
		const x = this.info.site.texts;
		return [this.locale, this.info.defaultLocale, 'en', ...Object.keys(x)].find((l) => x[l]?.[field]) ?? '';
	};
	// The description loses its "Map: https://..." line: that is the map point, which the Find us block shows.
	siteText = (field: string): string => {
		const s = this.info.site.texts[this.siteLocale(field)]?.[field] ?? '';
		return field === 'description' ? splitMap(s).text : s;
	};
	mapUrl = $derived(this.info.visit?.mapUrl || splitMap(this.info.site.texts[this.siteLocale('description')]?.description ?? '').mapUrl);
	/** What a guest should know about a hotel text: it is machine translated, or it is only in a language they did not choose. */
	note = (field: string): string => {
		// The tagline's note already says it when the description is untranslated too, so say it once.
		if (field === 'description' && this.siteText('tagline') && this.note('tagline')) return '';
		const l = this.siteLocale(field);
		if (!l) return '';
		if (this.machine(field)) return this.t('guest.machine');
		return l === this.locale ? '' : this.t('guest.onlyIn', { language: new Intl.DisplayNames([this.locale], { type: 'language' }).of(l) ?? l });
	};
	/** An owner text that exists but only in another language than the guest's, with no machine translation. */
	untranslated = (field: string): boolean => !!this.siteText(field) && this.siteLocale(field) !== this.locale && !this.machine(field);
	/** The hotel's policy texts that have words, in reading order. 'policies' is the old free text, shown as Other. */
	policyItems = $derived(policyItems(this.info.site.texts, this.locale, this.info.defaultLocale));

	// A text a translation service wrote says so, since nobody has read it.
	machine = (field: string): boolean => !!this.info.site.auto?.[this.siteLocale(field)]?.includes(field);

	pickLanguage = (l: string) => {
		this.locale = l;
		try {
			localStorage.setItem('guest-locale', l);
		} catch {
			/* the choice lasts until the page closes */
		}
	};

	/** What the page does on arrival, in the browser. Returns the clean-up. */
	start = (): (() => void) => {
		const info = this.info;
		this.locale = pickLocale({ url: page.url.searchParams.get('lang') ?? undefined, saved: saved(), browser: navigator.languages, fallback: info.defaultLocale });
		if (page.url.searchParams.get('lang') === this.locale) this.pickLanguage(this.locale); // the confirmation has its own address, without ?lang
		this.kind = info.payments.length === 1 ? info.payments[0] : ''; // with a choice, the guest makes it
		if (!this.preview) captureAttribution();
		// A stay for tomorrow night is the usual first try, so the guest sees rooms without typing dates first.
		if (!this.from && !this.to) {
			const today = info.today ?? new Date().toISOString().slice(0, 10);
			this.from = addDays(today, 1);
			this.to = addDays(today, 2);
			this.defaultStay = this.from + this.to;
		}
		// Back from the payment page: the webhook may take a few seconds to confirm, so ask a few times.
		const code = page.params.code ?? page.url.searchParams.get('done');
		let tries = 0;
		let timer: ReturnType<typeof setTimeout>;
		const look = async () => {
			try {
				const made = await api.get<Made>(`/api/public/${this.slug}/bookings/${code}`);
				const stay = keptStay(code!);
				if (stay) {
					[this.from, this.to, this.adults, this.children, this.rooms, this.email] = [stay.from, stay.to, stay.adults, stay.children, stay.rooms, stay.email ?? ''];
					this.kept = true;
				}
				this.made = made;
				this.step = 'done';
				if (made.status === 'pending' && ++tries < 10) timer = setTimeout(look, 2000);
			} catch (e) {
				if (e instanceof ApiError && e.code === 'proof_needed') this.needsProof = true;
				else this.gone = true;
			}
		};
		this.#look = look;
		if (code) look();
		else this.search();
		return () => {
			clearTimeout(timer);
			clearTimeout(this.#hold);
		};
	};

	#stay = (dates?: [string, string]) => ({
		seller: this.seller,
		promo: this.seller || this.#noPromo ? '' : this.promo.trim(),
		extras: this.picked.map((id) => ({ id, quantity: 1 })),
		rooms: (this.split ?? []).map((g, i) => ({ from: dates?.[0] ?? this.from, to: dates?.[1] ?? this.to, ...g, childAges: this.roomAges[i] }))
	});
	#body = (planId: string, typeId: string, offer?: Offer) => {
		const stay = this.#stay();
		return { ...stay, rooms: stay.rooms.map((r) => ({ roomTypeId: typeId, ratePlanId: planId, ...r, ...(offer ? { offerId: offer.id, picks: picksOf(offer, this.dishPicks) } : {}) })) };
	};
	#quote = (planId: string, typeId: string, offer?: Offer) => api.post<Quote>(`/api/public/${this.slug}/quote`, { ...this.#body(planId, typeId, offer), paymentKind: 'hotel' });

	// A request that never reached the hotel keeps what the guest typed and offers Try again.
	#oops = (e: unknown): string => {
		if (e instanceof TypeError) {
			this.offline = true;
			return '';
		}
		return e instanceof ApiError ? errorText(this.t, e.code) : this.t('guest.error.generic');
	};

	// Extras change the total, so the quote is asked again with them.
	toggleExtra = async (id: string) => {
		this.picked = this.picked.includes(id) ? this.picked.filter((x) => x !== id) : [...this.picked, id];
		if (!this.chosen) return;
		try {
			this.requoted = await this.#quote(this.chosen.planId, this.chosen.typeId, this.chosen.offer);
		} catch {
			this.error = this.t('guest.error.generic');
		}
	};

	select = async (typeId: string, planId: string, offer?: Offer) => {
		this.picked = [];
		this.requoted = null;
		if (offer) {
			[this.dishPicks, this.answers, this.consent, this.error, this.busy] = [{}, {}, false, '', true];
			const seq = this.#seq;
			try {
				const quote = await this.#quote(planId, typeId, offer);
				if (seq !== this.#seq) return;
				this.requoted = quote;
			} catch (e) {
				if (seq === this.#seq) this.error = this.#oops(e);
				return;
			} finally {
				if (seq === this.#seq) this.busy = false;
			}
		}
		this.chosen = { typeId, planId, offer };
		this.touched = false;
		this.step = 'details';
	};

	search = async (event?: Event) => {
		event?.preventDefault();
		this.#reset();
		this.arrived = true;
		const seq = this.#seq;
		if (this.nights < 1) return;
		if (!this.split) {
			this.error = this.t('guest.roomsNeedAdults');
			return;
		}
		const biggest = Math.max(0, ...this.info.roomTypes.map((x) => x.maxGuests ?? 0));
		const most = Math.max(...this.split.map((g) => g.adults + g.children));
		if (biggest && most > biggest) {
			this.error = this.t('guest.tooManyGuests', { count: most });
			return;
		}
		this.busy = true;
		try {
			const reply = await this.#availability();
			// The reply stops at 20 plans, so the others are quoted one by one. A plan with no price is left out.
			const rest = await Promise.all(
				this.info.ratePlans
					.filter((p) => !(p.id in reply.plans))
					.map(async (p) => {
						try {
							return [p.id, await this.#quote(p.id, p.roomTypeId)] as const;
						} catch (e) {
							if (!(e instanceof ApiError) || e.code === 'slow_down' || e.code === 'promo_invalid') throw e;
							return [p.id, null] as const;
						}
					})
			);
			if (seq !== this.#seq) return;
			this.quotes = Object.fromEntries([...Object.entries(reply.plans), ...rest].filter((x): x is [string, Quote] => !!x[1]));
			this.searched = true;
		} catch (e) {
			if (seq === this.#seq) this.error = this.#oops(e);
		} finally {
			if (seq === this.#seq) this.busy = false;
		}
	};

	joinWaitlist = async (event?: Event) => {
		event?.preventDefault();
		if (this.preview) return;
		this.error = '';
		this.busy = true;
		try {
			await api.post(`/api/public/${this.slug}/waitlist`, { name: this.wlName, email: this.wlEmail, arrive: this.from, depart: this.to, adults: +this.adults || 1, locale: this.locale });
			this.wlDone = true;
		} catch (e) {
			this.error = this.#oops(e);
		}
		this.busy = false;
	};

	/** The booking email is the proof for a booking page opened in a browser that did not make the booking. */
	prove = async (event?: Event) => {
		event?.preventDefault();
		this.error = '';
		this.busy = true;
		try {
			await api.post(`/api/public/${this.slug}/bookings/${page.params.code}/verify`, { email: this.proofEmail.trim() });
			this.needsProof = false;
			await this.#look?.();
		} catch (e) {
			this.error = e instanceof ApiError && e.code === 'no_match' ? this.t('guest.proof.noMatch') : this.#oops(e);
		} finally {
			this.busy = false;
		}
	};

	book = async (event?: Event) => {
		event?.preventDefault();
		if (this.preview || !this.chosen || this.busy) return;
		if (this.missing) {
			this.tried = true;
			await tick();
			document.querySelector<HTMLElement>('#guest-form [aria-invalid="true"]')?.focus();
			return;
		}
		this.error = '';
		this.offline = false;
		this.busy = true;
		const { planId, typeId, offer } = this.chosen;
		try {
			const made = await api.post<Made>(`/api/public/${this.slug}/bookings`, {
				guest: { name: this.name, email: this.email, phone: this.phone, locale: this.locale, requests: this.requests.trim() || undefined, arrivalTime: this.arrival || undefined },
				paymentKind: this.current?.monthly ? 'bank_transfer' : this.kind,
				key: this.#key,
				policyVersion: this.info.site.policyAck ? this.info.site.policyVersion : undefined,
				attribution: captureAttribution(),
				...this.#body(planId, typeId, offer),
				...(offer && Object.keys(this.answers).length
					? {
							diet: Object.entries(this.answers).map(([person, allergens]) => ({ person: +person, allergens })),
							consent: this.consent,
							consentText: `${this.t('guest.offer.consent')} ${this.t('guest.offer.consentNote')}`,
							consentLang: this.locale
						}
					: {})
			});
			this.made = made;
			keepStay(made.code, { from: this.from, to: this.to, adults: this.adults, children: this.children, rooms: this.rooms, email: this.email.trim() });
			this.kept = true;
			if (made.checkoutUrl) {
				window.location.href = made.checkoutUrl;
				return;
			}
			this.step = 'done';
			// its own address, so a refresh or Back finds the booking
			goto(`/book/${this.slug}/booking/${made.code}`, { reset: false });
		} catch (e) {
			if (e instanceof TypeError) {
				this.offline = true;
				this.busy = false;
				return;
			}
			const code = e instanceof ApiError && e.code ? e.code : 'generic';
			this.error = errorText(this.t, code);
			if (code === 'policy_changed') this.policiesRead = false;
			if (code === 'sold_out' || code === 'offer_gone' || code === 'dish_sold_out') {
				const message = this.error;
				this.step = 'room';
				await this.search();
				this.error = message;
				this.lastRoomGone = code === 'sold_out';
			}
		}
		this.busy = false;
	};

	checkAgain = async () => {
		try {
			this.made = await api.get<Made>(`/api/public/${this.slug}/bookings/${this.made?.code}`);
		} catch (e) {
			this.error = this.#oops(e);
		}
	};
	retry = () => (this.step === 'details' ? this.book() : this.search());

	/** The availability answer. A promo code the hotel does not know is flagged, and the rooms are shown without it. */
	#availability = async () => {
		const ask = () => api.post<{ plans: Record<string, Quote | null> }>(`/api/public/${this.slug}/availability`, { ...this.#stay(), paymentKind: 'hotel' });
		try {
			return await ask();
		} catch (e) {
			if (!(e instanceof ApiError) || e.code !== 'promo_invalid' || !this.promo.trim()) throw e;
			this.promoError = true;
			this.#noPromo = true;
			return ask();
		}
	};

	removePromo = () => {
		this.promo = '';
		return this.search();
	};

	/** Looks ahead, a day at a time, for the first dates with a free room for the same number of nights. */
	nextDates = async (typeId?: string) => {
		this.busy = true;
		this.noNextDates = false;
		const seq = this.#seq;
		try {
			for (let i = 1; i <= 30; i++) {
				const [from, to] = [addDays(this.from, i), addDays(this.to, i)];
				const reply = await api.post<{ plans: Record<string, Quote | null> }>(`/api/public/${this.slug}/availability`, { ...this.#stay([from, to]), paymentKind: 'hotel' });
				if (seq !== this.#seq) return;
				if (Object.entries(reply.plans).some(([id, q]) => q && !q.soldOut && (!typeId || this.info.ratePlans.some((p) => p.id === id && p.roomTypeId === typeId)))) {
					this.from = from;
					this.to = to;
					return this.search();
				}
			}
			this.noNextDates = true;
		} catch (e) {
			this.error = this.#oops(e);
		}
		this.busy = false;
	};

	copy = async (text: string = this.made?.code ?? '') => {
		try {
			await navigator.clipboard.writeText(text);
			this.copied = true;
			setTimeout(() => (this.copied = false), 3000);
		} catch {
			/* the value is on the screen to copy by hand */
		}
	};

	sendElsewhere = async (event?: Event) => {
		event?.preventDefault();
		this.busy = true;
		this.error = '';
		try {
			await api.post(`/api/public/${this.slug}/bookings/${this.made?.code}/email`, { email: this.email, newEmail: this.otherEmail.trim() });
			this.sentTo = this.otherEmail.trim();
			this.moreEmail = false;
		} catch (e) {
			this.error = this.#oops(e);
		}
		this.busy = false;
	};

	// A failed card payment opens a new payment page for the same booking. If the hotel has let it go meanwhile, the status says so.
	tryAgain = async () => {
		this.busy = true;
		this.error = '';
		try {
			window.location.href = (await api.post<{ checkoutUrl: string }>(`/api/public/${this.slug}/bookings/${this.made?.code}/retry-card`, {})).checkoutUrl;
		} catch (e) {
			if (e instanceof ApiError && e.code === 'not_failed') await this.checkAgain();
			else this.error = this.#oops(e);
			this.busy = false;
		}
	};

	// A new booking needs a new key, or the server would answer with the old one.
	bookAgain = () => {
		this.#reset();
		this.sentTo = '';
		this.moreEmail = false;
		this.#key = crypto.randomUUID();
		this.made = null;
		this.step = 'room';
	};
}

export const createBooking = (info: () => Info, slug: string, opts: { preview: boolean }): Booking => new Booking(info, slug, opts);
