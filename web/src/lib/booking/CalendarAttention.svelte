<script lang="ts">
	import { notReadyText } from '#lib/alerts/alertText.ts';
	import { formatMoney } from '#lib/booking/money.ts';
	import type { CalendarData } from '#lib/booking/types.ts';
	import { t } from '#lib/i18n.ts';
	import { buildToday, type Reason } from '#lib/today/today.ts';
	import Button from '#lib/ui/Button.svelte';

	// What the desk must look at first on the calendar: arrivals without a room, a room that is not ready, a balance owed (docs/personas.md).
	let { data, today, onopen }: { data: CalendarData; today: string; onopen: (reservationId: string) => void } = $props();
	const SHOW = 1;

	const rows = $derived(buildToday(data, [], today, new Date()).needs.filter((n) => n.reasons.some((r) => r.kind !== 'waiting')));
	const text = (r: Reason, currency: string) =>
		r.kind === 'no_room' ? t('today.noRoom') : r.kind === 'owes' || r.kind === 'leaves_owing' ? t('today.owes', { amount: formatMoney(r.amount, currency) }) : r.kind === 'not_ready' ? notReadyText(r.room, r.state) : '';
</script>

<section class="strip" aria-label={t('calendar.attention')}>
	{#if rows.length === 0}
		<p class="muted">{t('calendar.attentionNone')}</p>
	{:else}
		<h2>{t('calendar.attentionTitle', { count: rows.length })}</h2>
		<ul>
			{#each rows.slice(0, SHOW) as n (n.reservationId)}
				<li>
					<span><strong>{n.guest}</strong> {n.reasons.filter((r) => r.kind !== 'waiting').map((r) => text(r, n.stay?.currency ?? 'VND')).join(' ')}</span>
					<Button variant="secondary" onclick={() => onopen(n.reservationId)}>{t('calendar.attentionOpen')}</Button>
				</li>
			{/each}
		</ul>
		{#if rows.length > SHOW}<p class="muted">{t('calendar.attentionMore', { count: rows.length - SHOW })}</p>{/if}
	{/if}
</section>

<style>
	.strip { display: flex; flex-wrap: wrap; align-items: center; gap: var(--space-2) var(--space-4); padding: var(--space-3) var(--space-4); border: var(--border-width) solid var(--color-status-warning-border); border-radius: var(--radius-card); background: var(--color-status-warning-bg); }
	h2 { margin: 0; font: var(--font-heading); }
	ul { list-style: none; margin: 0; padding: 0; display: flex; flex: 1; min-inline-size: var(--attention-min); flex-direction: column; gap: var(--space-2); }
	li { display: flex; flex-wrap: wrap; align-items: center; justify-content: space-between; gap: var(--gap-related, var(--space-3)); }
	li strong { display: block; }
	li span { min-inline-size: 0; flex: 1; }
	.muted { margin: 0; color: var(--color-text-muted); }
</style>
