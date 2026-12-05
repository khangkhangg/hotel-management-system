<script lang="ts">
	import { api, errorText } from '#lib/api.ts';
	import { t } from '#lib/i18n.ts';
	import { hours, span, weekDay } from '#lib/schedule.ts';
	import Button from '#lib/ui/Button.svelte';
	import CoverLines from './CoverLines.svelte';
	import Field from '#lib/ui/Field.svelte';
	import LoadState from '#lib/ui/LoadState.svelte';
	import PanelSection from '#lib/ui/PanelSection.svelte';
	import Select from '#lib/ui/Select.svelte';
	import SidePanel from '#lib/ui/SidePanel.svelte';
	import StatusBadge from '#lib/ui/StatusBadge.svelte';
	import { toasts } from '#lib/ui/toast.svelte.ts';
	import type { Effect } from './types.ts';

	// The leave request with its fx first: the day as it stands, with the leave approved, and with the best cover.
	let { id = $bindable(), ondone }: { id: string | null; ondone: () => void } = $props();

	let fx = $state<Effect | null>(null);
	let message = $state('');
	let cover = $state('');
	let busy = $state(false);
	let reason = $state('');
	let reasonError = $state('');
	let open = $state(false);

	const load = () => {
		const want = id;
		if (!want) return;
		message = '';
		api.get<Effect>(`/api/schedule/leave/${want}/effect`)
			.then((e) => {
				if (id !== want) return;
				fx = e;
				cover = e.covers[0]?.userId ?? '';
			})
			.catch((e) => (message = errorText(e)));
	};
	$effect(() => {
		open = !!id;
		fx = null;
		reason = reasonError = '';
		load();
	});

	const first = $derived(fx?.days[0]);
	const best = $derived(fx?.covers.find((c) => c.userId === cover));
	const days = $derived(fx ? (fx.leave.firstDay === fx.leave.lastDay ? weekDay(fx.leave.firstDay) : t('schedule.leaveDays', { from: weekDay(fx.leave.firstDay), to: weekDay(fx.leave.lastDay) })) : '');
	const team = (x: string) => t(`schedule.team.${x}`);
	const firstName = (n: string) => n.split(' ')[0];

	async function decide(action: 'approve' | 'decline') {
		if (!fx) return;
		if (action === 'decline' && !reason.trim()) return void (reasonError = t('schedule.declineNeeded', { name: firstName(fx.leave.name) }));
		busy = true;
		try {
			await api.post(`/api/schedule/leave/${fx.leave.id}/${action}`, action === 'approve' ? (cover ? { coverUserId: cover } : {}) : { reason: reason.trim() });
			toasts.show(t(action === 'approve' ? 'schedule.leaveApproved' : 'schedule.leaveDeclined', { name: fx.leave.name }));
			id = null;
			ondone();
		} catch (e) {
			message = errorText(e);
		} finally {
			busy = false;
		}
	}
</script>

