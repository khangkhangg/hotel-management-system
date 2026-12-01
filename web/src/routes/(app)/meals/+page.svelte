<script lang="ts">
	import { api, errorText } from '#lib/api.ts';
	import { addDays, formatDay, weekday } from '#lib/booking/dates.ts';
	import { t } from '#lib/i18n.ts';
	import CloseMealPanel from '#lib/meals/CloseMealPanel.svelte';
	import History from '#lib/meals/History.svelte';
	import ServeView from '#lib/meals/ServeView.svelte';
	import CookView from '#lib/meals/CookView.svelte';
	import { clock, type KitchenMeal } from '#lib/meals/kitchen.ts';
	import MealTimesPanel from '#lib/meals/MealTimesPanel.svelte';
	import PrintSheet from '#lib/meals/PrintSheet.svelte';
	import { session } from '#lib/session.svelte.ts';
	import Button from '#lib/ui/Button.svelte';
	import Field from '#lib/ui/Field.svelte';
	import LoadState from '#lib/ui/LoadState.svelte';
	import PageHeader from '#lib/ui/PageHeader.svelte';
	import Segmented from '#lib/ui/Segmented.svelte';
	import SidePanel from '#lib/ui/SidePanel.svelte';

	type Booked = { date: string; slot: string; dish: string; portions: number };

	let times = $state(false);
	const setup = $derived(session.effectiveRole === 'owner' || session.effectiveRole === 'manager');
	const closes = $derived(setup || session.effectiveRole === 'kitchen');
	let view = $state('cook');
	let closing = $state(false);
	let past = $state(false);

	let meal = $state<KitchenMeal | null>(null);
	let message = $state('');
	let printing = $state(false);
	// Empty until the server picks the next meal.
	let date = '';
	let slot = '';
	// shortcut: the first look at each meal is kept in memory, keep it in storage if cooks reload the page to see changes.
	const seen: Record<string, string> = {};
	let asked = 0;

	async function load() {
		const turn = ++asked;
		message = '';
		const since = seen[`${date}|${slot}`];
		const query = new URLSearchParams({ ...(date && { date, slot }), ...(since && { since }) });
		try {
			const got = await api.get<KitchenMeal>(`/api/meals/kitchen?${query}`);
			if (turn !== asked) return;
			meal = got;
			({ date, slot } = got);
			seen[`${date}|${slot}`] ??= got.asOf;
		} catch (e) {
			if (turn === asked) message = errorText(e);
		}
	}
	$effect(() => {
		load();
	});

	function go(day: string, to: string) {
		date = day;
		slot = to;
		meal = null;
		load();
	}

	let ranging = $state(false);
	let from = $state('');
	let to = $state('');
	let days = $state<Booked[] | null>(null);
	let rangeMessage = $state('');
	async function loadRange() {
		days = null;
		rangeMessage = '';
		try {
			days = (await api.get<{ days: Booked[] }>(`/api/meals/kitchen?from=${from}&to=${to}`)).days;
		} catch (e) {
			rangeMessage = errorText(e);
		}
	}
	function openRange() {
		from = meal?.date ?? session.today;
		to = addDays(from, 6);
		ranging = true;
		loadRange();
	}
	const groups = $derived(Object.entries(Object.groupBy(days ?? [], (d) => `${formatDay(d.date)}, ${t(`meals.slot.${d.slot}`)}`)));

	const slots = ['breakfast', 'lunch', 'dinner'].map((id) => ({ id, label: t(`meals.slot.${id}`) }));
</script>

<svelte:head><title>{t('meals.today.title')} · {t('app.name')}</title></svelte:head>

