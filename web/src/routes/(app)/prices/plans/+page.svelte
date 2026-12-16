<script lang="ts">
	import { api, errorText } from '#lib/api.ts';
	import type { RatePlan, RoomType } from '#lib/booking/types.ts';
	import { currencySymbol, formatMoney, groupedAmount, liveAmount, parseMoney } from '#lib/booking/money.ts';
	import { t } from '#lib/i18n.ts';
	import { session } from '#lib/session.svelte.ts';
	import Segmented from '#lib/ui/Segmented.svelte';
	import StatusBadge from '#lib/ui/StatusBadge.svelte';
	import { toasts } from '#lib/ui/toast.svelte.ts';
	import Button from '#lib/ui/Button.svelte';
	import DataTable from '#lib/ui/DataTable.svelte';
	import SidePanel from '#lib/ui/SidePanel.svelte';
	import Field from '#lib/ui/Field.svelte';
	import EmptyState from '#lib/ui/EmptyState.svelte';
	import LoadState from '#lib/ui/LoadState.svelte';
	import PageHeader from '#lib/ui/PageHeader.svelte';
	import Select from '#lib/ui/Select.svelte';

	let types = $state<RoomType[]>([]);
	let plans = $state<RatePlan[]>([]);
	let limits = $state<{ roomTypeId: string; ceiling: number | null }[]>([]);
	let loaded = $state(false);
	let message = $state('');
	let open = $state(false);
	let roomType = $state('');
	let name = $state('');
	let freeDays = $state('2');
	let penalty = $state('first_night');
	let meal = $state('');
	let kind = $state('nightly');
	let lowestFor = $state<RatePlan | null>(null);
	let lowest = $state('');
	let newLowest = $state('');

	const cancellation = (p: RatePlan) =>
		p.monthlyRent
			? t('rate-plans.longCancel', { days: p.freeCancelDays ?? 0, cost: t(`longStayPlan.cost.${p.lateCancelCost}`) })
			: p.lateCancelPenalty === 'none'
				? t('rate-plans.freeAlways')
				: p.freeCancelUntilDays != null
				? t('rate-plans.freeUntil', { days: p.freeCancelUntilDays, cost: t(`rate-plans.cost.${p.lateCancelPenalty}`) })
				: t(`rate-plans.noFree.${p.lateCancelPenalty}`);

	const penalties = $derived([
		{ id: 'none', label: t('rate-plans.penaltyNone') },
		{ id: 'first_night', label: t('rate-plans.penaltyFirstNight') },
		{ id: 'full', label: t('rate-plans.penaltyFull') }
	]);

	const columns = [
		{ id: 'name', label: t('rate-plans.name'), value: (p: RatePlan) => p.name, priority: 'main' as const },
		{ id: 'room', label: t('booking.roomType'), value: (p: RatePlan) => types.find((x) => x.id === p.roomTypeId)?.name ?? '', priority: 'detail' as const },
		{ id: 'lowest', label: t('rate-plans.lowest'), value: (p: RatePlan) => (p.monthlyRent ? '' : p.lowestPrice == null ? t('rate-plans.lowestNone') : formatMoney(p.lowestPrice, session.currency)), priority: 'detail' as const },
		{ id: 'cancel', label: t('rate-plans.cancellation'), value: cancellation, priority: 'detail' as const },
		{ id: 'actions', label: t('staff.col.actions'), value: () => '', priority: 'detail' as const, align: 'end' as const, hideLabel: true }
	];

	// a lowest price above the room type's ceiling is allowed, but no night can then be sold at a price inside both
	function clash(typeId: string, text: string) {
		const price = text.trim() ? parseMoney(text, session.currency) : null;
		const top = limits.find((x) => x.roomTypeId === typeId)?.ceiling;
		return price && typeof top === 'number' && top < price ? t('rate-plans.lowestAboveCeiling', { type: types.find((x) => x.id === typeId)?.name ?? '', ceiling: formatMoney(top, session.currency) }) : '';
	}

	async function load() {
		try {
			message = '';
			[types, plans, limits] = await Promise.all([api.get<RoomType[]>('/api/room-types'), api.get<RatePlan[]>('/api/rate-plans'), api.get<typeof limits>('/api/price-limits').catch(() => [])]);
			roomType = roomType || types[0]?.id || '';
			loaded = true;
		} catch (e) {
			message = errorText(e);
		}
	}
	$effect(() => {
		load();
	});

	async function saveLowest(event: SubmitEvent) {
		event.preventDefault();
		if (!lowestFor) return;
		const price = lowest.trim() ? parseMoney(lowest, session.currency) : null;
		if (lowest.trim() && !price) { message = t('rate-plans.lowestBad'); return; }
		try {
			await api.patch(`/api/rate-plans/${lowestFor.id}`, { lowestPrice: price });
			toasts.show(t('rate-plans.lowestSaved', { name: lowestFor.name }));
			lowestFor = null;
			await load();
		} catch (e) {
			message = errorText(e);
		}
	}

	async function save(event: SubmitEvent) {
		event.preventDefault();
		message = '';
		const price = newLowest.trim() ? parseMoney(newLowest, session.currency) : null;
		if (newLowest.trim() && !price) { message = t('rate-plans.lowestBad'); return; }
		try {
			const { id } = await api.post<{ id: string }>('/api/rate-plans', { roomTypeId: roomType, name, freeCancelUntilDays: freeDays === '' ? null : +freeDays, lateCancelPenalty: penalty, mealPlan: meal.trim() });
			if (price) await api.patch(`/api/rate-plans/${id}`, { lowestPrice: price }); // the create call does not take it
			open = false;
			const made = name.trim();
			name = '';
			newLowest = '';
			await load();
			toasts.show(t('rate-plans.created', { name: made }));
		} catch (e) {
			message = errorText(e);
		}
	}
