<script lang="ts">
	import { cancellationTerms } from '#lib/guest/cancellation.ts';
	import { onMount } from 'svelte';
	import { page } from '$app/state';
	import { captureAttribution } from '#lib/booking/attribution.ts';
	import { api, ApiError } from '#lib/api.ts';
	import { formatMoney } from '#lib/booking/money.ts';
	import { direction, offered, pickLocale, translate } from '#lib/guest/locale.ts';
	import { canonicalUrl, hotelJsonLd, metaDescription, serializeJsonLd } from '#lib/guest/seo.ts';
	import { bankFields, keepStay, keptStay, splitGuests, vatForStay } from '#lib/guest/stay.ts';
	import Button from '#lib/ui/Button.svelte';
	import GuestFooter from '#lib/guest/GuestFooter.svelte';
	import OfferChoices from '#lib/guest/OfferChoices.svelte';
	import { allergenLine, mealWhen, picksOf, type Offer } from '#lib/guest/offers.ts';
	import PhotoViewer from '#lib/guest/PhotoViewer.svelte';
	import Field from '#lib/ui/Field.svelte';
	import MonthlyLedger from '#lib/guest/MonthlyLedger.svelte';
	import type { Monthly } from '#lib/guest/monthly.ts';

	type Info = {
		name: string;
		currency: string;
		defaultLocale: string;
		address: string;
		legal: { name: string; taxCode: string; address: string; phone: string; email: string; vatPercent: number; vatPeriods: { from: string; to: string; percent: number }[] };
		payments: string[];
		roomTypes: { id: string; name: string; baseGuests: number; maxGuests: number; sizeM2: number; beds: string; amenities: string[] }[];
		ratePlans: { id: string; roomTypeId: string; name: string; freeCancelUntilDays: number; lateCancelPenalty: string; lateCancelPercent: number; monthly?: boolean }[];
		longStay?: { minNights: number; maxNights: number };
		extras: { id: string; name: string; unit: string; price: number }[];
		checkIn: string; directSaving: number; sellerName: string; site: { color: string; logo: string; texts: Record<string, Record<string, string>>; auto: Record<string, string[]>; amenities: string[]; photos: { id: string; caption: string }[] };
		reviews: { count: number; average: number; recent: { rating: number; comment: string; name: string; reply: string; createdAt: string }[] };
	};
	type Quote = { total: number; currency: string; soldOut: boolean; free: number; rooms: number; lines: { description: string; amount: number }[]; monthly?: Monthly; offers?: Offer[] };
	type Made = { code: string; total?: number; currency: string; status: string; checkoutUrl?: string; bankDetails?: string; holdUntil?: string; card?: string; monthly?: Monthly };

	const slug = page.params.slug ?? '';
	const saved = (() => {
		try {
			return localStorage.getItem('guest-locale') ?? undefined;
		} catch {
			return undefined;
		}
	})();

	let { data }: { data: { info: Info } } = $props();
	const info = $derived<Info | null>(data.info);
	let missing = $state(false);
	let locale = $state('en');
	let step = $state<'room' | 'details' | 'done'>('room');
	let from = $state('');
	let to = $state('');
	let adults = $state('2');
	let children = $state('0');
	let ages = $state<string[]>([]);
	let quotes = $state<Record<string, Quote>>({});
	let chosen = $state<{ typeId: string; planId: string; offer?: Offer } | null>(null);
	// the offer's dish and allergy answers
	let dishPicks = $state<Record<string, string>>({});
	let answers = $state<Record<number, string[]>>({});
	let consent = $state(false);
	const needsConsent = $derived(!!chosen?.offer && Object.keys(answers).length > 0 && !consent);
	const terms = $derived.by(() => {
		const p = info?.ratePlans.find((x) => x.id === chosen?.planId);
		return p && cancellationTerms(p);
	});
	let name = $state('');
	let email = $state('');
	let phone = $state('');
	let kind = $state('');
	let promo = $state('');
	let searched = $state(false);
	let wlName = $state('');
	let wlEmail = $state('');
	let wlDone = $state(false);
	let error = $state('');
	let offline = $state(false);
	let copied = $state(false);
	let rooms = $state('1');
	let moreEmail = $state(false);
	let otherEmail = $state('');
	let sentTo = $state('');
	let lastRoomGone = $state(false);
	let holdEnded = $state(false);
	// Nothing is held while the guest types, so after 15 minutes the page only warns that the room and price may have moved.
	$effect(() => {
		if (step !== 'details') return;
		holdEnded = false;
		const id = setTimeout(() => (holdEnded = true), 15 * 60_000);
		return () => clearTimeout(id);
	});
	let busy = $state(false);
	let viewing = $state<number | null>(null);
	let picked = $state<string[]>([]);
	let requoted = $state<Quote | null>(null);
	let made = $state<Made | null>(null);
	let kept = $state(false); // dates are shown only when this device saw the search

	const t = (key: string, params: Record<string, string | number> = {}) => translate(locale, key, params);
	const nights = $derived(from && to ? Math.round((Date.parse(to) - Date.parse(from)) / 86400000) : 0);
	const dir = $derived(direction(locale));
	const money = (n: number) => formatMoney(n, info?.currency ?? 'USD');
	const current = $derived(requoted ?? (chosen ? quotes[chosen.planId] : undefined));
	const typeName = $derived(info?.roomTypes.find((x) => x.id === chosen?.typeId)?.name ?? '');
	const steps = $derived(['room', 'details', 'done'] as const);

	// The hotel arrives with the page, so search engines read it. The guest's own language is picked here, in the browser.
	$effect(() => {
		if (!info) return;
		locale = pickLocale({ url: page.url.searchParams.get('lang') ?? undefined, saved, browser: navigator.languages, fallback: info.defaultLocale });
		kind = info.payments[0] ?? '';
		// A stay for tomorrow night is the usual first try, so the guest sees rooms without typing dates first.
		if (!from && !to) {
			const day = (n: number) => new Date(Date.now() + n * 86400000).toISOString().slice(0, 10);
			from = day(1);
			to = day(2);
		}
	});
	// Back from the payment page: the webhook may take a few seconds to confirm, so ask a few times.
	$effect(() => {
		const code = page.url.searchParams.get('done');
		if (!code) return;
		let tries = 0;
		let timer: ReturnType<typeof setTimeout>;
		const look = async () => {
			try {
				made = await api.get<Made>(`/api/public/${slug}/bookings/${code}`);
				const stay = keptStay(code);
				if (stay) ({ from, to, adults, children, rooms } = stay, (kept = true));
				step = 'done';
				if (made.status === 'pending' && ++tries < 10) timer = setTimeout(look, 2000);
			} catch {
				missing = true;
			}
		};
		look();
		return () => clearTimeout(timer);
	});
	// The hotel's text comes in the guest's language when the hotel wrote it, then in the hotel's own language, then in English.
	const siteLocale = (field: string): string => {
		const x = info?.site.texts;
		return x ? ([locale, info!.defaultLocale, 'en', ...Object.keys(x)].find((l) => x[l]?.[field]) ?? '') : '';
	};
	const siteText = (field: string): string => info?.site.texts[siteLocale(field)]?.[field] ?? '';
	// A text a translation service wrote says so, since nobody has read it.
	const machine = (field: string): boolean => !!info?.site.auto?.[siteLocale(field)]?.includes(field);
	const origin = $derived(page.url.origin);
	const description = $derived(info ? metaDescription(info, siteText('tagline'), siteText('description')) : '');
	const canonical = $derived(canonicalUrl(origin, slug));
	const ogImage = $derived(info?.site.photos[0] ? `${origin}/api/public/${slug}/photos/${info.site.photos[0].id}` : info?.site.logo ? `${origin}/api/public/${slug}/photos/${info.site.logo}` : '');
	const ldText = $derived(info ? serializeJsonLd(hotelJsonLd(info, { origin, slug, description })) : '');
	const hasAbout = $derived(!!info && (!!siteText('tagline') || !!siteText('description') || !!siteText('policies') || info.site.amenities.length > 0 || info.site.photos.length > 0 || info.reviews.count > 0));

	// The hotel's colour replaces --brand for the whole page, and only on this page.
	$effect(() => {
		const color = info?.site.color;
		if (!color) return;
		const root = document.documentElement;
		root.setAttribute('data-brand-scope', '');
		root.style.setProperty('--brand', color);
		return () => {
			root.removeAttribute('data-brand-scope');
			root.style.removeProperty('--brand');
		};
	});

	$effect(() => {
		document.documentElement.lang = locale;
		document.documentElement.dir = dir;
	});

	const nRooms = $derived(Math.min(4, Math.max(1, Math.floor(+rooms) || 1)));
	const split = $derived(splitGuests(nRooms, +adults || 1, +children || 0));
	const nChildren = $derived(Math.max(0, Math.min(8, Math.floor(+children) || 0)));
	$effect(() => {
		while (ages.length < nChildren) ages.push('5');
		ages.length = nChildren;
	});
	// One age per child, handed to the rooms in order; 5 when the box is empty.
	const roomAges = $derived.by(() => {
		let used = 0;
		return (split ?? []).map((g) => Array.from({ length: g.children }, () => +(ages[used++] || 5)));
	});
	// A tour agency's link carries its channel id; the hotel then names the seller and ignores the promo code.
	const seller = $derived(info?.sellerName ? (page.url.searchParams.get('seller') ?? '') : '');
	const body = (planId: string, typeId: string, offer?: Offer) => ({ seller, promo: seller ? '' : promo.trim(), extras: picked.map((id) => ({ id, quantity: 1 })), rooms: (split ?? []).map((g, i) => ({ roomTypeId: typeId, ratePlanId: planId, from, to, ...g, childAges: roomAges[i], ...(offer ? { offerId: offer.id, picks: picksOf(offer, dishPicks) } : {}) })) });

	// Extras change the total, so the quote is asked again with them.
	async function toggleExtra(id: string) {
		picked = picked.includes(id) ? picked.filter((x) => x !== id) : [...picked, id];
		if (!chosen) return;
		try {
			requoted = await api.post<Quote>(`/api/public/${slug}/quote`, { ...body(chosen.planId, chosen.typeId, chosen.offer), paymentKind: 'hotel' });
		} catch {
			error = t('guest.error.generic');
		}
	}

	async function selectOffer(typeId: string, planId: string, offer: Offer) {
		[dishPicks, answers, consent, picked, error, busy] = [{}, {}, false, [], '', true];
		try {
			requoted = await api.post<Quote>(`/api/public/${slug}/quote`, { ...body(planId, typeId, offer), paymentKind: 'hotel' });
			chosen = { typeId, planId, offer };
			step = 'details';
		} catch (e) {
			error = oops(e);
		} finally {
			busy = false;
		}
	}

	// A request that never reached the hotel keeps what the guest typed and offers Try again.
	function oops(e: unknown): string {
		if (e instanceof TypeError) {
			offline = true;
			return '';
		}
		return e instanceof ApiError ? t(`guest.error.${e.code}`) : t('guest.error.generic');
	}

	async function search(event?: SubmitEvent) {
		event?.preventDefault();
		error = '';
		offline = false;
		lastRoomGone = false;
		searched = false;
		wlDone = false;
		quotes = {};
		picked = [];
		requoted = null;
		chosen = null;
		if (!info || nights < 1) return;
		if (!split) {
			error = t('guest.roomsNeedAdults');
			return;
		}
		busy = true;
		try {
			const entries = await Promise.all(
				// A rate plan with no prices yet is left out, so it cannot hide the plans that can be booked.
				info.ratePlans.map(async (p) => {
					try {
						return [p.id, await api.post<Quote>(`/api/public/${slug}/quote`, { ...body(p.id, p.roomTypeId), paymentKind: 'hotel' })] as const;
					} catch (e) {
						if (!(e instanceof ApiError) || e.code === 'slow_down' || e.code === 'promo_invalid') throw e;
						return null;
					}
				})
			);
			quotes = Object.fromEntries(entries.filter((x) => x !== null));
			searched = true;
		} catch (e) {
			error = oops(e);
		}
		busy = false;
	}

	// A long stay is billed by the month: its card replaces the nightly cards of the same room type.
	const limits = $derived(info?.longStay && info.ratePlans.some((p) => p.monthly) ? info.longStay : undefined);
	const monthlyTypes = $derived(new Set((info?.ratePlans ?? []).filter((p) => quotes[p.id]?.monthly).map((p) => p.roomTypeId)));
	const nightlyOf = (typeId: string) => Math.min(...(info?.ratePlans ?? []).filter((p) => p.roomTypeId === typeId && !p.monthly && quotes[p.id]).map((p) => quotes[p.id].total));
	const tooLong = $derived(!!limits && nights > limits.maxNights);
	const allSoldOut = $derived(searched && !tooLong && !Object.values(quotes).some((q) => !q.soldOut));

	async function joinWaitlist(event: SubmitEvent) {
		event.preventDefault();
		error = '';
		busy = true;
		try {
			await api.post(`/api/public/${slug}/waitlist`, { name: wlName, email: wlEmail, arrive: from, depart: to, adults: +adults || 1, locale });
			wlDone = true;
		} catch (e) {
			error = oops(e);
		}
		busy = false;
	}

	onMount(captureAttribution);

	// One key per page, so a double click or a retry finds the booking already made.
	let bookingKey = crypto.randomUUID();

	async function book(event?: SubmitEvent) {
		event?.preventDefault();
		if (!chosen) return;
		error = '';
		offline = false;
		busy = true;
		try {
			made = await api.post<Made>(`/api/public/${slug}/bookings`, {
				guest: { name, email, phone, locale },
				paymentKind: current?.monthly ? 'bank_transfer' : kind,
				key: bookingKey,
				attribution: captureAttribution(),
				...body(chosen.planId, chosen.typeId, chosen.offer),
				...(chosen.offer && Object.keys(answers).length ? { diet: Object.entries(answers).map(([person, allergens]) => ({ person: +person, allergens })), consent, consentText: `${t('guest.offer.consent')} ${t('guest.offer.consentNote')}`, consentLang: locale } : {})
			});
			keepStay(made.code, { from, to, adults, children, rooms });
			kept = true;
			if (made.checkoutUrl) {
				window.location.href = made.checkoutUrl;
				return;
			}
			step = 'done';
		} catch (e) {
			if (e instanceof TypeError) {
				offline = true;
				busy = false;
				return;
			}
			const code = e instanceof ApiError && e.code ? e.code : 'generic';
			error = t(`guest.error.${code}`) === `guest.error.${code}` ? t('guest.error.generic') : t(`guest.error.${code}`);
			if (code === 'sold_out' || code === 'offer_gone' || code === 'dish_sold_out') {
				const message = error;
				step = 'room';
				await search();
				error = message;
				lastRoomGone = code === 'sold_out';
			}
		}
		busy = false;
	}

	const checkAgain = async () => {
		try {
			made = await api.get<Made>(`/api/public/${slug}/bookings/${made?.code}`);
		} catch (e) {
			error = oops(e);
		}
	};
	const retry = () => (step === 'details' ? book() : search());

	function nextDates() {
		const later = (d: string) => new Date(Date.parse(d) + 86400000).toISOString().slice(0, 10);
		from = later(from);
		to = later(to);
		return search();
	}

	// A new booking needs a new key, or the server would answer with the old one.
	async function copyValue(text: string) {
		try {
			await navigator.clipboard.writeText(text);
			copied = true;
			setTimeout(() => (copied = false), 3000);
		} catch {
			/* the value is on the screen to copy by hand */
		}
	}

	async function sendElsewhere(event: SubmitEvent) {
		event.preventDefault();
		busy = true;
		error = '';
		try {
			await api.post(`/api/public/${slug}/bookings/${made?.code}/email`, { email, newEmail: otherEmail.trim() });
			sentTo = otherEmail.trim();
			moreEmail = false;
		} catch (e) {
			error = oops(e);
		}
		busy = false;
	}

	// A failed card payment opens a new payment page for the same booking. If the hotel has let it go meanwhile, the status says so.
	async function tryAgain() {
		busy = true;
		error = '';
		try {
			window.location.href = (await api.post<{ checkoutUrl: string }>(`/api/public/${slug}/bookings/${made?.code}/retry-card`, {})).checkoutUrl;
		} catch (e) {
			if (e instanceof ApiError && e.code === 'not_failed') await checkAgain();
			else error = oops(e);
			busy = false;
		}
	}

	function bookAgain() {
		sentTo = '';
		moreEmail = false;
		bookingKey = crypto.randomUUID();
		made = null;
		step = 'room';
		quotes = {};
		searched = false;
		chosen = null;
		picked = [];
		requoted = null;
		error = '';
	}

	async function copy() {
		try {
			await navigator.clipboard.writeText(made?.code ?? '');
			copied = true;
			setTimeout(() => (copied = false), 3000);
		} catch {
			/* the code is on the screen to copy by hand */
		}
	}

	function pick(l: string) {
		locale = l;
		try {
			localStorage.setItem('guest-locale', l);
		} catch {
			/* the choice lasts until the page closes */
		}
	}
