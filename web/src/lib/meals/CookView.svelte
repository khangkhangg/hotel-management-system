<script lang="ts">
	import { formatDay } from '#lib/booking/dates.ts';
	import { t } from '#lib/i18n.ts';
	import { allowed } from '#lib/nav.ts';
	import { session } from '#lib/session.svelte.ts';
	import Button from '#lib/ui/Button.svelte';
	import EmptyState from '#lib/ui/EmptyState.svelte';
	import Section from '#lib/ui/Section.svelte';
	import StatusBadge from '#lib/ui/StatusBadge.svelte';
	import { allergenList, clock, roomName, unaskedCount, type KitchenMeal } from './kitchen.ts';

	let { meal }: { meal: KitchenMeal } = $props();
	let open = $state('');

	const slot = $derived(t(`meals.slot.${meal.slot}`));
	const cooked = $derived(meal.dishes.filter((d) => d.included + d.ordered > 0));
	const waiting = $derived(meal.dishes.filter((d) => d.waiting > 0));
	const canOrders = $derived(!!session.effectiveRole && allowed(session.effectiveRole, '/meals/orders'));
</script>

{#if meal.changes.length}
	<div class="notice warning" role="status">
		<b>{t('meals.kitchen.changes', { n: meal.changes.length })}</b>
		{#each meal.changes as c, i (i)}<div>{t('meals.kitchen.change', { time: clock(c.at, session.timeZone), room: roomName(c.room), n: c.portions, dish: c.dish })}</div>{/each}
	</div>
{/if}

{#if meal.total || meal.waiting}
	<Section title={t('meals.kitchen.allergies')}>
		<ul>
			{#each meal.allergies as a, i (i)}
				<li>
					<div class="text">
						<b>{t('meals.kitchen.person', { room: roomName(a.room), n: a.guest, allergens: allergenList(a.allergens) })}</b>
						{#each a.conflicts as c (c.dish)}<span>{t('meals.kitchen.conflict', { dish: c.dish, allergens: allergenList(c.allergens) })}</span>{/each}
						{#if a.unrecorded.length}<span>{t('meals.kitchen.unrecorded', { dishes: a.unrecorded.join(', ') })}</span>{/if}
						{#if a.has.length}<span>{t('meals.kitchen.has', { dishes: a.has.join(', ') })}</span>{/if}
						{#if a.changed}<span>{t('meals.kitchen.addedLate')}</span>{/if}
					</div>
					{#if a.conflicts.length}<StatusBadge tone="danger">{t('meals.kitchen.badge.conflict')}</StatusBadge>
					{:else if a.unrecorded.length}<StatusBadge tone="warning">{t('meals.kitchen.badge.check')}</StatusBadge>{/if}
				</li>
			{/each}
			{#if meal.notAsked.length}
				<li>
					<div class="text">
						<b>{t(unaskedCount(meal) === 1 ? 'meals.kitchen.notAsked1' : 'meals.kitchen.notAsked', { n: unaskedCount(meal) })}</b>
						<span>{t('meals.kitchen.askFirst', { rooms: meal.notAsked.map((r) => `${roomName(r.room)} (${r.guests})`).join(', ') })}</span>
					</div>
					<StatusBadge tone="warning">{t('meals.kitchen.badge.notAsked')}</StatusBadge>
				</li>
			{/if}
			{#if !meal.allergies.length}<li>{t('meals.kitchen.noAllergies', { n: meal.asked })}</li>{/if}
		</ul>
		<p>{t('meals.kitchen.unverified')}</p>
	</Section>
{/if}

{#if cooked.length}
	<Section title={t('meals.kitchen.toCook')}>
		<ul>
			{#each cooked as d (d.name)}
				<li class="dish">
					<button type="button" aria-expanded={open === d.name} onclick={() => (open = open === d.name ? '' : d.name)}>
						<span class="qty">{d.included + d.ordered}</span>
						<span class="text">
							<b>{d.name}</b>
							<span>{t('meals.kitchen.split', { included: d.included, ordered: d.ordered })}</span>
							<span>{d.allergensRecorded ? allergenList(d.allergens) || t('meals.dishes.none') : t('meals.dishes.notRecorded')}</span>
						</span>
					</button>
					{#if open === d.name}
						<ul class="rooms">
							{#each d.rooms.filter((r) => r.included + r.ordered > 0) as r (r.room)}<li>{t(r.room ? 'meals.kitchen.roomCount' : 'meals.kitchen.noRoomCount', { room: r.room, n: r.included + r.ordered })}</li>{/each}
						</ul>
					{/if}
				</li>
			{/each}
		</ul>
	</Section>
{:else}
	<EmptyState title={t('meals.kitchen.nothing', { slot })}
		text={meal.next ? t('meals.kitchen.next', { slot: t(`meals.slot.${meal.next.slot}`), date: formatDay(meal.next.date), n: meal.next.portions }) : undefined}>
		{#snippet action()}{#if canOrders}<Button variant="secondary" href="/meals/orders">{t('meals.orders.title')}</Button>{/if}{/snippet}
	</EmptyState>
{/if}

{#if meal.waiting}
	<Section title={t('meals.kitchen.waiting', { n: meal.waiting })}>
		<ul>
			{#each waiting as d (d.name)}<li>{t('meals.kitchen.waitingDish', { dish: d.name, n: d.waiting, rooms: d.rooms.filter((r) => r.waiting > 0).map((r) => roomName(r.room)).join(', ') })}</li>{/each}
		</ul>
	</Section>
{/if}

<style>
	ul {
		margin: 0;
		padding: 0;
		list-style: none;
	}
	li {
		display: flex;
		flex-wrap: wrap;
		align-items: flex-start;
		justify-content: space-between;
		gap: var(--gap-related);
		padding-block: var(--space-2);
	}
	li + li {
		border-block-start: var(--border-width) solid var(--color-divider);
	}
	.text {
		flex: 1;
		display: flex;
		flex-direction: column;
		min-inline-size: 0;
		overflow-wrap: anywhere;
	}
	.dish {
		flex-direction: column;
		align-items: stretch;
	}
	button {
		display: flex;
		align-items: center;
		gap: var(--gap-group);
		min-block-size: var(--control-height-tall);
		padding: 0;
		border: 0;
		background: transparent;
		color: var(--color-text);
		font: var(--font-body);
		text-align: start;
		cursor: pointer;
	}
	button:focus-visible {
		outline: var(--border-width-strong) solid var(--color-focus);
	}
	button b {
		font: var(--font-title);
	}
	.qty {
		min-inline-size: 2.5ch;
		font: var(--font-display);
		font-variant-numeric: tabular-nums;
		text-align: end;
	}
	p {
		margin: 0;
		color: var(--color-text-muted);
	}
	.notice {
		display: block;
	}
</style>
