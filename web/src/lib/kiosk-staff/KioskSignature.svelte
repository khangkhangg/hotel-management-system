<script lang="ts">
	import { formatWhen } from '#lib/format.ts';
	import { api } from '#lib/api.ts';
	import { t } from '#lib/i18n.ts';
	import PanelSection from '#lib/ui/PanelSection.svelte';

	let { id }: { id: string } = $props();
	type Signature = { signature: string; rules: string; locale: string; signedAt: string };
	let sig = $state<Signature | null>(null);

	$effect(() => {
		sig = null;
		// a stay with no tablet signature answers 404, and then the panel shows no section
		api.get<Signature>(`/api/reservations/${id}/signature`).then((s) => (sig = s), () => {});
	});
</script>

{#if sig}
	<PanelSection title={t('selfcheckin.signature')}>
		<img src={sig.signature} alt={t('selfcheckin.signature')} />
		<p class="muted">{t('selfcheckin.signedAt', { time: formatWhen(sig.signedAt), locale: sig.locale })}</p>
		<p class="rules">{sig.rules}</p>
	</PanelSection>
{/if}

<style>
	img { max-inline-size: 100%; background: var(--color-surface); border: var(--border-width) solid var(--color-border); border-radius: var(--radius-md); }
	.muted { margin: 0; color: var(--color-text-muted); font: var(--font-caption); }
	.rules { margin: 0; white-space: pre-wrap; }
</style>