</script>

<svelte:head>
	<title>{info?.name ?? 'Book'}</title>
	{#if info}
		<meta name="description" content={description} />
		<link rel="canonical" href={canonical} />
		<meta name="robots" content="index,follow,max-image-preview:large" />
		<meta property="og:type" content="website" />
		<meta property="og:title" content={info.name} />
		<meta property="og:description" content={description} />
		<meta property="og:url" content={canonical} />
		{#if ogImage}<meta property="og:image" content={ogImage} />{/if}
		<meta name="twitter:card" content={ogImage ? 'summary_large_image' : 'summary'} />
		{@html '<script type="application/ld+json">' + ldText + '</' + 'script>'}
	{/if}
</svelte:head>

{#if missing}
	<main class="page"><p>{translate('en', 'guest.empty')}</p></main>
{:else if info}
	<a class="skip" href="#main">{t('guest.skip')}</a>
		<header class="top">
		<h1>{#if info.site.logo}<img class="logo" src={`/api/public/${slug}/photos/${info.site.logo}`} alt="" />{/if}{info.name}</h1>
		<Button variant="quiet" href={`/book/${slug}/manage`}>{t('guest.manage')}</Button>
		{#if offered().length > 1}
			<label class="lang">
				<span class="visually-hidden">{t('guest.language')}</span>
				<select value={locale} onchange={(e) => pick(e.currentTarget.value)}>
					{#each offered() as l (l.code)}<option value={l.code} lang={l.code}>{l.name}</option>{/each}
				</select>
			</label>
		{/if}
	</header>

	<nav class="progress" aria-label={t('guest.stepOf', { n: steps.indexOf(step) + 1, total: steps.length })}>
		{#each steps as s, i (s)}
			<span class:active={s === step} class:past={i < steps.indexOf(step)} aria-current={s === step ? 'step' : undefined}>{i + 1}. {t(`guest.step.${s}`)}</span>
		{/each}
	</nav>

	<main id="main" class="page">
			{#if offline}
				<div class="card stack" role="status">
					<p>{t('guest.offline')}</p>
					<div class="row"><Button variant="secondary" onclick={retry}>{t('guest.tryAgain')}</Button></div>
				</div>
			{/if}
		{#if step === 'room'}
			{#if hasAbout}
				<section class="about stack" aria-label={t('guest.about')}>
					{#if siteText('tagline')}<p class="lead">{siteText('tagline')}</p>{#if machine('tagline')}<p class="muted">{t('guest.machine')}</p>{/if}{/if}
					{#if siteText('description')}
						<h2>{t('guest.about')}</h2>
						<p class="text">{siteText('description')}</p>
						{#if machine('description')}<p class="muted">{t('guest.machine')}</p>{/if}
					{/if}
					{#if info.site.photos.length}
						<ul class="gallery" aria-label={t('guest.photos')}>
							{#each info.site.photos as ph, n (ph.id)}
								<li><figure><button type="button" class="thumb" aria-label={t('guest.openPhoto', { n: n + 1 })} onclick={() => (viewing = n)}><img src={`/api/public/${slug}/photos/${ph.id}`} alt="" loading="lazy" /></button>{#if ph.caption}<figcaption class="muted">{ph.caption}</figcaption>{/if}</figure></li>
							{/each}
						</ul>
						{#if viewing !== null}<PhotoViewer photos={info.site.photos.map((p) => ({ src: `/api/public/${slug}/photos/${p.id}`, caption: p.caption }))} start={viewing} {t} onclose={() => (viewing = null)} />{/if}
					{/if}
					{#if info.site.amenities.length}
						<h3>{t('guest.amenities')}</h3>
						<ul class="amenities">
							{#each info.site.amenities as a (a)}<li>{t(`amenity.${a}`)}</li>{/each}
						</ul>
					{/if}
					{#if info.reviews.count > 0}
						<h3>{t('guest.reviews')}</h3>
						<p><strong>{t('guest.reviewRating', { rating: info.reviews.average })}</strong> · {t('guest.reviewsCount', { count: info.reviews.count })}</p>
						<ul class="reviews">
							{#each info.reviews.recent as r (r.createdAt + r.name)}
								<li>
									<strong>{r.name}</strong> <span class="muted">{t('guest.reviewRating', { rating: r.rating })}</span>
									{#if r.comment}<p class="text">{r.comment}</p>{/if}
									{#if r.reply}<p class="text muted">{r.reply}</p>{/if}
								</li>
							{/each}
						</ul>
					{/if}
					{#if siteText('policies')}
						<h3>{t('guest.policies')}</h3>
						<p class="text">{siteText('policies')}</p>
						{#if machine('policies')}<p class="muted">{t('guest.machine')}</p>{/if}
					{/if}
				</section>
			{/if}
			{#if seller}<p class="seller"><strong>{t('guest.sellerPrice', { name: info.sellerName })}</strong> <span class="muted">{t('guest.sellerNote')}</span></p>{/if}
			<form class="search" onsubmit={search}>
				<Field label={t('guest.arrival')} type="date" bind:value={from} />
				<Field label={t('guest.departure')} type="date" bind:value={to} />
				<Field label={t('guest.adults')} inputmode="numeric" bind:value={adults} />
				<Field label={t('guest.children')} inputmode="numeric" bind:value={children} />
				{#each ages as _, i (i)}<Field label={t('guest.childAge', { n: i + 1 })} inputmode="numeric" bind:value={ages[i]} />{/each}
				<Field label={t('guest.rooms')} inputmode="numeric" bind:value={rooms} />
				{#if !seller}<Field label={t('guest.promo')} bind:value={promo} />{/if}
				<Button type="submit" disabled={busy || nights < 1}>{t('guest.search')}</Button>
			</form>
			{#if error}<p class="error" role="alert">{error}</p>{/if}
			{#if searched && limits}
				{#if tooLong}<p role="status">{t('monthly.tooLong', { count: limits.maxNights })} {[info.legal.phone, info.legal.email].filter(Boolean).join(' · ')}</p>
				{:else if nights < limits.minNights}<p class="muted">{t('monthly.short', { count: limits.minNights })}</p>
				{:else if nRooms > 1}<p role="status">{t('monthly.oneRoom')}</p>{/if}
			{/if}
			{#if info.roomTypes.length === 0}<p class="muted">{t('guest.empty')}</p>{/if}
			{#if lastRoomGone || allSoldOut}<div class="row"><Button variant="secondary" onclick={nextDates}>{t('guest.nextDates')}</Button></div>{/if}
				{#if allSoldOut}
				<section class="about stack" aria-label={t('guest.waitlist.title')}>
					<h2>{t('guest.waitlist.title')}</h2>
					{#if wlDone}
						<p role="status">{t('guest.waitlist.done')}</p>
					{:else}
						<form class="stack" onsubmit={joinWaitlist}>
							<Field label={t('guest.name')} bind:value={wlName} />
							<Field label={t('guest.email')} type="email" bind:value={wlEmail} />
							<Button type="submit" disabled={busy}>{t('guest.waitlist.join')}</Button>
						</form>
					{/if}
				</section>
			{/if}
			<ul class="rooms">
				{#each info.ratePlans as p (p.id)}
					{@const rt = info.roomTypes.find((x) => x.id === p.roomTypeId)}
					{@const q = quotes[p.id]}
					{#if rt && q && (q.monthly || !monthlyTypes.has(rt.id))}
						<li class="card">
							<div>
								<h2>{rt.name} <span class="muted">{p.name}</span></h2>
								<p class="muted">{t('guest.upTo', { count: rt.maxGuests })} · {t('guest.nights', { count: nights })}{#if q.rooms > 0 && !q.soldOut} · {t('guest.free', { free: q.free, total: q.rooms })}{/if}</p>
								<p class="muted">{[rt.sizeM2 > 0 ? t('guest.size', { count: rt.sizeM2 }) : '', rt.beds, ...rt.amenities].filter(Boolean).join(' · ')}</p>
								{#if q.monthly}
									<p class="muted">{t(`monthly.cancel.${q.monthly.lateCancelCost}`, { count: q.monthly.freeCancelDays })}</p>
								{:else}
									<p class="muted">{t(cancellationTerms(p).key, cancellationTerms(p).params)}</p>
								{/if}
							</div>
							<div class="buy">
								{#if q.monthly}
									{@const m = q.monthly}
									<p><strong>{m.model === 'all_in' ? t('monthly.forNights', { amount: money(m.stayCost), count: nights }) : t('monthly.fromMonth', { amount: money(m.rent + m.extras.reduce((sum, x) => sum + x.price, 0)) })}</strong> <span class="muted">{t('guest.withTaxes')}</span></p>
									{#if m.model === 'all_in' && nightlyOf(rt.id) > m.stayCost && nightlyOf(rt.id) < Infinity}<p class="muted">{t('monthly.saving', { saving: money(nightlyOf(rt.id) - m.stayCost), count: nights, amount: money(nightlyOf(rt.id)) })}</p>{/if}
									<p>{t('monthly.todayLine', { amount: money(m.today), deposit: money(m.deposit) })}</p>
								{:else}
									<p><strong>{money(q.total)}</strong> <span class="muted">{t('guest.withTaxes')}</span></p>
								{/if}
							{#if info.directSaving > 0 && !q.monthly}<p class="muted">{t('guest.directSaving', { percent: info.directSaving })}</p>{/if}
								{#if q.soldOut}
									<p class="muted">{t('guest.soldOut')}</p>
								{:else}
									<Button
											variant={q.monthly ? 'secondary' : 'primary'}
										onclick={() => {
											picked = [];
											requoted = null;
											chosen = { typeId: rt.id, planId: p.id };
											step = 'details';
										}}>{t('guest.select')}</Button
									>
								{/if}
							</div>
						</li>
					{#each q.offers ?? [] as offer (offer.id)}
						<li class="card">
							<div>
								<h2>{offer.name}</h2>
								<p class="muted">{rt.name}, {p.name}</p>
								{#if offer.description}<p>{offer.description}</p>{/if}
								<ul class="meals">
									{#each offer.meals as m (m.packageId + m.date)}
										<li>
											{mealWhen(m, locale, t)}
											{#each [...m.dishes, ...m.choices.flatMap((c) => c.dishes)] as d (d.id)}<br /><span class="muted">{d.name}: {allergenLine(d, locale, t)}</span>{/each}
											{#each m.items as item (item)}<br /><span class="muted">{item}: {t('guest.offer.itemUnrecorded')}</span>{/each}
										</li>
									{/each}
								</ul>
								<p class="muted">{t(cancellationTerms(p).key, cancellationTerms(p).params)}</p>
							</div>
							<div class="buy">
								<p><strong>{money(offer.total)}</strong> <span class="muted">{t('guest.withTaxes')}</span></p>
								<Button disabled={busy} onclick={() => selectOffer(rt.id, p.id, offer)}>{t('guest.offer.select', { name: offer.name })}</Button>
							</div>
						</li>
					{/each}
					{/if}
				{/each}
			</ul>
		{:else if step === 'details' && current}
			<div class="row"><Button variant="quiet" onclick={() => (step = 'room')}>{t('guest.back')}</Button></div>
			{#if holdEnded}
				<div class="card stack" role="alert"><p>{t('guest.holdEnded')}</p><div><Button onclick={() => { step = 'room'; search(); }}>{t('guest.holdAgain')}</Button></div></div>
			{:else}
				<p class="muted">{t('guest.holdLine')}</p>
			{/if}
			<div class="split" class:monthly={current.monthly}>
				<form id="guest-form" class="stack" onsubmit={book}>
					<Field label={t('guest.name')} autocomplete="name" bind:value={name} />
					<Field label={t('guest.email')} type="email" autocomplete="email" bind:value={email} />
					<Field label={t('guest.phone')} type="tel" autocomplete="tel" bind:value={phone} />
					{#if chosen?.offer}
						<OfferChoices offer={chosen.offer} persons={(split?.[0]?.adults ?? 1) + (split?.[0]?.children ?? 0)} {locale} {t} bind:picked={dishPicks} bind:answers bind:consent />
						<p class="total"><span>{t('guest.total')} <span class="muted">{t('guest.withTaxes')}</span></span><strong>{money(current.total)}</strong></p>
						{#if terms}<p class="muted">{t(terms.key, terms.params)}</p>{/if}
					{/if}
					{#if info?.extras.length && !current.monthly}
						<fieldset class="pay">
							<legend>{t('guest.extras')}</legend>
							{#each info.extras as x (x.id)}
								<label class="choice">
									<input type="checkbox" checked={picked.includes(x.id)} onchange={() => toggleExtra(x.id)} />
									<span><strong>{x.name}</strong><br /><span class="muted">{money(x.price)} {t(`guest.extra.${x.unit}`)}</span></span>
								</label>
							{/each}
						</fieldset>
					{/if}
					{#if !current.monthly}
					<fieldset class="pay">
						<legend>{t('guest.payHow')}</legend>
						{#each info.payments as k (k)}
							<label class="choice">
								<input type="radio" name="kind" value={k} bind:group={kind} />
								<span><strong>{t(`guest.pay.${k}`)}</strong><br /><span class="muted">{t(`guest.pay.${k}Note`)}</span></span>
							</label>
						{/each}
					</fieldset>
					{/if}
					{#if error}<p class="error" role="alert">{error}</p>{/if}
					<div class="submit">
						<Button type="submit" disabled={busy || !name.trim() || !email.trim() || needsConsent || (!kind && !current.monthly)}>{current.monthly ? t('monthly.confirm') : kind === 'card' ? t('guest.payNow') : t('guest.confirm')}</Button>
					</div>
				</form>
				<aside class="card summary" aria-label={t('guest.yourStay')}>
					<h2>{t('guest.yourStay')}</h2>
					<p>{nRooms > 1 ? `${nRooms} × ` : ''}{typeName} · {from} → {to} · {t('guest.nights', { count: nights })}</p>
					{#if current.monthly}
						<MonthlyLedger monthly={current.monthly} {locale} {money} {t} />
					{:else}
						<ul class="plain">
						{#each current.lines as l, i (i)}<li><span>{l.description}</span><span>{money(l.amount)}</span></li>{/each}
					</ul>
					<p class="total"><span>{t('guest.total')}</span><strong>{money(current.total)}</strong></p>
					{#if info?.legal.vatPercent && !chosen?.offer}{@const vat = vatForStay(current.total, from, to, info.legal.vatPercent, info.legal.vatPeriods)}<p class="muted">{vat.rates.length === 1 ? t('guest.vat', { rate: vat.rates[0], amount: money(vat.amount) }) : t('guest.vatMixed', { rates: vat.rates.map((r) => r + '%').join(' / '), amount: money(vat.amount) })}</p>{/if}
					{/if}
				</aside>
			</div>
			{#if current.monthly}
				{@const m = current.monthly}
				<div class="bar">
					<details>
						<summary>{t('monthly.bar', { amount: money(m.today), deposit: money(m.deposit) })}</summary>
						<p>{t('monthly.today', { amount: money(m.today) })}</p>
						<p>{t('monthly.later', { amount: money(m.stayCost - m.periods[0].amount) })}</p>
						<p>{t('monthly.stayCost', { amount: money(m.stayCost) })}</p>
					</details>
					<Button type="submit" form="guest-form" disabled={busy || !name.trim() || !email.trim()}>{t('monthly.confirm')}</Button>
				</div>
			{/if}
		{:else if step === 'done' && made}
			<section class="card stack">
				<h2>{t('guest.done.title', { state: t(`guest.done.${made.status}`) })}</h2>
				<p>{t('guest.done.code')}: <strong>{made.code}</strong></p>
				<div class="row">
					<Button variant="secondary" onclick={copy}>{t('guest.copy')}</Button>
					<span role="status">{#if copied}{t('guest.copied')}{/if}</span>
				</div>
				{#if email && made.status !== 'cancelled'}
					<p class="muted">{t('guest.done.sent', { email })}</p>
					{#if sentTo}<p role="status">{t('guest.done.emailSent', { email: sentTo })}</p>{/if}
					{#if moreEmail}
						<form class="row" onsubmit={sendElsewhere}>
							<Field label={t('guest.done.newEmail')} type="email" bind:value={otherEmail} />
							<Button type="submit" disabled={busy || !otherEmail.trim()}>{t('guest.done.sendEmail')}</Button>
						</form>
					{:else}
						<div><Button variant="quiet" onclick={() => (moreEmail = true)}>{t('guest.done.changeEmail')}</Button></div>
					{/if}
				{/if}
				{#if made.status === 'cancelled'}
					<p>{t('guest.done.released')}</p>
					{#if kept}<p>{t('guest.done.kept', { from, to })} {t('guest.nights', { count: nights })} · {t('guest.stay.guests', { adults: +adults || 1, children: +children || 0 })}</p>{/if}
					<div class="row"><Button onclick={bookAgain}>{t('guest.done.again')}</Button></div>
				{/if}
				{#if made.card === 'pending'}
					<p role="status">{t('guest.done.cardPending')}</p>
					<div class="row"><Button variant="secondary" onclick={checkAgain}>{t('guest.done.checkAgain')}</Button></div>
				{:else if made.card === 'failed'}
					<div class="card stack" role="alert"><p>{t('guest.done.cardFailed')}</p><div class="row"><Button onclick={tryAgain} disabled={busy}>{t('guest.done.retry')}</Button><Button variant="secondary" onclick={bookAgain}>{t('guest.done.again')}</Button></div></div>
				{/if}
				{#if made.monthly}
					<p><strong>{t('monthly.send', { amount: money(made.monthly.today), time: new Date(made.monthly.payBy ?? '').toLocaleString(locale) })}</strong></p>
					<MonthlyLedger monthly={made.monthly} {locale} {money} {t} />
				{:else if made.total !== undefined}<p><strong>{money(made.total)}</strong></p>{/if}
				{#if made.holdUntil && !made.monthly}<p class="muted">{t('guest.done.holdUntil', { time: new Date(made.holdUntil).toLocaleString(locale) })}</p>{/if}
				{#if made.status !== 'cancelled'}
				<section class="stack" aria-label={t('guest.stay.title')}>
					<h3>{t('guest.stay.title')}</h3>
					<p><strong>{typeName}</strong></p>
					<p>{from} → {to}</p>
					<p class="muted">{t('guest.stay.guests', { adults: +adults || 1, children: +children || 0 })}</p>
				</section>
				<section class="stack" aria-label={t('guest.checkin.title')}>
					<h3>{t('guest.checkin.title')}</h3>
					{#if info.address}<p>{info.address}</p>{/if}
					{#if info.checkIn}<p>{t('guest.checkin.time', { time: info.checkIn })}</p>{/if}
					<p class="muted">{t('guest.checkin.code')}</p>
				</section>
			{/if}
			{#if made.bankDetails}
					<p>{t('guest.done.bank')}</p>
					<ul class="plain">
						{#each [...bankFields(made.bankDetails), { label: t('guest.done.reference'), value: made.monthly?.reference ?? made.code }] as f}
							<li class="row">
								{#if f.label}<span class="muted">{f.label}</span>{/if}
								<span>{f.value}</span>
								{#if f.label}<Button variant="quiet" onclick={() => copyValue(f.value)}><span aria-hidden="true">{t('guest.copy')}</span><span class="visually-hidden">{t('guest.copyField', { field: f.label })}</span></Button>{/if}
							</li>
						{/each}
					</ul>
				{/if}
			</section>
		{/if}
	</main>
	<GuestFooter legal={info.legal} {slug} {t} />
{/if}

<style>
	.bar {
		display: none;
	}
	@media (max-width: 640px) {
		.monthly aside {
			order: -1;
		}
		.monthly .submit {
			display: none;
		}
		.bar {
			display: flex;
			flex-wrap: wrap;
			align-items: center;
			justify-content: space-between;
			gap: var(--gap-related);
			position: sticky;
			inset-block-end: 0;
			padding: var(--space-3);
			background: var(--color-surface);
			border-block-start: var(--border-width) solid var(--color-border);
		}
		.bar summary {
			min-block-size: var(--control-height);
		}
	}
	.skip {
		position: absolute;
		inset-inline-start: var(--space-2);
		inset-block-start: -100px;
		padding: var(--space-2) var(--space-4);
		background: var(--color-surface);
	}
	.skip:focus {
		inset-block-start: var(--space-2);
	}
	.row {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: var(--gap-related);
	}
	.logo {
		block-size: var(--space-8);
		inline-size: auto;
		vertical-align: middle;
		margin-inline-end: var(--space-2);
	}
	.about {
		margin-block-end: var(--space-6);
	}
	.about h2,
	.about h3 {
		margin: 0;
		font: var(--font-heading);
	}
	.lead {
		margin: 0;
		font: var(--font-heading);
		color: var(--color-text-muted);
	}
	.text {
		margin: 0;
		white-space: pre-line;
	}
	.gallery {
		list-style: none;
		margin: 0;
		padding: 0;
		display: grid;
		grid-template-columns: repeat(auto-fit, minmax(var(--card-min), 1fr));
		gap: var(--gap-related);
	}
	.gallery figure {
		margin: 0;
		display: flex;
		flex-direction: column;
		gap: var(--space-1);
	}
	.thumb {
		all: unset;
		cursor: pointer;
		border-radius: var(--radius-md);
	}
	.thumb:focus-visible {
		outline: var(--border-width-strong) solid var(--color-focus);
		outline-offset: var(--space-1);
	}
	.gallery img {
		display: block;
		inline-size: 100%;
		aspect-ratio: 3 / 2;
		object-fit: cover;
		border-radius: var(--radius-md);
	}
	.reviews {
		list-style: none;
		margin: 0;
		padding: 0;
		display: flex;
		flex-direction: column;
		gap: var(--space-3);
	}
	.amenities {
		list-style: none;
		margin: 0;
		padding: 0;
		display: flex;
		flex-wrap: wrap;
		gap: var(--space-2);
	}
	.amenities li {
		padding: var(--space-1) var(--space-3);
		border: var(--border-width) solid var(--color-border);
		border-radius: var(--radius-full);
	}
	.top {
		display: flex;
		justify-content: space-between;
		align-items: center;
		gap: var(--gap-related);
		/* The header lines up with the page column below it on a wide screen. */
		padding: var(--space-4) max(var(--space-4), calc((100% - var(--page-width)) / 2 + var(--space-4)));
		border-block-end: var(--border-width) solid var(--color-border);
		background: var(--color-surface);
	}
	h1,
	h2 {
		margin: 0;
		font: var(--font-heading);
	}
	.progress {
		display: flex;
		gap: var(--space-4);
		padding: var(--space-3) max(var(--space-4), calc((100% - var(--page-width)) / 2 + var(--space-4)));
		font: var(--font-body);
		color: var(--color-text-muted);
	}
	.progress .active {
		color: var(--color-text);
		font-weight: var(--font-weight-semibold);
	}
	.page {
		max-inline-size: var(--page-width);
		margin-inline: auto;
		padding: var(--space-4);
		display: flex;
		flex-direction: column;
		gap: var(--space-4);
		font: var(--font-body);
	}
	.search {
		display: grid;
		grid-template-columns: repeat(auto-fit, minmax(var(--field-min), 1fr));
		align-items: end;
		gap: var(--gap-related);
	}
	.meals {
		margin: 0;
		padding: 0;
		list-style: none;
	}
	.rooms,
	.plain {
		list-style: none;
		margin: 0;
		padding: 0;
		display: flex;
		flex-direction: column;
		gap: var(--gap-related);
	}
	.card {
		display: flex;
		flex-wrap: wrap;
		justify-content: space-between;
		gap: var(--space-4);
		padding: var(--space-4);
		border: var(--border-width) solid var(--color-border);
		border-radius: var(--radius-md);
		background: var(--color-surface);
	}
	.buy {
		display: flex;
		flex-direction: column;
		align-items: flex-end;
		gap: var(--gap-related);
	}
	.split {
		display: grid;
		grid-template-columns: repeat(auto-fit, minmax(var(--card-min), 1fr));
		gap: var(--space-6);
		align-items: start;
	}
	.stack {
		display: flex;
		flex-direction: column;
		gap: var(--space-4);
	}
	.summary {
		flex-direction: column;
	}
	.plain li,
	.total {
		display: flex;
		justify-content: space-between;
		gap: var(--space-4);
		margin: 0;
	}
	.pay {
		border: 0;
		margin: 0;
		padding: 0;
		display: flex;
		flex-direction: column;
		gap: var(--gap-related);
	}
	.choice {
		display: flex;
		gap: var(--gap-related);
		align-items: flex-start;
		padding: var(--space-3);
		border: var(--border-width) solid var(--color-border);
		border-radius: var(--radius-md);
	}
	.muted {
		color: var(--color-text-muted);
	}
	.error {
		margin: 0;
		color: var(--palette-danger-fg);
	}
	pre {
		margin: 0;
		white-space: pre-wrap;
		font: var(--font-body);
	}
	select {
		min-block-size: var(--control-height);
		font: var(--font-body);
	}
</style>
