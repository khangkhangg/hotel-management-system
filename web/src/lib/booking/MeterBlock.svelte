<script lang="ts">
	// The meters of an itemized long stay. The desk reads them and cannot record one, so it asks housekeeping.
	import { api, errorText } from '#lib/api.ts';
	import { formatDay } from './dates.ts';
	import { amount, type Meter } from '#lib/housekeeping/meters.ts';
	import { t } from '#lib/i18n.ts';
	import { connection } from '#lib/shell/connection.svelte.ts';
	import Button from '#lib/ui/Button.svelte';
	import PanelSection from '#lib/ui/PanelSection.svelte';

	let { id }: { id: string } = $props();
	let data = $state<{ asked: boolean; meters: Meter[] } | null>(null);
	let message = $state('');
	let busy = $state(false);
	const load = async () => (data = await api.get<{ asked: boolean; meters: Meter[] }>(`/api/reservations/${id}/meters`));
	$effect(() => void load().catch((e) => (message = errorText(e))));

	async function ask() {
		busy = true;
		message = '';
		try {
			await api.post(`/api/reservations/${id}/meters/ask`, {});
			await load();
		} catch (e) {
			message = errorText(e);
		} finally {
			busy = false;
		}
	}
</script>

{#if message}<p class="notice danger" role="alert">{message}</p>{/if}
{#if data?.meters?.length}
	<PanelSection title={t('meters.title')}>
		<dl class="facts">
			{#each data.meters as m (m.kind)}
				<dt>{t(`meters.kind.${m.kind}`)}</dt>
				<dd>{m.value ? t('meters.shown', { value: amount(m.value), unit: m.unit, day: formatDay(m.readOn) }) : t('meters.missing')}</dd>
			{/each}
		</dl>
		{#if data.asked}
			<p class="muted" role="status">{t('meters.asked')}</p>
		{:else}
			<div><Button variant="secondary" disabled={busy || !connection.online} onclick={ask}>{t('meters.ask')}</Button></div>
		{/if}
	</PanelSection>
{/if}

<style>
	.facts {
		display: grid;
		grid-template-columns: auto 1fr;
		gap: var(--gap-tight) var(--gap-group);
		margin: 0;
	}
	dt,
	.muted {
		color: var(--color-text-muted);
	}
	dd,
	.muted {
		margin: 0;
	}
</style>
