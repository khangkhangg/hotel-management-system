<script lang="ts">
	// The seller line the law wants on every public page (Vietnam). It stays out when the hotel has not given its details.
	type Props = { legal: { name: string; taxCode: string; address: string; phone?: string; email?: string } | null; slug?: string; credit?: boolean; t: (key: string, params?: Record<string, string | number>) => string };
	let { legal, slug = '', credit = false, t }: Props = $props();
</script>

{#if legal?.name || credit}
	<footer class="legal">
		{#if legal?.name}
			<p dir="auto"><strong>{legal.name}</strong></p>
			{#if legal.taxCode}<p>{t('guest.legal.tax', { code: legal.taxCode })}</p>{/if}
			{#if legal.address}<p dir="auto">{legal.address}</p>{/if}
			{#if legal.phone}<p><a href={`tel:${legal.phone.replace(/[^+\d]/g, '')}`}>{legal.phone}</a></p>{/if}
			{#if legal.email}<p><a href={`mailto:${legal.email}`}>{legal.email}</a></p>{/if}
			{#if slug}<p class="links"><a href={`/book/${slug}/terms`}>{t('guest.footer.terms')}</a> <a href={`/book/${slug}/privacy`}>{t('guest.footer.privacy')}</a></p>{/if}
		{/if}
		{#if credit}<p>{t('guest.photoCredit')}</p>{/if}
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
	.links {
		display: flex;
		flex-wrap: wrap;
		gap: var(--gap-related);
	}
	a {
		color: var(--color-action-ink);
		min-block-size: var(--control-height);
		min-inline-size: var(--control-height);
		display: inline-flex;
		align-items: center;
	}
</style>
