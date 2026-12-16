<script lang="ts">
	import { onMount } from 'svelte';
	import { api, errorText } from '#lib/api.ts';
	import { addDays, formatDay, weekday } from '#lib/booking/dates.ts';
	import { t } from '#lib/i18n.ts';
	import CloseMealPanel from '#lib/meals/CloseMealPanel.svelte';
	import History from '#lib/meals/History.svelte';
	import ServeView from '#lib/meals/ServeView.svelte';
	import CookView from '#lib/meals/CookView.svelte';
	import { clock, roomName, walkInBasis, type KitchenMeal } from '#lib/meals/kitchen.ts';
	import MealTimesPanel from '#lib/meals/MealTimesPanel.svelte';
	import PrintSheet from '#lib/meals/PrintSheet.svelte';
	import { session } from '#lib/session.svelte.ts';
	import { registerWorker } from '#lib/housekeeping/offline.svelte.ts';
	import { loadQueue } from '#lib/housekeeping/queue.ts';
	import { keepMeal, keptMeal, withQueued } from '#lib/meals/offline.ts';
	import { connection } from '#lib/shell/connection.svelte.ts';
	import Button from '#lib/ui/Button.svelte';
	import Dialog from '#lib/ui/Dialog.svelte';
	import Field from '#lib/ui/Field.svelte';
	import EmptyState from '#lib/ui/EmptyState.svelte';
	import LoadState from '#lib/ui/LoadState.svelte';
	import PageHeader from '#lib/ui/PageHeader.svelte';
	import Segmented from '#lib/ui/Segmented.svelte';
	import SidePanel from '#lib/ui/SidePanel.svelte';
	import StatusBadge from '#lib/ui/StatusBadge.svelte';

	type Booked = { date: string; slot: string; dish: string; portions: number; expected: number; littleData?: boolean };

	let times = $state(false);
	const setup = $derived(session.effectiveRole === 'owner' || session.effectiveRole === 'manager');
	const closes = $derived(setup || session.effectiveRole === 'kitchen');
	let view = $state('cook');
	let closing = $state(false);
	let askClose = $state(false);
	const waitingRooms = $derived((shown?.serving ?? []).filter((r) => r.status === 'waiting').map((r) => roomName(r.room)));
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
	let stale = $state(false);
	let notKept = $state(false);
	let refused = $state(0);
	const offline = $derived(stale || !connection.online);
	const shown = $derived(meal && withQueued(meal, connection.kept));
	const user = () => session.current?.user.id ?? '';
	const kept = (day: string, at: string) => keptMeal(user(), session.activeProperty ?? '', day, at);
	const keptDay = (at: string) => formatDay(new Intl.DateTimeFormat('en-CA', { timeZone: session.timeZone || undefined }).format(new Date(at)));

	async function load() {
		const turn = ++asked;
		message = '';
		const since = seen[`${date}|${slot}`];
		const query = new URLSearchParams({ ...(date && { date, slot }), ...(since && { since }) });
		try {
			const got = await api.get<KitchenMeal>(`/api/meals/kitchen?${query}`);
			if (turn !== asked) return;
			meal = got;
			stale = false;
			keepMeal(user(), session.activeProperty ?? '', got);
			({ date, slot } = got);
			seen[`${date}|${slot}`] ??= got.asOf;
		} catch (e) {
			if (turn !== asked) return;
			// the kept copy stands in for a lost connection or a server fault, never for a refusal
			const status = (e as { status?: number }).status;
			const copy = status && status < 500 ? null : kept(date, slot);
			if (!copy) {
				message = errorText(e);
				return;
			}
			meal = copy;
			({ date, slot } = copy);
			stale = true;
		}
	}
	$effect(() => {
		load();
	});

	// shortcut: waiting ticks are retried from this screen only (or "Send now"), move to the layout if cooks leave it offline.
	onMount(() => {
		const sync = async () => {
			if (!navigator.onLine) return;
			const waiting = loadQueue(user()).some((c) => c.kind === 'meal');
			if (waiting) await connection.send();
			if (waiting || stale) await load();
		};
		const timer = setInterval(sync, 10_000);
		window.addEventListener('online', sync);
		void sync();
		void registerWorker();
		return () => {
			clearInterval(timer);
			window.removeEventListener('online', sync);
		};
	});

	function go(day: string, to: string) {
		notKept = offline && !kept(day, to);
		if (notKept) {
			refused++; // draws the meal time buttons again, on the meal still shown
			return;
		}
		date = day;
		slot = to;
		meal = null;
		load();
	}

	// the picker opens on the next meal, so a cook after dinner sees tomorrow: say so
	const rel = (d: string) => (d === session.today ? t('meals.orders.range.today') : d === addDays(session.today, 1) ? t('meals.orders.range.tomorrow') : '');
	// The page says "today" only while it shows today's meals.
	const pageTitle = $derived(meal && meal.date !== session.today ? t(meal.date === addDays(session.today, 1) ? 'meals.tomorrow.title' : 'nav.meals') : t('meals.today.title'));
	let ranging = $state(false);
	let from = $state('');
	let to = $state('');
	let days = $state<Booked[] | null>(null);
	let walkIns = $state<{ date: string; slot: string; portions: number; weeks: number }[]>([]);
	let rangeMessage = $state('');
	async function loadRange() {
		days = null;
		rangeMessage = '';
		try {
			const got = await api.get<{ days: Booked[]; walkIns: typeof walkIns }>(`/api/meals/kitchen?from=${from}&to=${to}`);
			walkIns = got.walkIns ?? [];
			days = got.days;
		} catch (e) {
			rangeMessage = errorText(e);
		}
	}
	function openRange() {
		from = session.today;
		to = addDays(from, 6);
		ranging = true;
		loadRange();
	}
	const groups = $derived(Object.entries(Object.groupBy(days ?? [], (d) => `${formatDay(d.date)}, ${t(`meals.slot.${d.slot}`)}`)));

	const slots = ['breakfast', 'lunch', 'dinner'].map((id) => ({ id, label: t(`meals.slot.${id}`) }));
