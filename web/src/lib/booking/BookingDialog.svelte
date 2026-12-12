<script lang="ts">
	import { onMount, untrack } from 'svelte';
	import { api, ApiError, errorText } from '#lib/api.ts';
	import { t } from '#lib/i18n.ts';
	import Button from '#lib/ui/Button.svelte';
	import FormGrid from '#lib/ui/FormGrid.svelte';
	import PanelSection from '#lib/ui/PanelSection.svelte';
	import SidePanel from '#lib/ui/SidePanel.svelte';
	import Field from '#lib/ui/Field.svelte';
	import { toasts } from '#lib/ui/toast.svelte.ts';
	import { session } from '#lib/session.svelte.ts';
	import { addDays, daysBetween } from './dates.ts';
	import { tooManyGuests } from './capacity.ts';
	import { emailLooksWrong } from './emailCheck.ts';
	import { createStay } from './walkin.ts';
	import { formatMoney } from './money.ts';
	import RoomLine from './RoomLine.svelte';
	import type { BookingLine, RatePlan, RoomType } from './types.ts';
	import Choice from '#lib/ui/Choice.svelte';
	import DietFields from '#lib/meals/DietFields.svelte';
	import { dietAnswer, dietDraft, dietUnfinished, type DietDraft } from '#lib/meals/diet.ts';
	import { allergenLabel, type Dish, type Offer, type Package } from '#lib/meals/dishes.ts';

	// `to`, `roomId` and `roomTypeId` come from nights dragged across a room's row on the calendar.
	type Props = { open: boolean; from: string; to?: string; roomId?: string; roomTypeId?: string; roomNumber?: string; groupName?: string; guest?: { name: string; email?: string; phone?: string }; onsaved: (reservationId: string) => void };
	let { open = $bindable(false), from, to = '', roomId = '', roomTypeId = '', roomNumber = '', groupName = '', guest, onsaved }: Props = $props();

	const MAX_ROOMS = 10;
	const blank = (roomType = ''): BookingLine => ({ from: '', to: '', roomType, ratePlan: '', adults: '2', children: '0', quote: null, error: '' });

	let types = $state<RoomType[]>([]);
	let plans = $state<RatePlan[]>([]);
	let arrival = $state('');
	let departure = $state('');
	let lines = $state<BookingLine[]>([blank()]);
	let name = $state('');
	let email = $state('');
	let phone = $state('');
	let message = $state('');
	let saving = $state(false);
	type Known = { id: string; name: string; email?: string; phone?: string; stays?: number };
	let known = $state<Known | null>(null);
	// someone who stayed before is offered by name, phone or email, so they are not typed twice
	let asked = 0;
	$effect(() => {
		const term = [email, phone, name].map((v) => v.trim()).find((v) => v.length >= 3);
		const mine = ++asked;
		known = null;
		if (!open || !term) return;
		const timer = setTimeout(async () => {
			const list = await api.get<Known[]>(`/api/guests?q=${encodeURIComponent(term)}`).catch(() => []);
			if (mine === asked) known = list.find((g) => g.stays) ?? null;
		}, 250);
		return () => clearTimeout(timer);
	});
	const offered = $derived(known && (known.name !== name || (known.email ?? '') !== email || (known.phone ?? '') !== phone) ? known : null);
	function useKnown(g: Known) {
		name = g.name;
		email = g.email ?? '';
		phone = g.phone ?? '';
	}

	// An offer inside the notice of its occasion is sold with a reason.
	let late = $state(false);
	let lateReason = $state('');
	// Room offers are sold at the desk only. A hotel without meals simply gets no offers.
	let offers = $state<Offer[]>([]);
	let packages = $state<Package[]>([]);
	let dishes = $state<Dish[]>([]);
	let allergens = $state<string[]>([]);
	let diet = $state<DietDraft[]>([]);

	onMount(async () => {
		void Promise.all([
			api.get<{ offers: Offer[] }>('/api/meals/offers'),
			api.get<Package[]>('/api/meals/packages'),
			api.get<{ dishes: Dish[]; allergens: string[] }>('/api/meals/dishes')
		])
			.then(([o, p, d]) => ([offers, packages, dishes, allergens] = [o.offers ?? [], p, d.dishes ?? [], d.allergens ?? []]))
			.catch(() => {});
		[types, plans] = await Promise.all([api.get<RoomType[]>('/api/room-types'), api.get<RatePlan[]>('/api/rate-plans')]).catch(() => [[], []] as [RoomType[], RatePlan[]]);
	});

	// Each time the dialog opens it starts from the nights the person picked.
	$effect(() => {
		if (open) {
			arrival = from;
			departure = to || addDays(from, 1);
			lines = [blank(roomTypeId)];
			name = guest?.name ?? '';
			email = guest?.email ?? '';
			phone = guest?.phone ?? '';
			message = lateReason = '';
			late = false;
		}
	});

	const stayOf = (l: BookingLine) => {
		const from = l.from || arrival;
		return { from, nights: daysBetween(from, l.to || departure), guests: +l.adults + +l.children };
	};
	const planOf = (l: BookingLine, o: Offer) => plans.find((p) => p.roomTypeId === l.roomType && o.ratePlanIds.includes(p.id));
	const offersFor = (l: BookingLine) => {
		const { from, nights } = stayOf(l);
		return offers.filter((o) => o.onSale && planOf(l, o) && nights >= o.minNights && (!o.saleFrom || o.saleFrom <= from) && (!o.saleTo || o.saleTo >= from));
	};
	const offerOf = (l: BookingLine) => offersFor(l).find((o) => o.id === l.offerId);
	const added = (l: BookingLine, o: Offer) => o.addedPrice * (o.priceModel === 'person_night' ? stayOf(l).guests * stayOf(l).nights : 1);
	const lineTotal = (l: BookingLine) => {
		const o = offerOf(l);
		return (l.quote?.total ?? 0) + (o ? added(l, o) : 0);
	};

	function chooseOffer(l: BookingLine, id: string) {
		l.offerId = id;
		const o = offerOf(l);
		if (o) l.ratePlan = planOf(l, o)!.id;
	}

	const partsOf = (id: string) => packages.find((p) => p.id === id)?.parts ?? [];
	const contains = (id: string) => {
		const d = dishes.find((x) => x.id === id);
		if (!d) return '';
		if (!d.allergensRecorded) return t('booking.offer.unrecorded', { dish: d.name });
		return d.allergens.length ? t('booking.offer.contains', { dish: d.name, list: d.allergens.map(allergenLabel).join(', ') }) : '';
	};

	// One answer for each guest, asked only when an offer is being sold.
	const selling = $derived(lines.some((l) => offerOf(l)));
	const guestCount = $derived(lines.reduce((sum, l) => sum + (+l.adults + +l.children || 0), 0));
	$effect(() => {
		const count = guestCount;
		const list = allergens;
		untrack(() => {
			diet = Array.from({ length: count }, (_, i) => {
				const fresh = dietDraft({ person: i + 1, status: 'not_asked', allergens: [] }, list);
				return { ...fresh, status: diet[i]?.status ?? fresh.status, picked: { ...fresh.picked, ...diet[i]?.picked } };
			});
		});
	});

	const crowded = $derived(lines.map((l) => tooManyGuests(l, types)).find(Boolean));
	const allAvailable = $derived(lines.length > 0 && lines.every((l) => l.quote?.available));
	const nightsText = (n: number) => (n === 1 ? '1 night' : `${n} nights`);

	const save = (event: SubmitEvent) => (event.preventDefault(), create(false));

	// "Book and check in" is for a guest at the desk now: book, give a ready room, check in (docs/journeys.md F5).
	let emailTouched = $state(false);
	const emailError = $derived(emailTouched && emailLooksWrong(email) ? t('booking.emailWrong') : '');
	async function create(checkIn: boolean) {
		if (emailLooksWrong(email)) return void (emailTouched = true);
		saving = true;
		message = '';
		try {
			const body = {
				guest: { name, email, phone },
				rooms: lines.map((l) => ({ roomTypeId: l.roomType, ratePlanId: l.ratePlan, from: l.from || arrival, to: l.to || departure, adults: +l.adults, children: +l.children || 0, ...(offerOf(l) ? { offerId: l.offerId, ...(lateReason ? { lateReason } : {}) } : {}) }))
			};
			// A room picked on the calendar is used as it is; otherwise the first room that is free and ready.
			const res = await createStay(api, body, checkIn && !roomId);
			const asked = selling ? diet.map(dietAnswer).filter((d) => d.status !== 'not_asked') : [];
			// The booking already exists, so a failure here is only reported.
			if (asked.length) await api.put(`/api/reservations/${res.id}/diet`, { people: asked }).catch((e) => toasts.show(errorText(e)));
			if (roomId) {
				// Booked on a room's row: the booking takes that room if it is ready, and says so if it is not.
				await api.post(`/api/reservations/${res.id}/assign`, { roomId }).catch((e) => toasts.show(errorText(e)));
				if (checkIn) await api.post(`/api/reservations/${res.id}/check-in`).catch((e) => toasts.show(errorText(e)));
			}
			open = false;
			if (checkIn) toasts.show(res.noRoom ? t('booking.bookedNoRoom') : t('booking.bookedCheckedIn'));
			onsaved(res.id);
		} catch (e) {
			late ||= e instanceof ApiError && e.code === 'late';
			message = e instanceof ApiError && e.code === 'sold_out' ? t('booking.soldOut') : errorText(e);
		} finally {
			saving = false;
		}
	}
	const canWalkIn = $derived(arrival === session.today && lines.length === 1);
