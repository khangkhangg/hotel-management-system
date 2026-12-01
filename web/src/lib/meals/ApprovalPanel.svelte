<script lang="ts">
	import { api, errorText } from '#lib/api.ts';
	import { formatDay } from '#lib/booking/dates.ts';
	import { formatMoney } from '#lib/booking/money.ts';
	import { t } from '#lib/i18n.ts';
	import { when } from '#lib/meals/approvals.ts';
	import { session } from '#lib/session.svelte.ts';
	import Button from '#lib/ui/Button.svelte';
	import Field from '#lib/ui/Field.svelte';
	import SidePanel from '#lib/ui/SidePanel.svelte';

	// eslint-disable-next-line @typescript-eslint/no-explicit-any
	export type Approval = { id: string; kind: 'purchase' | 'large_order' | 'dish_cost' | 'margin'; askedBy: string; askedAt: string; decideBy: string; lapsesAt?: string | null; thenTo: string; passed: boolean; figures: Record<string, any> };
	type Props = { approval: Approval; title: string; onclose: () => void; ondone: () => void };
	let { approval, title, onclose, ondone }: Props = $props();

	let reason = $state('');
	let failed = $state('');
	let busy = $state(false);
	const f = $derived(approval.figures);
	const money = (n: number) => formatMoney(n, session.currency);

	// the reason for asking, as pairs of what it is and the figure
	const facts = $derived.by((): [string, string][] => {
		const row = (key: string, value: string): [string, string] => [t(`meals.approval.${key}`), value];
		if (approval.kind === 'purchase')
			return [
				row('list', t('meals.approval.listValue', { from: formatDay(f.from), to: formatDay(f.to), n: f.lines })),
				row('total', money(f.total)),
				...(f.budget != null && f.rule === 'over_budget' ? [row('budget', money(f.budget)), row('spent', money(f.spent)), row('left', money(f.budget - f.spent)), row('after', money(f.budget - f.spent - f.total))] : [row(`spent_${f.period}`, money(f.spent)), row('limit', money(f.limit))])
			];
		if (approval.kind === 'large_order')
			return [
				row('order', t('meals.approval.orderValue', { guest: f.guest, room: f.room, date: formatDay(f.date), portions: f.portions, name: f.name })),
				row('sales', money(f.sales)),
				...(f.cost != null ? [row('cost', money(f.cost)), row('margin', money(f.sales - f.cost))] : []),
				row(`limit_${f.period}`, f.byPortions ? t('meals.approval.portions', { n: f.limit }) : money(f.limit))
			];
		if (approval.kind === 'dish_cost') return [row('was', money(f.before)), row('now', money(f.after)), row('move', `${f.percent}%`)];
		return [...(f.oldPrice != null ? [row('oldPrice', money(f.oldPrice))] : []), row('newPrice', money(f.price)), row('cost', money(f.cost)), row('margin', `${f.marginPct}%`), row('floor', `${f.floor}%`)];
	});
	const effects = $derived(
		approval.kind === 'purchase'
			? [t('meals.approval.buyNow', { now: money(f.buyNow), wait: money(f.wait) }), t('meals.approval.ifApproved.purchase', { total: money(f.total) })]
			: [t(`meals.approval.meanwhile.${approval.kind}`), t(`meals.approval.ifApproved.${approval.kind}`)]
	);
	const links = { purchase: '/meals/buy', large_order: '/meals/orders', dish_cost: '/meals/dishes', margin: '/extras' } as const;
	const approveLabel = $derived(
		approval.kind === 'purchase' ? t('meals.approval.approveAmount', { amount: money(f.total) }) : approval.kind === 'large_order' ? t('meals.approval.approvePortions', { n: f.portions, name: f.name }) : t('meals.approval.approve')
	);

	async function decide(action: 'approve' | 'reject') {
		failed = '';
		if (action === 'reject' && !reason.trim()) {
			failed = t('meals.approval.needReason');
			return;
		}
		busy = true;
		try {
			await api.post(`/api/meals/approvals/${approval.id}/${action}`, { reason });
			ondone();
		} catch (e) {
			failed = errorText(e);
		} finally {
			busy = false;
		}
	}
</script>

<SidePanel {title} open {onclose} dirty={!!reason}>
	<p class="muted">{t('meals.approval.askedBy', { name: approval.askedBy, when: when(approval.askedAt) })}</p>
	<dl>
		{#each facts as [label, value] (label)}<dt>{label}</dt><dd>{value}</dd>{/each}
	</dl>
	<h3>{t('meals.approval.nowTitle')}</h3>
	<p>{effects[0]}</p>
	<h3>{t('meals.approval.ifTitle')}</h3>
	<p>{effects[1]}</p>
	<p>{approval.thenTo && !approval.passed ? t('meals.approval.decideThen', { when: when(approval.decideBy), name: approval.thenTo }) : t('meals.approval.decide', { when: when(approval.decideBy) })}</p>
	{#if approval.lapsesAt}<p>{t('meals.approval.lapses', { when: when(approval.lapsesAt) })}</p>{/if}
	<a href={links[approval.kind]}>{t(`meals.approval.open.${approval.kind}`)}</a>
	<Field label={t('meals.approval.reason')} bind:value={reason} />
	{#if failed}<p class="failed" role="alert">{failed}</p>{/if}
	{#snippet actions()}
		<Button variant="secondary" disabled={busy} onclick={() => decide('reject')}>{t('meals.approval.reject')}</Button>
		<Button disabled={busy} onclick={() => decide('approve')}>{approveLabel}</Button>
	{/snippet}
</SidePanel>

<style>
	p, h3, dl, dd { margin: 0; }
	h3 { font: var(--font-title); }
	dl { display: grid; grid-template-columns: auto 1fr; gap: var(--space-2) var(--space-3); }
	dd { text-align: end; }
	a { display: inline-flex; align-items: center; min-block-size: var(--control-height); }
	.muted { color: var(--color-text-muted); }
	.failed { color: var(--color-status-danger-fg); }
</style>
