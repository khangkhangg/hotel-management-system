<script lang="ts">
	import { formatDay, weekday } from '#lib/booking/dates.ts';
	import { t } from '#lib/i18n.ts';
	import { session } from '#lib/session.svelte.ts';
	import Button from '#lib/ui/Button.svelte';
	import PageHeader from '#lib/ui/PageHeader.svelte';
	import { allergenList, clock, roomName, unaskedCount, type KitchenMeal } from './kitchen.ts';

	let { meal, onback }: { meal: KitchenMeal; onback: () => void } = $props();

	const dishes = $derived(meal.dishes.filter((d) => d.included + d.ordered > 0));
	const rooms = $derived([...new Set(dishes.flatMap((d) => d.rooms.filter((r) => r.included + r.ordered > 0).map((r) => r.room)))].sort());
	const count = (dish: KitchenMeal['dishes'][number], room: string) => {
		const r = dish.rooms.find((x) => x.room === room);
		return r ? r.included + r.ordered || '' : '';
	};
	// A stay of 2 rooms is listed as "101, 102", so its needs print beside both.
	const inRoom = (label: string, room: string) => label.split(', ').includes(room);
	const dietary = (room: string) => [
		...meal.allergies.filter((a) => inRoom(a.room, room)).map((a) =>
			t(a.conflicts.length ? 'meals.kitchen.print.conflict' : 'meals.kitchen.print.guest', { n: a.guest, allergens: allergenList(a.allergens) })),
		...meal.notAsked.filter((n) => inRoom(n.room, room)).map((n) => t('meals.kitchen.print.notAsked', { n: n.guests }))
	].join('. ');
</script>

<div class="screen-only">
	<PageHeader title={t('meals.kitchen.preview')}>
		{#snippet secondary()}<Button variant="quiet" onclick={onback}>{t('meals.kitchen.back')}</Button>{/snippet}
		{#snippet primary()}<Button onclick={() => window.print()}>{t('meals.kitchen.print')}</Button>{/snippet}
	</PageHeader>
</div>

<article aria-label={t('meals.kitchen.sheet')}>
	<header>
		<h2>{t('meals.kitchen.asOf', { time: clock(meal.asOf, session.timeZone) })}</h2>
		<p>{t('meals.kitchen.sheetMeal', { date: `${weekday(meal.date)}, ${formatDay(meal.date)}`, slot: t(`meals.slot.${meal.slot}`), from: meal.from, to: meal.to })}</p>
	</header>
	<section class="box">
		{#each meal.allergies as a, i (i)}
			<p>
				<b>{t('meals.kitchen.person', { room: roomName(a.room), n: a.guest, allergens: allergenList(a.allergens) })}</b>
				{#each a.conflicts as c (c.dish)}{t('meals.kitchen.conflict', { dish: c.dish, allergens: allergenList(c.allergens) })} {/each}
				{#if a.unrecorded.length}{t('meals.kitchen.unrecorded', { dishes: a.unrecorded.join(', ') })}{/if}
				{#if a.has.length}{t('meals.kitchen.has', { dishes: a.has.join(', ') })}{/if}
			</p>
		{/each}
		{#if meal.notAsked.length}<p><b>{t('meals.kitchen.notAsked', { n: unaskedCount(meal) })}</b> {meal.notAsked.map((r) => `${roomName(r.room)} (${r.guests})`).join(', ')}</p>{/if}
		{#if !meal.allergies.length}<p>{t('meals.kitchen.noAllergies', { n: meal.asked })}</p>{/if}
		<p><small>{t('meals.kitchen.unverified')}</small></p>
	</section>
	<h3>{t('meals.kitchen.totals', { n: meal.total })}</h3>
	<table>
		<thead><tr><th scope="col">{t('meals.dishes.dish')}</th><th scope="col">{t('meals.kitchen.total')}</th><th scope="col">{t('meals.kitchen.included')}</th><th scope="col">{t('meals.kitchen.ordered')}</th></tr></thead>
		<tbody>
			{#each dishes as d (d.name)}<tr><td>{d.name}</td><td><b>{d.included + d.ordered}</b></td><td>{d.included}</td><td>{d.ordered}</td></tr>{/each}
		</tbody>
	</table>
	{#if meal.waiting}<p>{t('meals.kitchen.waiting', { n: meal.waiting })}</p>{/if}
	<h3>{t('meals.kitchen.rooms')}</h3>
	<div class="scroll">
		<table>
			<thead>
				<tr>
					<th scope="col">{t('meals.kitchen.room')}</th>
					{#each dishes as d (d.name)}<th scope="col">{d.name}</th>{/each}
					<th scope="col">{t('meals.kitchen.dietary')}</th>
					<th scope="col">{t('meals.kitchen.served')}</th>
				</tr>
			</thead>
			<tbody>
				{#each rooms as room (room)}
					<tr>
						<th scope="row">{roomName(room)}</th>
						{#each dishes as d (d.name)}<td>{count(d, room)}</td>{/each}
						<td>{dietary(room)}</td>
						<td><span class="tick"></span></td>
					</tr>
				{/each}
			</tbody>
		</table>
	</div>
</article>

<style>
	article {
		display: flex;
		flex-direction: column;
		gap: var(--gap-group);
		min-inline-size: 0;
		padding: var(--space-4);
		background: var(--color-surface);
		border: var(--border-width) solid var(--color-border);
		border-radius: var(--radius-card);
		color: var(--color-text);
		font: var(--font-body);
	}
	h2,
	h3,
	p {
		margin: 0;
	}
	h2 {
		font: var(--font-heading);
	}
	h3 {
		font: var(--font-title);
	}
	.box {
		display: flex;
		flex-direction: column;
		gap: var(--gap-related);
		padding: var(--space-3);
		border: var(--border-width-strong) solid var(--color-text);
	}
	.scroll {
		overflow-x: auto;
	}
	table {
		inline-size: 100%;
		border-collapse: collapse;
		font-variant-numeric: tabular-nums;
	}
	th,
	td {
		padding: var(--space-1) var(--space-2);
		border-block-end: var(--border-width) solid var(--color-divider);
		text-align: start;
		vertical-align: top;
	}
	.tick {
		display: inline-block;
		inline-size: var(--space-4);
		block-size: var(--space-4);
		border: var(--border-width) solid var(--color-text);
	}
	@media print {
		/* The shell's own rules are more specific than these, so only !important wins on paper. */
		:global(.sidebar, .topbar, .bottom, .tabbar, .toaster, .banner),
		.screen-only {
			display: none !important;
		}
		:global(main) {
			padding: 0;
			max-inline-size: none;
		}
		article {
			padding: 0;
			border: 0;
		}
	}
</style>
