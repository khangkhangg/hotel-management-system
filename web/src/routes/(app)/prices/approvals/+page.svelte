<script lang="ts">
	import { api, errorText } from '#lib/api.ts';
	import { t } from '#lib/i18n.ts';
	import { signedMoney } from '#lib/prices/grid.ts';
	import { session } from '#lib/session.svelte.ts';
	import Button from '#lib/ui/Button.svelte';
	import DataTable from '#lib/ui/DataTable.svelte';
	import EmptyState from '#lib/ui/EmptyState.svelte';
	import LoadState from '#lib/ui/LoadState.svelte';
	import PageHeader from '#lib/ui/PageHeader.svelte';
	import PanelSection from '#lib/ui/PanelSection.svelte';
	import SidePanel from '#lib/ui/SidePanel.svelte';
	import StatusBadge from '#lib/ui/StatusBadge.svelte';
	import { toasts } from '#lib/ui/toast.svelte.ts';

	type Reason = { label: string; value: string; note: string };
	type Suggestion = {
		id: string;
		title: string;
		target: string;
		change: Record<string, unknown>;
		reason: Reason[];
		expectedEffect: number;
		risk: 'safe' | 'check';
		confidence: 'high' | 'medium' | 'low';
	};

	const currency = $derived(session.currency);
	const tone = { high: 'success', medium: 'warning', low: 'neutral' } as const;

	let items = $state<Suggestion[]>([]);
	let selected = $state<Suggestion | null>(null);
	let open = $state(false);
	let message = $state('');
	let problem = $state('');
	let busy = $state(false);
	let loaded = $state(false);

	const safe = $derived(items.filter((s) => s.risk === 'safe'));

	async function load() {
		try {
			message = '';
			items = await api.get<Suggestion[]>('/api/suggestions');
			loaded = true;
		} catch (e) {
			message = errorText(e);
		}
	}

	$effect(() => {
		load();
	});

	// Runs one change to the list, then shows the list as it now is. A failure (someone else
	// decided first, say) is shown and the list is reloaded so the row is gone or current.
	async function run(f: () => Promise<void>) {
		busy = true;
		problem = '';
		try {
			await f();
		} catch (e) {
			problem = errorText(e);
		} finally {
			open = false;
			await load();
			busy = false;
		}
	}

	const undo = (ids: string[]) =>
		run(async () => {
			await Promise.all(ids.map((id) => api.post(`/api/suggestions/${id}/undo`, {})));
			toasts.show(t('approvals.undone'));
		});

	const undoAction = (ids: string[]) => ({ undo: { label: t('common.undo'), run: () => undo(ids) } });

	const decide = (s: Suggestion, action: 'approve' | 'reject') =>
		run(async () => {
			await api.post(`/api/suggestions/${s.id}/${action}`, {});
			toasts.show(t(action === 'approve' ? 'approvals.approved' : 'approvals.rejected', { title: s.title }), action === 'approve' ? undoAction([s.id]) : {});
		});

	const approveSafe = () =>
		run(async () => {
			const r = await api.post<{ approved: string[]; left: string[] }>('/api/suggestions/approve-safe', { ids: safe.map((s) => s.id) });
			if (r.approved.length === 0) return;
			const text = r.left.length ? t('approvals.batchLeft', { n: r.approved.length, left: r.left.length }) : t('approvals.batchDone', { n: r.approved.length });
			toasts.show(text, undoAction(r.approved));
		});

	const changeText = (c: Record<string, unknown>) =>
		'from' in c && 'to' in c ? t('approvals.changeFromTo', { from: String(c.from), to: String(c.to) }) : Object.entries(c).map(([k, v]) => `${k}: ${v}`).join(', ');

	const columns = [
		{ id: 'title', label: t('approvals.colTitle'), value: (s: Suggestion) => s.title, priority: 'main' as const },
		{ id: 'change', label: t('approvals.colChange'), value: (s: Suggestion) => changeText(s.change), priority: 'detail' as const },
		{ id: 'effect', label: t('approvals.colEffect'), value: (s: Suggestion) => signedMoney(s.expectedEffect, currency), priority: 'status' as const, align: 'end' as const },
		{ id: 'confidence', label: t('approvals.colConfidence'), value: (s: Suggestion) => t(`approvals.confidence.${s.confidence}`), priority: 'detail' as const },
		{ id: 'action', label: t('approvals.colAction'), value: () => '', priority: 'status' as const, align: 'end' as const, hideLabel: true }
	];
