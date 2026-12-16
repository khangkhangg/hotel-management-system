<script lang="ts">
	import { api, errorText } from '#lib/api.ts';
	import { t } from '#lib/i18n.ts';
	import type { Package } from '#lib/meals/dishes.ts';
	import Button from '#lib/ui/Button.svelte';
	import Checkbox from '#lib/ui/Checkbox.svelte';
	import Field from '#lib/ui/Field.svelte';
	import LoadState from '#lib/ui/LoadState.svelte';
	import Select from '#lib/ui/Select.svelte';
	import SidePanel from '#lib/ui/SidePanel.svelte';
	import StatusBadge from '#lib/ui/StatusBadge.svelte';

	type Slot = { slot: string; from: string; to: string; cutoffHours: number | null };
	type Reply = { saved: boolean; values: { slots: Slot[]; marketDays: number[]; lateChargePercent: number; kitchenNames: string[]; onlineOffers: boolean; onlineOrders: boolean; deskAcceptsRequests: boolean; showUpPercent: number; spareMarginPercent: number; forecastWalkIns: boolean } };

	let { open = $bindable(false) }: { open?: boolean } = $props();

	// Monday first, numbered as the server does, with Sunday 0.
	const week = [1, 2, 3, 4, 5, 6, 0];

	let loaded = $state(false);
	let message = $state('');
	let saved = $state(true);
	let saving = $state(false);
	let slots = $state<(Omit<Slot, 'cutoffHours'> & { cutoff: string })[]>([]);
	let days = $state<boolean[]>([]);
	let charge = $state('');
	let names = $state('');
	let online = $state(false);
	let ordering = $state(false);
	let deskAccepts = $state(false);
	let showUp = $state('100');
	let margin = $state('0');
	let walkIns = $state(false);
	let before = $state('');

	// Included meals: which package, and which dish when a guest has not chosen, serves each meal plan.
	type Link = { mealPlan: string; packageId: string; dishId: string };
	let links = $state<Link[]>([]);
	let packages = $state<Package[]>([]);
	const dishesOf = (id: string) => [...new Map((packages.find((p) => p.id === id)?.parts ?? []).filter((p) => p.dishId).map((p) => [p.dishId!, { id: p.dishId!, label: p.name }])).values()];

	const form = () => JSON.stringify([slots, days, charge, names, links, online, ordering, deskAccepts, showUp, margin, walkIns]);
	const dirty = $derived(loaded && form() !== before);

	async function load() {
		try {
			message = '';
			const [r, plans, sold] = await Promise.all([
				api.get<Reply>('/api/meals/settings'),
				api.get<{ plans: string[]; links: Link[] }>('/api/meals/plan-packages'),
				api.get<Package[]>('/api/meals/packages')
			]);
			packages = sold;
			links = plans.plans.map((mealPlan) => plans.links.find((l) => l.mealPlan === mealPlan) ?? { mealPlan, packageId: '', dishId: '' });
			saved = r.saved;
			slots = r.values.slots.map(({ cutoffHours, ...s }) => ({ ...s, cutoff: String(cutoffHours ?? '') }));
			days = week.map((d) => r.values.marketDays.includes(d));
			charge = String(r.values.lateChargePercent);
			names = r.values.kitchenNames.join(', ');
			online = r.values.onlineOffers;
			ordering = r.values.onlineOrders;
			deskAccepts = r.values.deskAcceptsRequests;
			showUp = String(r.values.showUpPercent || 100);
			margin = String(r.values.spareMarginPercent);
			walkIns = r.values.forecastWalkIns;
			before = form();
			loaded = true;
		} catch (e) {
			message = errorText(e);
		}
	}
	$effect(() => {
		if (open) {
			loaded = false;
			load();
		}
	});

	const closing = (current: string) =>
		[...new Set(['3', '', current])].map((id) => ({ id, label: id === '' ? t('meals.times.midnight') : t('meals.times.hours', { n: id }) }));

	async function save(event: SubmitEvent) {
		event.preventDefault();
		saving = true;
		message = '';
		try {
			await api.put('/api/meals/settings', {
				slots: slots.map(({ cutoff, ...s }) => ({ ...s, cutoffHours: cutoff === '' ? null : Number(cutoff) })),
				marketDays: week.filter((_, i) => days[i]),
				lateChargePercent: Number(charge),
				kitchenNames: names.split(',').map((n) => n.trim()).filter(Boolean),
				onlineOffers: online,
				onlineOrders: ordering,
				deskAcceptsRequests: deskAccepts,
				showUpPercent: Number(showUp),
				spareMarginPercent: Number(margin),
				forecastWalkIns: walkIns
			});
			if (links.length) await api.put('/api/meals/plan-packages', { links: links.filter((l) => l.packageId) });
			open = false;
		} catch (e) {
			message = errorText(e);
		} finally {
			saving = false;
		}
	}