<SidePanel title={fx ? t('schedule.leaveTitle', { name: fx.leave.name, days }) : t('schedule.leaveLoading')} bind:open onclose={() => (id = null)}>
	{#snippet meta()}
		{#if fx}
			<StatusBadge tone={fx.leave.state === 'asked' ? 'warning' : fx.leave.state === 'approved' ? 'success' : 'neutral'}>{t(`schedule.leaveState.${fx.leave.state}`)}</StatusBadge>
			{#if first}<span class="quiet">{t('schedule.usualShift', { team: team(first.team), span: span(first.start, first.end) })}</span>{/if}
		{/if}
	{/snippet}
	<LoadState loaded={!!fx} {message} what={t('schedule.leaveWhat')} onretry={load} rows={4} />
	{#if fx}
		<PanelSection title={t('schedule.effect')}>
			{#each fx.days as d (d.day + d.team)}
				<dl class="compare">
					<dt>{t('schedule.ifApproved', { day: weekDay(d.day) })}</dt>
					<dd class="track"><CoverLines cover={{ ...d.cover, haveByHour: d.cover.ifApprovedByHour }} /></dd>
					<dd class:warn={d.cover.ifApprovedMinutes < d.cover.needMinutes}>{t('schedule.ofNeed', { have: hours(d.cover.ifApprovedMinutes), need: hours(d.cover.needMinutes) })}</dd>
					{#if d.withCover && best}
						<dt>{t('schedule.withName', { name: best.name })}</dt>
						<dd class="track"><CoverLines cover={{ ...d.withCover, haveByHour: d.withCover.ifApprovedByHour }} /></dd>
						<dd class="good">{t('schedule.ofNeed', { have: hours(d.withCover.ifApprovedMinutes), need: hours(d.withCover.needMinutes) })}</dd>
					{/if}
				</dl>
			{:else}
				<p class="quiet">{t('schedule.leaveNoShifts')}</p>
			{/each}
			{#if first && best}
				<p>{t('schedule.coverSentence', { name: best.name, span: span(first.start, first.end), day: weekDay(first.day), have: hours(first.withCover?.ifApprovedMinutes ?? 0), need: hours(first.cover.needMinutes) })}</p>
			{/if}
		</PanelSection>
		<PanelSection title={t('schedule.request')}>
			<dl class="facts">
				<dt>{t('schedule.day')}</dt>
				<dd>{days}</dd>
				{#if first}
					<dt>{t('schedule.replaces')}</dt>
					<dd>{span(first.start, first.end)}, {team(first.team).toLowerCase()}</dd>
				{/if}
				{#if fx.leave.note}
					<dt>{t('schedule.note')}</dt>
					<dd>{fx.leave.note}</dd>
				{/if}
			</dl>
		</PanelSection>
		{#if fx.leave.state === 'declined' && fx.leave.declineReason}
		<PanelSection title={t('schedule.declinedWhy')}><p>{fx.leave.declineReason}</p></PanelSection>
	{/if}
	{#if fx.leave.state === 'asked' && fx.covers.length}
			<PanelSection title={t('schedule.whyCover', { name: best?.name ?? '' })}>
				<Select label={t('schedule.cover')} options={fx.covers.map((c) => ({ id: c.userId, label: c.name }))} bind:value={cover} />
				{#if best}
					<p>{t(best.freeThatDay ? 'schedule.whyFree' : 'schedule.whyBusy', { name: firstName(best.name), kind: t(`schedule.kind.${best.kind}`).toLowerCase(), left: hours(best.minutesLeft) })}</p>
				{/if}
			</PanelSection>
		{/if}
	{#if fx.leave.state === 'asked'}
		<Field label={t('schedule.declineReason', { name: firstName(fx.leave.name) })} bind:value={reason} error={reasonError} maxlength={300} />
	{/if}
	{/if}
	{#snippet actions()}
		{#if fx?.leave.state === 'asked'}
			<p class="quiet hint">{best ? t('schedule.approveHint', { name: best.name }) : t(fx.days.length ? 'schedule.approveNoCover' : 'schedule.approveNoShift')}</p>
			<Button variant="secondary" disabled={busy} onclick={() => decide('decline')}>{t('schedule.decline')}</Button>
			<Button disabled={busy} onclick={() => decide('approve')}>{best ? t('schedule.approveWith', { name: best.name }) : t('schedule.approve')}</Button>
		{/if}
	{/snippet}
</SidePanel>

<style>
	.quiet {
		color: var(--color-text-muted);
		font: var(--font-caption);
	}
	.hint {
		flex-basis: 100%;
		margin: 0;
	}
	p {
		margin: 0;
	}
	.compare {
		display: grid;
		grid-template-columns: var(--label-width) minmax(0, 1fr) auto;
		align-items: center;
		gap: var(--gap-related);
		margin: 0;
	}
	.compare dt {
		font: var(--font-caption);
		color: var(--color-text-muted);
	}
	.compare dd {
		margin: 0;
		font: var(--font-label);
		text-align: end;
	}
	.compare .track {
		text-align: start;
	}
	.warn {
		color: var(--color-status-warning-fg);
	}
	.good {
		color: var(--color-status-success-fg);
	}
	.facts {
		display: grid;
		grid-template-columns: auto 1fr;
		gap: var(--gap-related);
		margin: 0;
	}
	.facts dt {
		color: var(--color-text-muted);
	}
	.facts dd {
		margin: 0;
		text-align: end;
	}
</style>
