<script lang="ts">
	import { api, errorText } from '#lib/api.ts';
	import { t } from '#lib/i18n.ts';
	import Button from '#lib/ui/Button.svelte';
	import Section from '#lib/ui/Section.svelte';
	import StatusBadge from '#lib/ui/StatusBadge.svelte';
	import { toasts } from '#lib/ui/toast.svelte.ts';
	import { waitText } from '#lib/team/team.ts';
	import { atRisk, type Plan } from './plan.ts';

	// Today's cleaning plan: who cleans which rooms, when each is ready, and the rooms a guest will reach first.
	let { plan, onchange }: { plan: Plan; onchange: () => void } = $props();
	let busy = $state(false);
	const risk = $derived(atRisk(plan));
	const names = $derived(plan.lanes.map((l) => l.name).join(', '));

	async function back(id: string) {
		try {
			await api.delete(`/api/team/sick/${id}`);
			onchange();
		} catch (e) {
			toasts.show(errorText(e));
		}
	}

	async function apply() {
		busy = true;
		try {
			await api.post('/api/team/plan/apply', {});
			toasts.show(t('plan.appliedToast', { names }));
			onchange();
		} catch (e) {
			toasts.show(errorText(e));
		} finally {
			busy = false;
		}
	}
</script>

<Section title={t('plan.title')} note={!plan.lanes.length ? undefined : plan.applied ? t('plan.applied', { names }) : t('plan.preview', { time: plan.asOf })}>
	{#snippet actions()}
		{#if !plan.applied && plan.lanes.length}<Button icon="check" disabled={busy} onclick={apply}>{t('plan.apply')}</Button>{/if}
	{/snippet}
	{#snippet children()}
		{#if !plan.lanes.length}
			<p class="muted">{t(plan.cleaners ? 'plan.noneToPlan' : 'plan.nobody')}</p>
			{#if !plan.cleaners}<Button variant="secondary" href="/team/schedule">{t('plan.openSchedule')}</Button>{/if}
		{/if}
		{#if risk.length}
			<div class="risk" role="alert">
				<StatusBadge tone="danger">{t('plan.risk', { n: risk.length })}</StatusBadge>
				{#each risk as r (r.roomId)}
					<span>{t('plan.riskLine', { room: r.number, arrival: r.arrival, ready: r.readyBy, late: r.lateMinutes })}</span>
					{#if r.guestIn}<StatusBadge tone="warning">{t('plan.guestIn', { room: r.number })}</StatusBadge>{/if}
				{/each}
			</div>
		{:else if plan.lanes.length}
			<p class="muted">{t('plan.noRisk')}</p>
		{/if}
		{#if plan.off.length || plan.atLimit.length}
			<ul class="notes">
				{#each plan.off as o (o.id)}
					<li>{t('plan.off', { name: o.name, from: o.from })} <Button variant="quiet" onclick={() => back(o.id)}>{t('plan.backAtWork')}<span class="visually-hidden"> {o.name}</span></Button></li>
				{/each}
				{#each plan.atLimit as l (l.name)}
					<li>{t('plan.atLimit', { name: l.name, hours: l.hours, limit: l.limit })}</li>
				{/each}
			</ul>
		{/if}
		<ul class="lanes">
			{#each plan.lanes as l (l.id)}
				<li>
					<strong>{l.name}</strong>
					<span class="muted">{t('plan.lane', { n: l.rooms.length, time: waitText(l.minutes), finish: l.finishes })}</span>
					<span class="rooms">{l.rooms.map((r) => r.number).join(', ')}</span>
				</li>
			{/each}
		</ul>
		{#if plan.noCleaner.length}
			<p class="muted">{t('plan.noCleaner', { rooms: plan.noCleaner.map((r) => r.number).join(', ') })}</p>
		{/if}
	{/snippet}
</Section>

<style>
	p { margin: 0; }
	.muted { color: var(--color-text-muted); }
	.notes { list-style: none; margin: 0; padding: 0; display: flex; flex-direction: column; gap: var(--gap-related); }
	.risk { display: flex; flex-wrap: wrap; gap: var(--gap-related); align-items: center; }
	.lanes { list-style: none; margin: 0; padding: 0; display: grid; gap: var(--gap-related); }
	.lanes li { display: flex; flex-wrap: wrap; gap: var(--gap-related); align-items: baseline; }
	.rooms { min-inline-size: 0; overflow-wrap: anywhere; }
</style>