</script>

<svelte:head><title>{t('rate-plans.title')} · {t('app.name')}</title></svelte:head>

<PageHeader title={t('rate-plans.title')} note={t('rate-plans.note')}>
	{#snippet primary()}{#if plans.length}<Button icon="plus" onclick={() => (open = true)}>{t('rate-plans.new')}</Button>{/if}{/snippet}
</PageHeader>
<LoadState {loaded} {message} what={t('rate-plans.title')} onretry={load} />

{#if loaded}
	<DataTable label={t('rate-plans.title')} rows={plans} {columns} rowKey={(p) => p.id}>
		{#snippet cell(p, column)}
			{#if column.id === 'name'}
				<strong>{p.name}</strong>
				{#if p.monthlyRent}
					<StatusBadge tone="info">{t('rate-plans.longStay')}</StatusBadge>
					<span class="monthly">{t('rate-plans.monthly', { rent: formatMoney(p.monthlyRent, session.currency), min: p.minNights ?? 0, max: p.maxNights ?? 0 })}</span>
				{/if}
			{:else if column.id === 'actions'}
				{#if p.monthlyRent}
					<Button variant="secondary" href={`/prices/plans/long-stay?plan=${p.id}`}>{t('rate-plans.edit')}</Button>
				{:else}
					<Button variant="quiet" onclick={() => { lowestFor = p; lowest = p.lowestPrice == null ? '' : groupedAmount(p.lowestPrice, session.currency); message = ''; }}>{t('rate-plans.lowest')}</Button>
					<Button variant="secondary" href={`/prices/rates?plan=${p.id}`}>{t('rate-plans.setRates')}</Button>
				{/if}
			{:else}
				{column.value(p)}
			{/if}
		{/snippet}
		{#snippet empty()}
			<EmptyState title={t('rate-plans.emptyTitle')} text={t('rate-plans.empty')}>
				{#snippet action()}{#if types.length}<Button onclick={() => (open = true)}>{t('rate-plans.new')}</Button>{:else}<Button href="/rooms">{t('rate-plans.needType')}</Button>{/if}{/snippet}
			</EmptyState>
		{/snippet}
	</DataTable>
{/if}

<SidePanel title={t('rate-plans.new')} bind:open dirty={name.trim() !== ''}>
	<form id="plan-form" class="stack" onsubmit={save}>
		<div class="not-phone"><Segmented options={[{ id: 'nightly', label: t('rate-plans.nightly') }, { id: 'long', label: t('rate-plans.longStay') }]} bind:value={kind} /></div>
		<Select label={t('booking.roomType')} options={types.map((x) => ({ id: x.id, label: x.name }))} bind:value={roomType} />
		<Field label={t('rate-plans.name')} bind:value={name} maxlength={60} />
		{#if name.trim() === ''}<p class="muted">{t('rate-plans.nameNeeded')}</p>{/if}
		{#if kind === 'nightly'}
			<Field label={t('rate-plans.freeDays')} inputmode="numeric" bind:value={freeDays} />
			<Select label={t('rate-plans.latePenalty')} options={penalties} bind:value={penalty} />
			<Field label={t('rate-plans.mealPlan')} bind:value={meal} maxlength={60} />
			<Field label={t('rate-plans.lowest')} inputmode="decimal" unit={currencySymbol(session.currency)} format={(v) => liveAmount(v, session.currency)} bind:value={newLowest} />
			{#if clash(roomType, newLowest)}<p class="muted" role="status">{clash(roomType, newLowest)}</p>{/if}
		{/if}
	</form>
	{#snippet actions()}
		<Button variant="quiet" onclick={() => (open = false)}>{t('common.cancel')}</Button>
		{#if kind === 'nightly'}
			<Button type="submit" form="plan-form" disabled={name.trim() === ''}>{t('rate-plans.create')}</Button>
		{:else if name.trim()}
			<Button href={`/prices/plans/long-stay?${new URLSearchParams({ plan: 'new', type: roomType, name: name.trim() })}`}>{t('rate-plans.continue')}</Button>
		{:else}
			<Button disabled>{t('rate-plans.continue')}</Button>
		{/if}
	{/snippet}
</SidePanel>

<SidePanel title={t('rate-plans.lowest')} open={lowestFor !== null} onclose={() => (lowestFor = null)}>
	<form id="lowest-form" class="stack" onsubmit={saveLowest}>
		<Field label={t('rate-plans.lowest')} inputmode="decimal" unit={currencySymbol(session.currency)} format={(v) => liveAmount(v, session.currency)} bind:value={lowest} />
		<p class="muted">{t('rate-plans.lowestNote')}</p>
		{#if lowestFor && clash(lowestFor.roomTypeId, lowest)}<p class="muted" role="status">{clash(lowestFor.roomTypeId, lowest)}</p>{/if}
	</form>
	{#snippet actions()}
		<Button variant="quiet" onclick={() => (lowestFor = null)}>{t('common.cancel')}</Button>
		<Button type="submit" form="lowest-form">{t('common.save')}</Button>
	{/snippet}
</SidePanel>

<style>
	.monthly {
		display: block;
		color: var(--color-text-muted);
		font: var(--font-caption);
	}
	/* A new long stay plan is made on a wider screen. */
	@media (width < 640px) {
		.not-phone {
			display: none;
		}
	}
</style>
