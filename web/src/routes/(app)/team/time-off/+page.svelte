<script lang="ts">
	import { api, errorText } from '#lib/api.ts';
	import { t } from '#lib/i18n.ts';
	import { span, weekDay } from '#lib/schedule.ts';
	import Button from '#lib/ui/Button.svelte';
	import DataTable from '#lib/ui/DataTable.svelte';
	import EmptyState from '#lib/ui/EmptyState.svelte';
	import LoadState from '#lib/ui/LoadState.svelte';
	import PageHeader from '#lib/ui/PageHeader.svelte';
	import Section from '#lib/ui/Section.svelte';
	import StatusBadge from '#lib/ui/StatusBadge.svelte';
	import { toasts } from '#lib/ui/toast.svelte.ts';
	import LeavePanel from '../LeavePanel.svelte';
	import type { Leave, Swap } from '../types.ts';

	let leave = $state<Leave[]>([]);
	let swaps = $state<Swap[]>([]);
	let loaded = $state(false);
	let message = $state('');
	let busy = $state(false);
	let leaveId = $state<string | null>(null);

	async function load() {
		try {
			const r = await api.get<{ leave: Leave[]; swaps: Swap[] }>('/api/schedule/leave');
			leave = r.leave;
			swaps = r.swaps;
			loaded = true;
			message = '';
		} catch (e) {
			message = errorText(e);
		}
	}
	$effect(() => {
		load();
	});

	const waiting = $derived(leave.filter((l) => l.state === 'asked').length);
	const days = (l: Leave) => (l.firstDay === l.lastDay ? weekDay(l.firstDay) : t('schedule.leaveDays', { from: weekDay(l.firstDay), to: weekDay(l.lastDay) }));
	const tone = (s: string) => (s === 'asked' ? 'warning' : s === 'approved' ? 'success' : 'neutral');
	const columns = [
		{ id: 'name', label: t('schedule.person'), value: (l: Leave) => l.name, priority: 'main' as const },
		{ id: 'days', label: t('schedule.days'), value: days, priority: 'detail' as const },
		{ id: 'state', label: t('schedule.state'), value: (l: Leave) => t(`schedule.leaveState.${l.state}`), priority: 'status' as const },
		{ id: 'cover', label: t('schedule.cover'), value: (l: Leave) => l.coverName || '-', priority: 'extra' as const },
		{ id: 'note', label: t('schedule.note'), value: (l: Leave) => l.note || '-', priority: 'extra' as const }
	];
	const swapColumns = [
		{ id: 'who', label: t('schedule.swapWho'), value: (s: Swap) => t('schedule.swapFromTo', { from: s.fromName, to: s.toName }), priority: 'main' as const },
		{ id: 'when', label: t('schedule.swapShift'), value: (s: Swap) => `${weekDay(s.day)}, ${span(s.start, s.end)}`, priority: 'detail' as const },
		{ id: 'state', label: t('schedule.state'), value: (s: Swap) => t(`schedule.swapState.${s.state}`), priority: 'status' as const },
		{ id: 'actions', label: t('schedule.actions'), value: () => '', priority: 'detail' as const, align: 'end' as const, hideLabel: true }
	];

	async function decide(s: Swap, action: 'approve' | 'decline') {
		busy = true;
		try {
			await api.post(`/api/schedule/swaps/${s.id}/${action}`);
			toasts.show(t(action === 'approve' ? 'schedule.swapApproved' : 'schedule.swapDeclined'));
			await load();
		} catch (e) {
			toasts.show(errorText(e));
		} finally {
			busy = false;
		}
	}
</script>

<svelte:head><title>{t('schedule.timeOff')} · {t('app.name')}</title></svelte:head>

<PageHeader title={t('schedule.timeOff')} note={loaded ? t('schedule.timeOffNote', { n: waiting }) : ''} />

<LoadState {loaded} {message} what={t('schedule.timeOffWhat')} onretry={load} />

{#if loaded}
	<Section title={t('schedule.leaveRequests')}>
		<DataTable label={t('schedule.leaveRequests')} rows={leave} {columns} rowKey={(l) => l.id} onopen={(l) => (leaveId = l.id)}>
			{#snippet cell(l, column)}
				{#if column.id === 'state'}<StatusBadge tone={tone(l.state)}>{column.value(l)}</StatusBadge>{:else}{column.value(l)}{/if}
			{/snippet}
			{#snippet empty()}<EmptyState title={t('schedule.noLeaveTitle')} text={t('schedule.noLeaveText')} />{/snippet}
		</DataTable>
	</Section>
	{#if swaps.length}
		<Section title={t('schedule.swaps')} note={t('schedule.swapsNote')}>
			<DataTable label={t('schedule.swaps')} rows={swaps} columns={swapColumns} rowKey={(s) => s.id}>
				{#snippet cell(s, column)}
					{#if column.id === 'state'}<StatusBadge tone={s.state === 'accepted' ? 'warning' : 'neutral'}>{column.value(s)}</StatusBadge>
					{:else if column.id === 'actions'}
						<Button variant="quiet" disabled={busy} onclick={() => decide(s, 'decline')}>{t('schedule.decline')}</Button>
						{#if s.state === 'accepted'}<Button variant="secondary" disabled={busy} onclick={() => decide(s, 'approve')}>{t('schedule.approve')}</Button>
						{:else}{t('schedule.swapWaits', { name: s.toName })}{/if}
					{:else}{column.value(s)}{/if}
				{/snippet}
			</DataTable>
		</Section>
	{/if}
{/if}

<LeavePanel bind:id={leaveId} ondone={load} />