</script>

<svelte:head><title>{pageTitle} · {t('app.name')}</title></svelte:head>

{#if printing && shown}
	<PrintSheet meal={shown} onback={() => (printing = false)} />
{:else}
	<PageHeader title={pageTitle}>
		{#snippet secondary()}
			<Button variant="secondary" onclick={openRange}>{t('meals.kitchen.booked')}</Button>
			<Button variant="secondary" onclick={() => (past = true)}>{t('meals.history.button')}</Button>
			{#if setup}<Button variant="secondary" icon="clock" onclick={() => (times = true)}>{t('meals.times.title')}</Button>{/if}
		{/snippet}
	</PageHeader>
	{#if meal && offline}
		<div class="offline" role="status">
			<b>{t('meals.offline.banner', { date: keptDay(meal.asOf), time: clock(meal.asOf, session.timeZone) })}</b>
			<span>{t('meals.offline.stale')}</span>
		</div>
	{/if}
	{#if notKept}<p role="alert">{t('meals.offline.notKept')}</p>{/if}
	{#if meal}
		<div class="pick">
			<div class="date">
				<Button variant="secondary" icon="left" iconOnly onclick={() => go(addDays(meal!.date, -1), slot)}>{t('meals.kitchen.previous')}</Button>
				<span class="day"><b>{weekday(meal.date)}, {formatDay(meal.date)}</b>{#if rel(meal.date)}<span class="rel">{rel(meal.date)}</span>{/if}</span>
				<Button variant="secondary" icon="right" iconOnly onclick={() => go(addDays(meal!.date, 1), slot)}>{t('meals.kitchen.nextDay')}</Button>
			</div>
			{#key refused}<Segmented options={slots} value={meal.slot} onchange={(id) => go(meal!.date, id)} />{/key}
			<Segmented options={[{ id: 'cook', label: t('meals.serve.cook') }, { id: 'serve', label: t('meals.serve.tab') }]} bind:value={view} />
		</div>
	{/if}
	<LoadState loaded={!!meal} {message} what={t('meals.today.title')} onretry={load} />
	{#if meal}
		<div class="meal" class:quiet={!meal.total && !meal.waiting}>
		<div class="head">
			<h2>{t('meals.kitchen.heading', { slot: t(`meals.slot.${meal.slot}`), n: meal.total })}</h2>
			<p>{t('meals.kitchen.hours', { from: meal.from, to: meal.to, included: meal.included, ordered: meal.ordered })}</p>
		</div>
		{#if meal.closed}<p>{t(`meals.close.done.${meal.closed.kind}`, { name: meal.closed.by, time: clock(meal.closed.at, session.timeZone) })}</p>{/if}
		{#if view === 'serve'}<ServeView meal={shown!} {offline} onchange={load} />{:else}<CookView {meal} />{/if}
		</div>
		{#if offline && closes && !meal.closed}<p>{t('meals.offline.noClose')}</p>{/if}
		{#if closes && !meal.closed && meal.date <= session.today && !meal.total}<p>{t('meals.close.none')}</p>{/if}
		<div class="actions">
			<Button variant="secondary" onclick={load}>{t('meals.kitchen.refresh')}</Button>
			<Button variant="secondary" onclick={() => (printing = true)}>{t('meals.kitchen.print')}</Button>
			{#if closes && !meal.closed && meal.total && meal.date <= session.today}<Button variant="primary" disabled={offline} onclick={() => (waitingRooms.length ? (askClose = true) : (closing = true))}>{t('meals.close.open')}</Button>{/if}
		</div>
	{/if}
{/if}

<Dialog title={t('meals.close.waitingTitle')} bind:open={askClose}>
	<p>{t('meals.close.waitingText', { rooms: waitingRooms.join(', ') })}</p>
	{#snippet actions()}
		<Button variant="secondary" onclick={() => (askClose = false)}>{t('meals.close.waitingNo')}</Button>
		<Button onclick={() => ((askClose = false), (closing = true))}>{t('meals.close.waitingYes')}</Button>
	{/snippet}
</Dialog>

{#if shown}<CloseMealPanel meal={shown} bind:open={closing} onclosed={load} />{/if}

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
			<h3>{name} {#if rows![0].date > addDays(session.today, 2)}<StatusBadge tone="neutral">{t('meals.kitchen.early')}</StatusBadge>{/if}</h3>
			{#each walkIns.filter((w) => `${formatDay(w.date)}, ${t(`meals.slot.${w.slot}`)}` === name) as w (w.date + w.slot)}{#if (w.weeks ?? 2) < 2}<p class="row muted">{t('meals.kitchen.walkInsFew')}</p>{:else}<p class="row muted">{t('meals.kitchen.walkIns', { n: w.portions })}</p><p class="row muted">{walkInBasis(w.date, w.weeks)}</p>{/if}{/each}
			{#each rows ?? [] as d (d.dish)}<p class="row"><span>{d.dish}</span><b>{d.portions}</b>{#if d.expected !== d.portions} <span class="muted">{t(d.littleData ? 'meals.kitchen.expectedLittle' : 'meals.kitchen.expected', { n: d.expected })}</span>{/if}</p>{/each}
		</section>
	{/each}
	{#if days && !days.length}<EmptyState title={t('meals.kitchen.noneBooked')} text={t('meals.kitchen.noneBookedText')}>{#snippet action()}<Button variant="secondary" href="/meals/dishes">{t('meals.kitchen.checkMenu')}</Button>{/snippet}</EmptyState>{/if}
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
	@media (width < 640px) {
		/* the meal and Cook/Serve switches share one phone row */
		.pick :global(.segmented button) {
			padding-inline: var(--space-1);
		}
		.actions > :global(*) {
			flex: 1;
		}
	}
	.meal {
		display: flex;
		flex-direction: column;
		gap: var(--gap-group);
	}
	.meal.quiet,
	.meal:not(.quiet) > .head {
		padding: var(--space-4);
		border: var(--border-width) solid var(--color-border);
		border-radius: var(--radius-card);
		background: var(--color-surface);
	}
	.meal.quiet :global(.empty) {
		padding: 0;
		border: 0;
	}
	.rel { color: var(--color-text-muted); font: var(--font-caption); }
	/* Both arrows stay on the date's line, and a long date wraps between them. */
	.date {
		flex-wrap: nowrap;
		justify-content: flex-start;
	}
	.day {
		display: flex;
		flex-wrap: wrap;
		gap: var(--gap-related);
		min-inline-size: 0;
	}
	.actions {
		justify-content: flex-start;
	}
	.offline {
		display: flex;
		flex-direction: column;
		padding: var(--space-2) var(--space-4);
		border-radius: var(--radius-md);
		background: var(--color-status-warning-bg);
		color: var(--color-status-warning-fg);
		font: var(--font-body);
	}
	/* Portions sit in one column, so they line up from dish to dish. */
	.row {
		display: grid;
		grid-template-columns: minmax(0, 1fr) var(--space-8);
		gap: var(--gap-group);
		color: var(--color-text);
	}
	.row b {
		text-align: end;
	}
	.row .muted {
		grid-column: 1 / -1;
	}
</style>
