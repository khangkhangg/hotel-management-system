<script lang="ts">
	import { api, errorText } from '#lib/api.ts';
	import { t } from '#lib/i18n.ts';
	import Button from '#lib/ui/Button.svelte';
	import Choice from '#lib/ui/Choice.svelte';
	import Field from '#lib/ui/Field.svelte';
	import FormGrid from '#lib/ui/FormGrid.svelte';
	import type { BookingLine, Quote, RatePlan, RoomType } from './types.ts';

	// One room of a booking: its type, its rate plan and its guests. It asks for its own price whenever the dates or its choices change.
	type Props = { line: BookingLine; number: number; arrival: string; departure: string; types: RoomType[]; plans: RatePlan[]; onremove?: () => void };
	let { line = $bindable(), number, arrival, departure, types, plans, onremove }: Props = $props();

	// A room added to a group can have its own dates; until it does, it follows the booking's.
	const a = $derived(line.from || arrival);
	const d = $derived(line.to || departure);
	const nights = $derived(Math.round((Date.parse(d) - Date.parse(a)) / 86400000));
	// A plan is offered only when the stay fits its minimum and maximum nights (a monthly plan is not offered for one night).
	const plansOfType = $derived(plans.filter((p) => p.roomTypeId === line.roomType && !(nights > 0 && ((p.minNights ?? 0) > nights || (p.maxNights ?? 0) > 0 && p.maxNights! < nights))));
	$effect(() => {
		if (!line.roomType && types.length) line.roomType = types[0].id;
	});
	$effect(() => {
		if (!plansOfType.some((p) => p.id === line.ratePlan)) line.ratePlan = plansOfType[0]?.id ?? '';
	});

	$effect(() => {
		const query = { arrival: a, departure: d, roomType: line.roomType, ratePlan: line.ratePlan, adults: line.adults, children: line.children };
		line.quote = null;
		line.error = '';
		if (!query.roomType || !query.ratePlan || query.departure <= query.arrival || !(+query.adults >= 1)) return;
		const params = new URLSearchParams({ roomTypeId: query.roomType, ratePlanId: query.ratePlan, from: query.arrival, to: query.departure, adults: query.adults, children: query.children || '0' });
		let current = true;
		api.get<Quote>(`/api/quote?${params}`)
			.then((q) => current && (line.quote = q))
			.catch((e) => current && (line.error = errorText(e)));
		return () => (current = false);
	});
</script>

<div class="line">
	{#if onremove}
		<div class="head" class:sep={number > 1}>
			<strong>{t('booking.roomN', { n: number })}</strong>
			<Button variant="quiet" onclick={onremove}>{t('booking.removeRoom', { n: number })}</Button>
		</div>
	{/if}
	<Choice chips label={t('booking.roomType')} options={types.map((x) => ({ id: x.id, label: x.name }))} value={line.roomType} onchange={(id) => ((line.roomType = id), (line.offerId = ''))} />
	<Choice chips label={t('booking.ratePlan')} options={plansOfType.map((x) => ({ id: x.id, label: x.name }))} value={line.ratePlan} onchange={(id) => ((line.ratePlan = id), (line.offerId = ''))} />
	{#if number > 1}
		<FormGrid>
			<Field label={t('booking.roomArrival', { n: number })} type="date" bind:value={() => a, (v) => (line.from = v)} />
			<Field label={t('booking.roomDeparture', { n: number })} type="date" bind:value={() => d, (v) => (line.to = v)} />
		</FormGrid>
	{/if}
	<FormGrid>
		<Field label={t('booking.adults')} inputmode="numeric" bind:value={line.adults} />
		<Field label={t('booking.children')} inputmode="numeric" bind:value={line.children} />
	</FormGrid>
</div>

<style>
	.line {
		display: flex;
		flex-direction: column;
		gap: var(--gap-group);
	}
	.sep {
		padding-block-start: var(--gap-group);
		border-block-start: var(--border-width) solid var(--color-divider);
	}
	.head {
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: var(--gap-related);
	}
</style>
