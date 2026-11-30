<script lang="ts">
	import { onMount } from 'svelte';
	import { api, ApiError, errorText } from '#lib/api.ts';
	import { t } from '#lib/i18n.ts';
	import Button from '#lib/ui/Button.svelte';
	import FormGrid from '#lib/ui/FormGrid.svelte';
	import PanelSection from '#lib/ui/PanelSection.svelte';
	import SidePanel from '#lib/ui/SidePanel.svelte';
	import Field from '#lib/ui/Field.svelte';
	import { toasts } from '#lib/ui/toast.svelte.ts';
	import { session } from '#lib/session.svelte.ts';
	import { addDays } from './dates.ts';
	import { createStay } from './walkin.ts';
	import { formatMoney } from './money.ts';
	import RoomLine from './RoomLine.svelte';
	import type { BookingLine, RatePlan, RoomType } from './types.ts';

	// `to`, `roomId` and `roomTypeId` come from nights dragged across a room's row on the calendar.
	type Props = { open: boolean; from: string; to?: string; roomId?: string; roomTypeId?: string; roomNumber?: string; guest?: { name: string; email?: string; phone?: string }; onsaved: (reservationId: string) => void };
	let { open = $bindable(false), from, to = '', roomId = '', roomTypeId = '', roomNumber = '', guest, onsaved }: Props = $props();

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

	onMount(async () => {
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
			message = '';
		}
	});

	const allAvailable = $derived(lines.length > 0 && lines.every((l) => l.quote?.available));
	const nightsText = (n: number) => (n === 1 ? '1 night' : `${n} nights`);

	const save = (event: SubmitEvent) => (event.preventDefault(), create(false));

	// "Book and check in" is for a guest at the desk now: book, give a ready room, check in (docs/journeys.md F5).
	async function create(checkIn: boolean) {
		saving = true;
		message = '';
		try {
			const body = {
				guest: { name, email, phone },
				rooms: lines.map((l) => ({ roomTypeId: l.roomType, ratePlanId: l.ratePlan, from: l.from || arrival, to: l.to || departure, adults: +l.adults, children: +l.children || 0 }))
			};
			// A room picked on the calendar is used as it is; otherwise the first room that is free and ready.
			const res = await createStay(api, body, checkIn && !roomId);
			if (roomId) {
				// Booked on a room's row: the booking takes that room if it is ready, and says so if it is not.
				await api.post(`/api/reservations/${res.id}/assign`, { roomId }).catch((e) => toasts.show(errorText(e)));
				if (checkIn) await api.post(`/api/reservations/${res.id}/check-in`).catch((e) => toasts.show(errorText(e)));
			}
			open = false;
			if (checkIn) toasts.show(res.noRoom ? t('booking.bookedNoRoom') : t('booking.bookedCheckedIn'));
			onsaved(res.id);
		} catch (e) {
			message = e instanceof ApiError && e.code === 'sold_out' ? t('booking.soldOut') : errorText(e);
		} finally {
			saving = false;
		}
	}
	const canWalkIn = $derived(arrival === session.today && lines.length === 1);
</script>

<SidePanel title={t('booking.new')} bind:open>
	<form id="booking-form" onsubmit={save}>
		{#if message}<p class="notice danger" role="alert">{message}</p>{/if}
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
			<Field label={t('booking.guestName')} autocomplete="off" bind:value={name} />
			<FormGrid>
				<Field label={t('booking.email')} type="email" autocomplete="off" bind:value={email} />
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
						{nightsText(l.quote.nights)}, {formatMoney(l.quote.total, l.quote.currency)}. {l.quote.available ? t('booking.available') : t('booking.full')}
					{:else if l.error}
						{l.error}
					{:else}
						{t('booking.pickDates')}
					{/if}
				</p>
			{/each}
			{#if lines.length > 1 && allAvailable}
				<p class="quote">{t('booking.total', { amount: formatMoney(lines.reduce((a, l) => a + (l.quote?.total ?? 0), 0), lines[0].quote?.currency ?? 'USD') })}</p>
			{/if}
		</PanelSection>
	</form>
	{#snippet actions()}
		{#if name.trim() === ''}<small>{t('booking.needName')}</small>{:else if !allAvailable}<small>{t('booking.needRoom')}</small>{/if}
		<Button variant="quiet" onclick={() => (open = false)}>{t('common.cancel')}</Button>
		<!-- A guest at the desk now is the common case, so then Book and check in is the main button and a plain booking is quieter. -->
		<Button type="submit" form="booking-form" variant={canWalkIn ? 'secondary' : 'primary'} disabled={saving || !allAvailable || name.trim() === ''}>{t('booking.create')}</Button>
		{#if canWalkIn}<Button disabled={saving || !allAvailable || name.trim() === ''} onclick={() => create(true)}>{t('booking.createAndCheckIn')}</Button>{/if}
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
