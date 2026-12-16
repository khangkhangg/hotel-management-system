<script lang="ts">
	import { engineText } from '#lib/prices/engineText.ts';
	import { localDates } from '#lib/booking/dates.ts';
	import { api, errorText } from '#lib/api.ts';
	import { t } from '#lib/i18n.ts';
	import { byRoom, fromTo, match, reasonLine, shortMoney, signedShort, split, sumEffect, type Sug } from '#lib/prices/suggestions.ts';
	import { session } from '#lib/session.svelte.ts';
	import Button from '#lib/ui/Button.svelte';
	import Checkbox from '#lib/ui/Checkbox.svelte';
	import DataTable from '#lib/ui/DataTable.svelte';
	import EmptyState from '#lib/ui/EmptyState.svelte';
	import LoadState from '#lib/ui/LoadState.svelte';
	import MoreMenu from '#lib/ui/MoreMenu.svelte';
	import PageHeader from '#lib/ui/PageHeader.svelte';
	import PanelSection from '#lib/ui/PanelSection.svelte';
	import SearchBox from '#lib/ui/SearchBox.svelte';
	import Select from '#lib/ui/Select.svelte';
	import Section from '#lib/ui/Section.svelte';
	import SidePanel from '#lib/ui/SidePanel.svelte';
	import StatusBadge from '#lib/ui/StatusBadge.svelte';
	import { toasts } from '#lib/ui/toast.svelte.ts';

	const PAGE = 25;
	const currency = $derived(session.currency);
	const canApprove = $derived(session.effectiveRole === 'owner' || session.effectiveRole === 'manager');
	const tone = { high: 'success', medium: 'warning', low: 'neutral' } as const;

	let items = $state<Sug[]>([]);
	let loaded = $state(false);
	let message = $state('');
	let problem = $state('');
	let busy = $state(false);
	let q = $state('');
	let picked = $state<Record<string, boolean>>({});
	let selected = $state<Sug | null>(null);
	let open = $state(false);
	let safeShown = $state(PAGE);
	let checkShown = $state(PAGE);

	let room = $state('');
	const rooms = $derived(byRoom(match(items, q)));
	const found = $derived(byRoom(match(items, q), room).list);
	const groups = $derived(split(found));
	const all = $derived(split(items));
	const pickedList = $derived(groups.safe.filter((s) => picked[s.id]));
	const eff = (n: number) => signedShort(n, currency);

	async function load() {
		try {
			message = '';
			items = await api.get<Sug[]>('/api/suggestions');
			picked = {};
			loaded = true;
		} catch (e) {
			message = errorText(e);
		}
	}

	$effect(() => {
		// The Rates button says "Check n suggested prices" while the morning queue is empty; arriving from it works them out once
		void load().then(() => {
			if (items.length || !new URLSearchParams(location.search).has('check')) return;
			history.replaceState(null, '', location.pathname);
			void run(async () => { await api.post('/api/pricing/engine/run', {}); });
		});
	});

	// One change, then the list as it is now. A failure (someone decided first) is shown and the list reloads.
	async function run(f: () => Promise<void>) {
		busy = true;
		problem = '';
		try {
			await f();
		} catch (e) {
			problem = errorText(e);
		} finally {
			busy = false;
			open = false;
			await load();
		}
	}

	const undoAction = (ids: string[]) => ({
		undo: {
			label: t('common.undo'),
			run: () =>
				run(async () => {
					await Promise.all(ids.map((id) => api.post(`/api/suggestions/${id}/undo`, {})));
					toasts.show(t('pe.undone'));
				})
		}
	});

	const day = (s: Sug) => localDates(s.title).split(', ').slice(1).join(', ');

	const apply = (s: Sug) =>
		run(async () => {
			await api.post(`/api/suggestions/${s.id}/approve`, {});
			toasts.show(t('pe.applied', { day: day(s) || s.title }), undoAction([s.id]));
		});

	const ignore = (s: Sug) =>
		run(async () => {
			await api.post(`/api/suggestions/${s.id}/reject`, {});
			toasts.show(t('pe.ignored', { title: localDates(s.title) }));
		});

	const askOwner = (s: Sug) =>
		run(async () => {
			await api.post(`/api/pricing/engine/${s.id}/ask-owner`, {});
			toasts.show(t('pe.asked', { title: localDates(s.title) }));
		});

	const applyMany = (list: Sug[]) =>
		run(async () => {
			const r = await api.post<{ approved: string[]; left: string[] }>('/api/suggestions/approve-safe', { ids: list.map((s) => s.id) });
			if (r.approved.length) toasts.show(r.left.length ? t('pe.appliedSomeLeft', { n: r.approved.length, left: r.left.length }) : t('pe.appliedMany', { n: r.approved.length }), undoAction(r.approved));
		});

	const col = (id: string, label: string, value: (s: Sug) => string, priority: 'main' | 'status' | 'detail' | 'extra', align?: 'end') => ({ id, label, value, priority, align });
	const common = [
		col('what', t('pe.colWhat'), (s) => localDates(s.title), 'main'),
		col('now', t('pe.colNow'), (s) => { const { from } = fromTo(s.change); return from == null ? '' : shortMoney(from, currency); }, 'detail', 'end'),
		col('to', t('pe.colSuggested'), (s) => { const { to } = fromTo(s.change); return to == null ? '' : shortMoney(to, currency); }, 'detail', 'end')
	];
	const tail = [
		col('effect', t('pe.colEffect'), (s) => eff(s.expectedEffect), 'detail', 'end'),
		col('confidence', t('pe.colConfidence'), (s) => t(`approvals.confidence.${s.confidence}`), 'extra'),
		col('reason', t('pe.colReason'), reasonLine, 'extra')
	];
	const safeColumns = [
		col('pick', t('pe.colPick'), () => '', 'extra'),
		...common,
		col('change', t('pe.colChange'), (s) => { const { from, to } = fromTo(s.change); return from == null || to == null ? '' : signedShort(to - from, currency); }, 'extra', 'end'),
		...tail,
		col('action', t('pe.colAction'), () => '', 'status', 'end')
	].map((c) => (c.id === 'pick' || c.id === 'action' ? { ...c, hideLabel: true } : c));
	const checkColumns = [...common, ...tail, col('limit', t('pe.colLimit'), (s) => engineText(String(s.change.limit ?? '')), 'detail'), col('action', t('pe.colAction'), () => '', 'status', 'end')].map((c) => (c.id === 'action' ? { ...c, hideLabel: true } : c));

	const parts = (s: Sug) => (Array.isArray(s.change.parts) ? (s.change.parts as { label: string; amount: number }[]) : []);
	const left = (s: Sug) => Number(s.change.left ?? 0);
	const rowMenu = (s: Sug) => [
		{ label: t('pe.editPrice'), onclick: () => { location.href = '/prices/rates'; } },
		{ label: t('pe.ignore'), onclick: () => ignore(s) }
	];
	const openRow = (s: Sug) => { selected = s; open = true; };
	const noteAsked = (s: Sug) => Boolean(s.change.askedBy);
