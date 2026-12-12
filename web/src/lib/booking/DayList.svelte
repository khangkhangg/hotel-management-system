<script lang="ts">
	import { t } from '#lib/i18n.ts';
	import Button from '#lib/ui/Button.svelte';
	import EmptyState from '#lib/ui/EmptyState.svelte';
	import SkeletonRows from '#lib/ui/SkeletonRows.svelte';
	import StatusBadge from '#lib/ui/StatusBadge.svelte';
	import { addDays, formatDay, weekday } from './dates.ts';
	import { blockedRooms, dayRows, freeRooms, roomRanges } from './dayRows.ts';
	import { formatMoney } from './money.ts';
	import type { Block, Room, Stay } from './types.ts';

	type Props = { day: string; today: string; rooms: Room[]; stays: Stay[]; blocks?: Block[]; loaded: boolean; onpick: (stay: Stay) => void; onday: (day: string) => void };
	let { day, today, rooms, stays, blocks = [], loaded, onpick, onday }: Props = $props();

	const tones = { pending: 'warning', confirmed: 'info', checked_in: 'success', checked_out: 'neutral', cancelled: 'neutral', no_show: 'danger' } as const;
	const rows = $derived(dayRows(rooms, stays, day, today));
	const free = $derived(freeRooms(rooms, stays, day, blocks));
	const blocked = $derived(blockedRooms(rooms, blocks, day));
</script>

<section class="day" aria-label={t('dayList.label')}>
	<div class="bar">
		<Button variant="quiet" icon="left" iconOnly onclick={() => onday(addDays(day, -1))}>{t('dayList.previous')}</Button>
		<Button variant="secondary" onclick={() => onday(today)}>{t('calendar.today')}</Button>
		<Button variant="quiet" icon="right" iconOnly onclick={() => onday(addDays(day, 1))}>{t('dayList.next')}</Button>
		<h2>{weekday(day)} {formatDay(day)}</h2>
	</div>

	{#if !loaded}
		<SkeletonRows />
	{:else if rows.length === 0}
		<EmptyState title={t('dayList.emptyTitle')} text={t('dayList.emptyText')} />
	{:else}
		<ul>
			{#each rows as r (r.stay.id)}
				<li>
					<button type="button" onclick={() => onpick(r.stay)}>
						<strong class="room">{r.room}</strong>
						<span class="who">
							<span class="name">{r.stay.guestName}</span>{#if r.stay.needsRegistration}<StatusBadge tone="warning">{t('today.noRegistration')}</StatusBadge>{/if}
							<span class="muted">
								{t('dayList.' + r.kind)}{#if r.stay.balance}. <span class="owed">{t('dayList.owes', { amount: formatMoney(r.stay.balance, r.stay.currency) })}</span>{/if}
							</span>
						</span>
						<StatusBadge tone={tones[r.stay.status]}>{t('dayList.status.' + r.stay.status)}</StatusBadge>
					</button>
				</li>
			{/each}
		</ul>
	{/if}

	{#if loaded}
		{#if blocked.length}<p class="muted">{t('dayList.blocked', { rooms: roomRanges(blocked) })}</p>{/if}
		<p class="muted">{free.length ? t('dayList.free', { rooms: roomRanges(free) }) : t('dayList.noneFree')}</p>
	{/if}
</section>

<style>
	.day {
		display: flex;
		flex-direction: column;
		gap: var(--gap-section);
	}
	.bar {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: var(--gap-related);
	}
	h2 {
		margin: 0;
		margin-inline-start: var(--gap-related);
		font: var(--font-heading);
	}
	ul {
		list-style: none;
		margin: 0;
		padding: 0;
		border: var(--border-width) solid var(--color-border);
		border-radius: var(--radius-card);
		background: var(--color-surface);
		overflow: hidden;
	}
	li + li {
		border-block-start: var(--border-width) solid var(--color-divider);
	}
	button {
		display: grid;
		grid-template-columns: calc(var(--space-8) + var(--space-2)) 1fr auto;
		align-items: center;
		gap: var(--gap-group);
		inline-size: 100%;
		min-block-size: var(--control-height);
		padding: var(--space-3) var(--pad-control-x);
		border: 0;
		background: transparent;
		color: var(--color-text);
		font: var(--font-body);
		text-align: start;
		cursor: pointer;
	}
	button:focus-visible {
		outline: var(--border-width-strong) solid var(--color-focus);
		outline-offset: calc(-1 * var(--border-width-strong));
	}
	.room {
		font: var(--font-heading);
	}
	.who {
		display: flex;
		flex-direction: column;
		min-inline-size: 0;
	}
	.name {
		font: var(--font-body-strong);
	}
	.owed { display: inline-block; }
	/* On a phone the status word goes under the name, which leaves the name and amount the width. */
	@media (width < 640px) {
		button { grid-template-columns: calc(var(--space-8) + var(--space-2)) 1fr; row-gap: var(--gap-related); }
		.room { grid-row: span 2; }
		button > :global(:last-child) { justify-self: start; }
	}
	.muted {
		margin: 0;
		color: var(--color-text-muted);
		font: var(--font-caption);
	}
</style>