</script>

<svelte:head><title>{t('approvals.title')} · {t('app.name')}</title></svelte:head>

<PageHeader title={t('approvals.title')} note={t('approvals.note')}>
	{#snippet primary()}
		{#if safe.length}
			<Button icon="check" disabled={busy} onclick={approveSafe}>{t(safe.length === 1 ? 'approvals.approveSafeOne' : 'approvals.approveSafe', { n: safe.length })}</Button>
		{/if}
	{/snippet}
</PageHeader>

<LoadState {loaded} {message} what={t('approvals.title')} onretry={load} />

{#if problem}<p class="notice danger" role="alert">{problem}</p>{/if}

{#if loaded}
	{#if items.length === 0}
		<EmptyState title={t('approvals.emptyTitle')} text={t('approvals.empty')}>
			{#snippet action()}<Button href="/prices/rates" variant="secondary">{t('suggest.emptyAction')}</Button>{/snippet}
		</EmptyState>
	{:else}
		<DataTable label={t('approvals.list')} rows={items} {columns} rowKey={(s) => s.id} onopen={(s) => ((selected = s), (open = true))}>
			{#snippet cell(s, column)}
				{#if column.id === 'title'}
					<strong>{s.title}</strong>
					{#if s.risk === 'check'}<StatusBadge tone="warning">{t('approvals.riskCheck')}</StatusBadge>{/if}
				{:else if column.id === 'confidence'}
					<StatusBadge tone={tone[s.confidence]}>{column.value(s)}</StatusBadge>
				{:else if column.id === 'action'}
					<Button variant="secondary" disabled={busy} onclick={() => decide(s, 'approve')}>{t('approvals.approve')} <span class="visually-hidden">{s.title}</span></Button>
				{:else}
					{column.value(s)}
				{/if}
			{/snippet}
		</DataTable>
	{/if}
{/if}

<SidePanel title={t('approvals.why')} bind:open onclose={() => (selected = null)}>
	{#if selected}
		{@const s = selected}
		<PanelSection title={s.title}>
			<p class="lead">{changeText(s.change)} · {signedMoney(s.expectedEffect, currency)}</p>
			<dl class="reasons">
				{#each s.reason as r (r.label)}
					<dt>{r.label}</dt>
					<dd><strong>{r.value}</strong>{#if r.note}<span class="note">{r.note}</span>{/if}</dd>
				{/each}
			</dl>
		</PanelSection>
	{/if}
	{#snippet actions()}
		{#if selected}
			{@const s = selected}
			<Button disabled={busy} onclick={() => decide(s, 'approve')}>{t('approvals.approve')}</Button>
			<Button variant="secondary" disabled={busy} onclick={() => decide(s, 'reject')}>{t('approvals.reject')}</Button>
		{/if}
	{/snippet}
</SidePanel>

<style>
	.lead {
		margin: 0;
		font: var(--font-body);
	}
	.reasons {
		display: grid;
		grid-template-columns: max-content 1fr;
		gap: var(--gap-related) var(--gap-group);
		margin: 0;
	}
	.reasons dt {
		color: var(--color-text-muted);
		font: var(--font-caption);
	}
	.reasons dd {
		margin: 0;
		display: flex;
		flex-direction: column;
		font: var(--font-body);
	}
	.note {
		color: var(--color-text-muted);
		font: var(--font-caption);
	}
</style>