</script>

<svelte:head><title>{t('pe.title')} · {t('app.name')}</title></svelte:head>

<PageHeader
	title={loaded && items.length ? t('pe.titleCount', { n: items.length }) : t('pe.title')}
	note={loaded && items.length ? t('pe.note', { n: items.length, effect: eff(sumEffect(items)), m: all.check.length, meffect: eff(sumEffect(all.check)), currency }) : t('pe.noteEmpty')}
>
	{#snippet primary()}
		{#if loaded && all.safe.length}
			<Button icon="check" disabled={busy} onclick={() => applyMany(all.safe)}>{all.safe.length === 1 ? t('pe.applySafeOne', { effect: eff(sumEffect(all.safe)) }) : t('pe.applySafe', { n: all.safe.length, effect: eff(sumEffect(all.safe)) })}</Button>
		{/if}
	{/snippet}
</PageHeader>

<LoadState {loaded} {message} what={t('pe.title')} onretry={load} />
{#if problem && problem !== message}<p class="notice danger" role="alert">{problem}</p>{/if}

{#if loaded}
	{#if items.length === 0}
		<EmptyState title={t('pe.emptyTitle')} text={t('pe.empty')}>
			{#snippet action()}<Button variant="secondary" disabled={busy} onclick={() => run(async () => { await api.post('/api/pricing/engine/run', {}); })}>{t('pe.checkNow')}</Button>{/snippet}
		</EmptyState>
	{:else}
		<p class="more"><Button variant="secondary" href="/prices/suggestions/limits">{t('pe.limitsLink')}</Button></p>
		<SearchBox label={t('pe.search')} bind:value={q} />
		{#if rooms.length > 1}<Select label={t('pe.room')} bind:value={room} options={[{ id: '', label: t('pe.roomAll', { n: rooms.reduce((a, g) => a + g.n, 0) }) }, ...rooms.map((g) => ({ id: g.id, label: `${g.id} (${g.n})` }))]} />{/if}
		{#if pickedList.length}
			<div class="bar" role="status">
				<span>{t('pe.selected', { n: pickedList.length })}</span>
				<Button disabled={busy} onclick={() => applyMany(pickedList)}>{pickedList.length === 1 ? t('pe.applyOne', { effect: eff(sumEffect(pickedList)) }) : t('pe.applyN', { n: pickedList.length, effect: eff(sumEffect(pickedList)) })}</Button>
				<Button variant="quiet" onclick={() => (picked = {})}>{t('pe.clear')}</Button>
			</div>
		{/if}

		<Section title={t('pe.safeTitle', { n: groups.safe.length })}>
			{#if groups.safe.length === 0}
				<p class="none">{t('pe.noneSafe')}</p>
			{:else}
				<DataTable labelled label={t('pe.safeTitle', { n: groups.safe.length })} rows={groups.safe.slice(0, safeShown)} columns={safeColumns} rowKey={(s) => s.id} onopen={openRow} marked={open ? selected?.id : undefined}>
					{#snippet cell(s, column)}
						{#if column.id === 'pick'}
							<Checkbox hideLabel label={t('pe.select', { title: localDates(s.title) })} bind:checked={() => !!picked[s.id], (v) => (picked[s.id] = v)} />
						{:else if column.id === 'action'}
							<span class="actions"><Button variant="secondary" disabled={busy} onclick={() => apply(s)}>{t('pe.apply')}<span class="visually-hidden"> {localDates(s.title)}</span></Button><MoreMenu label={t('pe.more', { title: localDates(s.title) })} items={rowMenu(s)} /></span>
						{:else if column.id === 'confidence'}
							<StatusBadge tone={tone[s.confidence]}>{column.value(s)}</StatusBadge>
						{:else}
							{column.value(s)}
						{/if}
					{/snippet}
				</DataTable>
				{#if groups.safe.length > safeShown}<Button variant="quiet" onclick={() => (safeShown += PAGE)}>{t('pe.showMore', { n: groups.safe.length - safeShown })}</Button>{/if}
			{/if}
		</Section>

		<Section title={t('pe.checkTitle', { n: groups.check.length })} note={canApprove ? t('pe.checkNoteOwner') : t('pe.checkNote')}>
			{#if groups.check.length === 0}
				<p class="none">{t('pe.noneCheck')}</p>
			{:else}
				<DataTable labelled label={t('pe.checkTitle', { n: groups.check.length })} rows={groups.check.slice(0, checkShown)} columns={checkColumns} rowKey={(s) => s.id} onopen={openRow} marked={open ? selected?.id : undefined}>
					{#snippet cell(s, column)}
						{#if column.id === 'action'}
							{#if canApprove}
								<Button variant="secondary" disabled={busy} onclick={() => apply(s)}>{t('pe.approve')}<span class="visually-hidden"> {localDates(s.title)}</span></Button>
							{:else if noteAsked(s)}
								<StatusBadge tone="info">{t('pe.askedBadge')}</StatusBadge>
							{:else}
								<Button variant="secondary" disabled={busy} onclick={() => askOwner(s)}>{t('pe.askOwner')}<span class="visually-hidden"> {localDates(s.title)}</span></Button>
							{/if}
						{:else if column.id === 'confidence'}
							<StatusBadge tone={tone[s.confidence]}>{column.value(s)}</StatusBadge>
						{:else if column.id === 'limit'}
							<StatusBadge tone="warning">{column.value(s)}</StatusBadge>
						{:else if column.id === 'to' && s.change.wanted !== s.change.to && typeof s.change.wanted === 'number'}
							{t('pe.held', { to: shortMoney(Number(s.change.to), currency), wanted: shortMoney(s.change.wanted, currency) })}
						{:else}
							{column.value(s)}
						{/if}
					{/snippet}
				</DataTable>
				{#if groups.check.length > checkShown}<Button variant="quiet" onclick={() => (checkShown += PAGE)}>{t('pe.showMore', { n: groups.check.length - checkShown })}</Button>{/if}
			{/if}
		</Section>
	{/if}
{/if}

<SidePanel title={localDates(selected?.title ?? '')} bind:open onclose={() => (open = false)}>
	{#snippet meta()}{#if selected}{t('pe.confidenceMeta', { level: t(`approvals.confidence.${selected.confidence}`) })}{/if}{/snippet}
	{#if selected}
		{@const s = selected}
		{@const p = fromTo(s.change)}
		<PanelSection title={t('pe.panelPrice')}>
			<p class="lead">
				{#if p.from != null && p.to != null}{t('pe.nowSuggested', { now: shortMoney(p.from, currency), to: shortMoney(p.to, currency) })}{/if}
				{s.risk === 'safe' ? t('pe.insideLimits') : engineText(String(s.change.limit ?? ''))}
			</p>
		</PanelSection>
		<PanelSection title={t('pe.panelWhy')}>
			<dl class="reasons">
				{#each s.reason as r (r.label + r.value)}
					<dt>{engineText(r.label)}</dt>
					<dd>{engineText(r.value)}{#if r.note}<span class="note"> ({engineText(r.note)})</span>{/if}</dd>
				{/each}
			</dl>
		</PanelSection>
		{#if parts(s).length && p.from != null && p.to != null}
			<PanelSection title={t('pe.panelBuild')}>
				<p class="lead">
					{t('pe.base', { amount: shortMoney(p.from, currency) })}
					{#each parts(s) as part (part.label)} + {engineText(part.label).toLowerCase()} {shortMoney(part.amount, currency)}{/each}
					= {shortMoney(Number(s.change.wanted ?? p.to), currency)}
				</p>
			</PanelSection>
		{/if}
		<PanelSection title={t('pe.panelEffect')}>
			<p class="lead">
				{#if p.from != null && p.to != null && p.to > p.from}
					{t('pe.effectRise', { effect: eff(s.expectedEffect), left: left(s), step: shortMoney(p.to - p.from, currency), keep: shortMoney(p.from, currency), less: shortMoney(s.expectedEffect, currency) })}
				{:else}
					{t('pe.effectCut', { effect: eff(s.expectedEffect) })}
				{/if}
			</p>
		</PanelSection>
	{/if}
	{#snippet actions()}
		{#if selected}
			{@const s = selected}
			{#if s.risk === 'safe' || canApprove}
				<Button disabled={busy} onclick={() => apply(s)}>{s.risk === 'safe' ? t('pe.applyPrice', { to: shortMoney(Number(s.change.to ?? 0), currency) }) : t('pe.approve')}</Button>
			{:else if !noteAsked(s)}
				<Button disabled={busy} onclick={() => askOwner(s)}>{t('pe.askOwner')}</Button>
			{/if}
			<Button variant="quiet" href="/prices/rates">{t('pe.editPrice')}</Button>
		{/if}
	{/snippet}
</SidePanel>

<style>
	.more,
	.none {
		margin: 0;
		font: var(--font-body);
	}
	.bar {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: var(--gap-related);
		padding: var(--space-3) var(--space-4);
		border-radius: var(--radius-md);
		background: var(--color-status-info-bg);
		color: var(--color-status-info-fg);
		font: var(--font-body-strong);
	}
	.actions {
		display: inline-flex;
		align-items: center;
		gap: var(--gap-related);
	}
	.lead {
		margin: 0;
		font: var(--font-body);
	}
	.reasons {
		display: grid;
		gap: var(--gap-related);
		margin: 0;
	}
	.reasons dt {
		color: var(--color-text-muted);
		font: var(--font-caption);
	}
	.reasons dd {
		margin: 0;
		font: var(--font-body);
	}
	.note {
		color: var(--color-text-muted);
		font: var(--font-caption);
	}
</style>