</script>

<SidePanel title={t('booking.new')} bind:open>
	<form id="booking-form" onsubmit={save} novalidate>
		{#if message}<p class="notice danger" role="alert">{message}</p>{/if}
		{#if groupName}<p class="hint">{t('booking.forGroup', { name: groupName })}</p>{/if}
		<PanelSection title={t('booking.sectionStay')}>
			<FormGrid>
				<Field label={t('booking.arrival')} type="date" bind:value={arrival} />
				<Field label={t('booking.departure')} type="date" bind:value={departure} />
			</FormGrid>
		</PanelSection>
		<PanelSection title={t('booking.sectionRooms')}>
			{#if roomNumber}<p class="hint">{t('booking.intoRoom', { number: roomNumber })}</p>{/if}
			{#each lines as line, i (i)}
				<RoomLine bind:line={lines[i]} number={i + 1} {arrival} {departure} {types} {plans} onremove={lines.length > 1 ? () => (lines = lines.filter((_, j) => j !== i)) : undefined} />
			{/each}
			{#if lines.length < MAX_ROOMS}
				<div><Button variant="secondary" icon="plus" onclick={() => (lines = [...lines, blank(lines[lines.length - 1]?.roomType)])}>{t('booking.addRoom')}</Button></div>
			{/if}
		</PanelSection>
		<PanelSection title={t('booking.sectionGuest')}>
			<Field label={t('booking.guestName')} autocomplete="off" bind:value={name} maxlength={200} />
			<FormGrid>
				<Field label={t('booking.email')} type="email" autocomplete="off" bind:value={email} error={emailError} onblur={() => (emailTouched = true)} />
				<Field label={t('booking.phone')} type="tel" autocomplete="off" bind:value={phone} />
			</FormGrid>
			{#if offered}
				<p class="hint" role="status">{offered.stays === 1 ? t('booking.returningOne', { name: offered.name }) : t('booking.returning', { name: offered.name, n: offered.stays ?? 0 })}</p>
				<div><Button variant="secondary" onclick={() => useKnown(offered)}>{t('booking.useDetails')}</Button></div>
			{/if}
		</PanelSection>
		<PanelSection title={t('booking.sectionPrice')}>
			{#each lines as l, i (i)}
				<p class="quote" aria-live="polite">
					{#if lines.length > 1}{t('booking.roomN', { n: i + 1 })}: {/if}
					{#if l.quote}
						{nightsText(l.quote.nights)}, {formatMoney(l.quote.total, l.quote.currency)}. {l.quote.available ? t('booking.available') : tooManyGuests(l, types) ? t('booking.tooMany', tooManyGuests(l, types)!) : t('booking.full')}
					{:else if l.error}
						{l.error}
					{:else}
						{t('booking.pickDates')}
					{/if}
				</p>
				{@const rent = l.quote ? plans.find((p) => p.id === l.ratePlan)?.monthlyRent : undefined}
				{#if rent && l.quote}<p class="notice">{t('booking.longStayTerms', { rent: formatMoney(rent, l.quote.currency) })}</p>{/if}
				{@const options = offersFor(l)}
				{#if l.quote && options.length}
					<Choice
						label={t('booking.offer.price')}
						options={[{ id: '', label: t('booking.offer.roomOnly') }, ...options.map((o) => ({ id: o.id, label: t('booking.offer.option', { name: o.name, amount: formatMoney(added(l, o), l.quote!.currency) }) }))]}
						value={offerOf(l)?.id ?? ''}
						onchange={(id) => chooseOffer(l, id)}
					/>
					{@const offer = offerOf(l)}
					{#if offer}
						{#each offer.items as item, n (n)}
							{@const parts = partsOf(item.packageId)}
							<p>{t(`booking.offer.${item.day}`, { name: packages.find((p) => p.id === item.packageId)?.name ?? '', parts: parts.map((p) => p.name).join(', ') })}</p>
							{#each parts as part, m (m)}{#if part.dishId && contains(part.dishId)}<p class="hint">{contains(part.dishId)}</p>{/if}{/each}
						{/each}
						<p class="quote">{t('booking.offer.total', { name: offer.name, amount: formatMoney(lineTotal(l), l.quote.currency), plan: planOf(l, offer)?.name ?? '' })}</p>
					{/if}
				{/if}
			{/each}
			{#if lines.length > 1 && allAvailable}
				<p class="quote">{t('booking.total', { amount: formatMoney(lines.reduce((a, l) => a + lineTotal(l), 0), lines[0].quote?.currency ?? session.currency) })}</p>
			{/if}
		</PanelSection>
		{#if late && selling}<Field label={t('meals.order.lateReason')} bind:value={lateReason} />{/if}
		{#if selling}
			<PanelSection title={t('meals.diet.title')}><DietFields people={diet} {allergens} /></PanelSection>
		{/if}
	</form>
	{#snippet actions()}
		{#if name.trim() === ''}<small>{t('booking.needName')}</small>{:else if crowded}<small>{t('booking.tooMany', crowded)}</small>{:else if !allAvailable}<small>{t('booking.needRoom')}</small>{/if}
		<!-- Two booking buttons fill the row; the close button at the top already cancels. -->
		{#if !canWalkIn}<Button variant="quiet" onclick={() => (open = false)}>{t('common.cancel')}</Button>{/if}
		<!-- A guest at the desk now is the common case, so then Book and check in is the main button and a plain booking is quieter. -->
		<Button type="submit" form="booking-form" variant={canWalkIn ? 'secondary' : 'primary'} busy={saving} disabled={(selling && dietUnfinished(diet)) || !allAvailable || name.trim() === ''}>{t('booking.create')}</Button>
		{#if canWalkIn}<Button busy={saving} disabled={(selling && dietUnfinished(diet)) || !allAvailable || name.trim() === ''} onclick={() => create(true)}>{t('booking.createAndCheckIn')}</Button>{/if}
	{/snippet}
</SidePanel>

<style>
	#booking-form {
		display: flex;
		flex-direction: column;
		gap: var(--gap-section);
	}
	.quote {
		margin: 0;
		font: var(--font-body-strong);
	}
	p {
		margin: 0;
	}
	.hint {
		color: var(--color-text-muted);
	}
</style>
