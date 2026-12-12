<script lang="ts">
	import { api, errorText } from '#lib/api.ts';
	import { formatWhen } from '#lib/format.ts';
	import { t } from '#lib/i18n.ts';
	import { logText } from '#lib/synclog.ts';
	import Button from '#lib/ui/Button.svelte';
	import DataTable from '#lib/ui/DataTable.svelte';
	import EmptyState from '#lib/ui/EmptyState.svelte';
	import LoadState from '#lib/ui/LoadState.svelte';
	import PageHeader from '#lib/ui/PageHeader.svelte';
	import PanelSection from '#lib/ui/PanelSection.svelte';
	import Segmented from '#lib/ui/Segmented.svelte';
	import SidePanel from '#lib/ui/SidePanel.svelte';
	import StatusBadge from '#lib/ui/StatusBadge.svelte';
	import { toasts } from '#lib/ui/toast.svelte.ts';

	type Line = { id: string; channel: string; reason: string; direction: string; status: string; message: string; at: string; times?: number };

	let lines = $state<Line[]>([]);
	let loaded = $state(false);
	let message = $state('');
	let show = $state('all');
	let open = $state(false);
	let picked = $state<Line | null>(null);
	let busy = $state(false);

	// A busy log is thousands of rows, so the first 50 show and the rest fold.
	let all = $state(false);
	// The same send repeated one after another is one row with a count.
	const shown = $derived(
		(show === 'error' ? lines.filter((l) => l.status === 'error') : lines).reduce<Line[]>((out, l) => {
			const last = out[out.length - 1];
			if (last && last.channel === l.channel && last.direction === l.direction && last.status === l.status && last.message === l.message) last.times = (last.times ?? 1) + 1;
			else out.push({ ...l });
			return out;
		}, [])
	);

	function load() {
		message = '';
		api
			.get<Line[]>('/api/channel/log')
			.then((rows) => ((lines = rows), (loaded = true)))
			.catch((e) => (message = errorText(e)));
	}
	$effect(load);

	const site = (c: string) => (t(`channels.provider.${c}`) === `channels.provider.${c}` ? c : t(`channels.provider.${c}`));
	const why = (l: Line) => (l.reason ? t(`log.reason.${l.reason}`) : t('log.reason.none'));
	const columns = [
		{ id: 'at', label: t('log.col.time'), value: (l: Line) => formatWhen(l.at), priority: 'detail' as const },
		{ id: 'site', label: t('log.col.site'), value: (l: Line) => site(l.channel), priority: 'detail' as const },
		{ id: 'what', label: t('log.col.what'), value: (l: Line) => (l.times ? `${logText(l.message)} ${t('log.times', { n: l.times })}` : logText(l.message)), priority: 'main' as const },
		{ id: 'why', label: t('log.col.why'), value: why, priority: 'detail' as const },
		{ id: 'status', label: t('log.col.status'), value: (l: Line) => t(`log.status.${l.status}`), priority: 'status' as const }
	];

	function pick(l: Line) {
		picked = l;
		open = true;
	}

	async function again() {
		if (!picked) return;
		busy = true;
		try {
			await api.post(`/api/channel/log/again?id=${picked.id}`, {});
			toasts.show(t('log.againDone'));
			open = false;
			load();
		} catch {
			toasts.show(t('log.againFailed'));
		} finally {
			busy = false;
		}
	}
</script>

<svelte:head><title>{t('log.title')} · {t('app.name')}</title></svelte:head>

<PageHeader title={t('log.title')} note={t('log.note')} />

<LoadState {loaded} {message} what={t('log.title')} onretry={load} />

{#if loaded && lines.length === 0}
		<EmptyState title={t('log.emptyTitle')} text={t('log.empty')}>
			{#snippet action()}<Button href="/setup/channels" variant="secondary">{t('log.emptyAction')}</Button>{/snippet}
		</EmptyState>
	{:else}
		<Segmented options={[{ id: 'all', label: t('log.filter.all') }, { id: 'error', label: t('log.filter.error') }]} value={show} onchange={(id) => (show = id)} />
		<p class="count">{t('log.count', { n: shown.length })}</p>
		<DataTable label={t('log.title')} rows={all ? shown : shown.slice(0, 50)} {columns} rowKey={(l) => l.id} onopen={pick}>
			{#snippet cell(l, c)}
				{#if c.id === 'status'}
					<StatusBadge tone={l.status === 'ok' ? 'success' : 'danger'}>{t(`log.status.${l.status}`)}</StatusBadge>
				{:else}
					{c.value(l)}
				{/if}
			{/snippet}
		</DataTable>
		{#if shown.length > 50}<Button variant="quiet" onclick={() => (all = !all)}>{all ? t('calendar.unassignedLess') : t('calendar.unassignedMore', { n: shown.length })}</Button>{/if}
	{/if}

<SidePanel title={t('log.panel.title')} bind:open>
	{#if picked}
		<PanelSection title={site(picked.channel)}>
			<p>{logText(picked.message)}</p>
			<dl class="facts">
				<dt>{t('log.col.time')}</dt><dd>{formatWhen(picked.at)}</dd>
				<dt>{t('log.col.status')}</dt><dd>{t(`log.status.${picked.status}`)}</dd>
				<dt>{t('log.col.why')}</dt><dd>{why(picked)}</dd>
			</dl>
		</PanelSection>
	{/if}
	{#snippet actions()}
		{#if picked?.status === 'error'}
			<p class="muted">{t('log.again.note')}</p>
			<Button onclick={again} disabled={busy}>{t('log.again')}</Button>
		{/if}
	{/snippet}
</SidePanel>

<style>
	.count {
		margin: 0;
		color: var(--color-text-muted);
		font: var(--font-caption);
	}
	.facts {
		display: grid;
		grid-template-columns: max-content 1fr;
		gap: var(--space-1) var(--space-3);
		margin: 0;
	}
	.muted {
		margin: 0;
		color: var(--color-text-muted);
		font: var(--font-caption);
	}
</style>
