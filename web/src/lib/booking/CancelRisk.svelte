<script lang="ts">
	import { api } from '#lib/api.ts';
	import { t } from '#lib/i18n.ts';
	import PanelSection from '#lib/ui/PanelSection.svelte';
	import StatusBadge from '#lib/ui/StatusBadge.svelte';

	type Risk = { score: number; level: 'low' | 'medium' | 'high'; reasons: { code: string; text: string }[] };
	type Props = { id: string; version?: number };
	let { id, version = 0 }: Props = $props();
	let shown = '';

	let risk = $state<Risk | null>(null);
	const tones = { low: 'success', medium: 'warning', high: 'danger' } as const;

	// The reasons are read again after each change to the booking (a payment, a room), so they never go stale.
	$effect(() => {
		version;
		if (shown !== id) risk = null;
		shown = id;
		api
			.get<Risk>(`/api/reservations/${id}/cancel-risk`)
			.then((r) => (risk = r))
			.catch(() => (risk = null));
	});
</script>

<!-- A low risk is not news, so it takes no room. Only a risk the desk may act on is shown. -->
{#if risk && risk.level !== 'low'}
	<PanelSection title={t('panel.risk')}>
	<div class="risk">
		<StatusBadge tone={tones[risk.level]}>{t(`cancelRisk.${risk.level}`)}</StatusBadge>
		{#if risk.reasons.length}
			<ul>
				{#each risk.reasons as r (r.code)}<li>{r.text}</li>{/each}
			</ul>
		{/if}
		<p class="muted">{t('cancelRisk.note')}</p>
	</div>
	</PanelSection>
{/if}

<style>
	.risk {
		display: flex;
		flex-direction: column;
		gap: var(--space-2);
	}
	ul {
		margin: 0;
		padding-inline-start: var(--space-6);
	}
	p {
		margin: 0;
	}
	.muted {
		color: var(--color-text-muted);
	}
</style>
