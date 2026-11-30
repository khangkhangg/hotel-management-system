<script lang="ts">
	import { goto } from '$app/navigation';
	import { formatMoney } from '#lib/booking/money.ts';
	import { t } from '#lib/i18n.ts';
	import { session } from '#lib/session.svelte.ts';
	import { waitText, type Item } from '#lib/team/team.ts';
	import Button from '#lib/ui/Button.svelte';
	import DataTable from '#lib/ui/DataTable.svelte';
	import Section from '#lib/ui/Section.svelte';

	// The decisions of one role: a short list first, then "Show all". Each row opens the screen that owns the decision.
	// onpick answers true when the page opens the row in a panel of its own; otherwise the row goes to the screen that owns it.
	let { items, limit = 5, onpick }: { items: Item[]; limit?: number; onpick?: (i: Item) => boolean } = $props();

	let all = $state(false);
	const shown = $derived(all ? items : items.slice(0, limit));
	const where: Record<string, string> = { refund: '/money/payments', price_exception: '/prices/suggestions', risky_booking: '/risk', review_reply: '/reviews', alert: '/inbox', channel_sync: '/setup/channels' };
	const label = (kind: string) => (['refund', 'price_exception', 'risky_booking', 'review_reply'].includes(kind) ? t(`today.open.${kind}`) : t('today.open.other'));
	const detail = (i: Item) => (i as Item & { detail?: string }).detail ?? '';

	const columns = [
		{ id: 'what', label: t('today.col.what'), value: (i: Item) => i.subject, priority: 'main' as const },
		{ id: 'why', label: t('today.col.why'), value: detail, priority: 'detail' as const },
		{ id: 'waiting', label: t('today.col.waiting'), value: (i: Item) => waitText(i.waitingMinutes), priority: 'status' as const },
		{ id: 'effect', label: t('today.col.effect'), value: (i: Item) => (i.money ? formatMoney(i.money, session.currency) : t('today.effectNone')), priority: 'detail' as const, align: 'end' as const },
		{ id: 'actions', label: t('staff.col.actions'), value: () => '', priority: 'detail' as const, align: 'end' as const, hideLabel: true }
	];
	const open = (i: Item) => (onpick?.(i) ? undefined : goto(where[i.kind] ?? '/'));
</script>

<div data-block="needs">
	<Section title={t('today.needsYouTitle', { count: items.length })}>
		{#if items.length === 0}
			<p class="muted">{t('today.nothingNeedsYou')}</p>
		{:else}
			<DataTable label={t('today.needsYouTitle', { count: items.length })} rows={shown} rowKey={(i) => i.kind + i.id} {columns}>
				{#snippet cell(i, column)}
					{#if column.id === 'actions'}
						<span class="row-actions"><Button variant="secondary" onclick={() => open(i)}>{label(i.kind)}</Button></span>
					{:else}
						{column.value(i)}
					{/if}
				{/snippet}
			</DataTable>
			{#if items.length > limit && !all}
				<Button variant="quiet" onclick={() => (all = true)}>{t('today.showAll', { count: items.length })}</Button>
			{/if}
		{/if}
	</Section>
</div>

<style>
	.muted { color: var(--color-text-muted); margin: 0; }
	.row-actions { display: inline-flex; justify-content: end; }
</style>
