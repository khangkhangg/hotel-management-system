<script lang="ts">
	// The seller line the law wants on every public page (Vietnam). It stays out when the hotel has not given its details.
	type Props = { legal: { name: string; taxCode: string; address: string } | null; t: (key: string, params?: Record<string, string | number>) => string };
	let { legal, t }: Props = $props();
</script>

{#if legal?.name}
	<footer class="legal">
		<p dir="auto"><strong>{legal.name}</strong></p>
		{#if legal.taxCode}<p>{t('guest.legal.tax', { code: legal.taxCode })}</p>{/if}
		{#if legal.address}<p dir="auto">{legal.address}</p>{/if}
	</footer>
{/if}

<style>
	.legal {
		display: flex;
		flex-direction: column;
		gap: var(--space-1);
		margin: 0;
		padding: var(--space-4) max(var(--space-4), calc((100% - var(--page-width)) / 2 + var(--space-4)));
		border-block-start: var(--border-width) solid var(--color-border);
		color: var(--color-text-muted);
		font: var(--font-body);
	}
	p {
		margin: 0;
	}
</style>