</script>

<SidePanel title={t('meals.times.title')} bind:open {dirty}>
	{#snippet meta()}
		{t('meals.times.note')}
		{#if loaded && !saved}<StatusBadge tone="warning">{t('meals.times.unsaved')}</StatusBadge>{/if}
	{/snippet}
	<LoadState {loaded} {message} what={t('meals.times.title')} onretry={load} />
	{#if loaded}
		<form id="meal-times" class="stack" onsubmit={save}>
			{#each slots as s (s.slot)}
				<fieldset>
					<legend>{t(`meals.slot.${s.slot}`)}</legend>
					<div class="row">
						<Field type="time" label={t('meals.times.from')} bind:value={s.from} />
						<Field type="time" label={t('meals.times.to')} bind:value={s.to} />
						<Select label={t('meals.times.closes')} options={closing(s.cutoff)} bind:value={s.cutoff} />
					</div>
				</fieldset>
			{/each}
			{#if links.length}
				<h3>{t('meals.times.included')}</h3>
				{#each links as link (link.mealPlan)}
					<fieldset>
						<legend>{link.mealPlan}</legend>
						<div class="row">
							<Select
								label={t('meals.times.package')}
								options={[{ id: '', label: t('meals.times.noPackage') }, ...packages.filter((p) => dishesOf(p.id).length).map((p) => ({ id: p.id, label: p.name }))]}
								bind:value={link.packageId}
								onchange={(id) => (link.dishId = dishesOf(id)[0]?.id ?? '')}
							/>
							{#if link.packageId}<Select label={t('meals.times.defaultDish')} options={dishesOf(link.packageId)} bind:value={link.dishId} />{/if}
						</div>
					</fieldset>
				{/each}
				<p>{t('meals.times.includedNote')}</p>
			{/if}
			<fieldset>
				<legend>{t('meals.times.marketDays')}</legend>
				<div class="days">
					{#each week as day, i (day)}<Checkbox label={t(`meals.day.${day}`)} bind:checked={days[i]} />{/each}
				</div>
			</fieldset>
			<fieldset class="forecast">
				<legend>{t('meals.times.forecast')}</legend>
				<p class="muted">{t('meals.times.forecastNote')}</p>
				<div class="row">
					<Field label={t('meals.times.showUp')} inputmode="numeric" bind:value={showUp} />
					<Field label={t('meals.times.margin')} inputmode="numeric" bind:value={margin} />
				</div>
				<Checkbox label={t('meals.times.walkIns')} bind:checked={walkIns} />
				<p class="muted">{t('meals.times.walkInsHint')}</p>
			</fieldset>
			<Field label={t('meals.times.charge')} inputmode="numeric" bind:value={charge} />
			<Field label={t('meals.times.kitchenNames')} bind:value={names} />
			<Checkbox label={t('meals.times.onlineOffers')} bind:checked={online} />
			<Checkbox label={t('meals.times.onlineOrders')} bind:checked={ordering} />
			{#if ordering}<Checkbox label={t('meals.times.deskAccepts')} bind:checked={deskAccepts} />{/if}
		</form>
	{/if}
	{#snippet actions()}
		<Button variant="quiet" onclick={() => (open = false)}>{t('common.cancel')}</Button>
		<Button type="submit" form="meal-times" disabled={!loaded || saving}>{t('meals.times.save')}</Button>
	{/snippet}
</SidePanel>

<style>
	fieldset {
		margin: 0;
		padding: 0;
		border: 0;
		min-inline-size: 0;
	}
	legend {
		padding: 0;
		margin-block-end: var(--gap-related);
		font: var(--font-body-strong);
	}
	h3,
	p {
		margin: 0;
	}
	h3 {
		font: var(--font-heading);
	}
	.forecast {
		display: flex;
		flex-direction: column;
		gap: var(--gap-related);
	}
	.stack {
		display: flex;
		flex-direction: column;
		gap: var(--gap-section);
	}
	.row {
		display: grid;
		grid-template-columns: repeat(auto-fit, minmax(var(--field-min), 1fr));
		gap: var(--gap-related);
	}
	.days {
		display: flex;
		flex-wrap: wrap;
		column-gap: var(--gap-group);
	}
</style>