{#if printing && meal}
	<PrintSheet {meal} onback={() => (printing = false)} />
{:else}
	<PageHeader title={t('meals.today.title')}>
		{#snippet secondary()}
			<Button variant="secondary" onclick={openRange}>{t('meals.kitchen.booked')}</Button>
			<Button variant="secondary" onclick={() => (past = true)}>{t('meals.history.button')}</Button>
			{#if setup}<Button variant="secondary" icon="clock" onclick={() => (times = true)}>{t('meals.times.title')}</Button>{/if}
		{/snippet}
	</PageHeader>
	{#if meal}
		<div class="pick">
			<div class="date">
				<Button variant="secondary" icon="left" iconOnly onclick={() => go(addDays(meal!.date, -1), slot)}>{t('meals.kitchen.previous')}</Button>
				<b>{weekday(meal.date)}, {formatDay(meal.date)}</b>
				<Button variant="secondary" icon="right" iconOnly onclick={() => go(addDays(meal!.date, 1), slot)}>{t('meals.kitchen.nextDay')}</Button>
			</div>
			<Segmented options={slots} value={meal.slot} onchange={(id) => go(meal!.date, id)} />
		</div>
	{/if}
	{#if meal}
		<Segmented options={[{ id: 'cook', label: t('meals.serve.cook') }, { id: 'serve', label: t('meals.serve.tab') }]} bind:value={view} />
	{/if}
	<LoadState loaded={!!meal} {message} what={t('meals.today.title')} onretry={load} />
	{#if meal}
		<div>
			<h2>{t('meals.kitchen.heading', { slot: t(`meals.slot.${meal.slot}`), n: meal.total })}</h2>
			<p>{t('meals.kitchen.hours', { from: meal.from, to: meal.to, included: meal.included, ordered: meal.ordered })}</p>
		</div>
		{#if meal.closed}<p>{t(`meals.close.done.${meal.closed.kind}`, { name: meal.closed.by, time: clock(meal.closed.at, session.timeZone) })}</p>{/if}
		{#if view === 'serve'}<ServeView {meal} onchange={load} />{:else}<CookView {meal} />{/if}
		<div class="actions">
			<Button variant="secondary" onclick={load}>{t('meals.kitchen.refresh')}</Button>
			<Button variant="secondary" onclick={() => (printing = true)}>{t('meals.kitchen.print')}</Button>
			{#if closes && !meal.closed && meal.date <= session.today}<Button onclick={() => (closing = true)}>{t('meals.close.open')}</Button>{/if}
		</div>
	{/if}
{/if}

{#if meal}<CloseMealPanel {meal} bind:open={closing} onclosed={load} />{/if}

<SidePanel title={t('meals.history.title')} bind:open={past}>
	{#if past}<History />{/if}
</SidePanel>

<SidePanel title={t('meals.kitchen.booked')} bind:open={ranging}>
	<Field type="date" label={t('meals.times.from')} bind:value={from} />
	<Field type="date" label={t('meals.times.to')} bind:value={to} />
	<Button variant="secondary" onclick={loadRange}>{t('meals.kitchen.show')}</Button>
	<LoadState loaded={!!days} message={rangeMessage} what={t('meals.kitchen.booked')} onretry={loadRange} />
	{#each groups as [name, rows] (name)}
		<section>
			<h3>{name}</h3>
			{#each rows ?? [] as d (d.dish)}<p class="row"><span>{d.dish}</span><b>{d.portions}</b></p>{/each}
		</section>
	{/each}
	{#if days && !days.length}<p>{t('meals.kitchen.noneBooked')}</p>{/if}
</SidePanel>

{#if setup}<MealTimesPanel bind:open={times} />{/if}

<style>
	h2,
	h3,
	p {
		margin: 0;
	}
	h2 {
		font: var(--font-display);
	}
	h3 {
		font: var(--font-title);
	}
	p {
		color: var(--color-text-muted);
		font: var(--font-body);
	}
	.pick,
	.date,
	.actions {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		justify-content: space-between;
		gap: var(--gap-group);
	}
	.date {
		justify-content: flex-start;
	}
	.actions {
		justify-content: flex-end;
	}
	.row {
		display: flex;
		justify-content: space-between;
		gap: var(--gap-group);
		color: var(--color-text);
	}
</style>
