<script lang="ts">
	// The seller line the law wants on every public page (Vietnam), with the small links and credits. The seller details stay out when the hotel has not given them.
	type Props = { legal: { name: string; taxCode: string; address: string; phone?: string; email?: string } | null; slug?: string; name?: string; credit?: boolean; manage?: boolean; t: (key: string, params?: Record<string, string | number>) => string };
	let { legal, slug = '', name = '', credit = false, manage = false, t }: Props = $props();
	const owner = $derived(name || legal?.name || '');
</script>

{#if legal?.name || credit || owner || (slug && manage)}
	<footer class="legal" data-part="legal">
		{#if legal?.name}
			<div class="who">
				<p dir="auto"><strong>{legal.name}</strong></p>
				{#if legal.taxCode}<p>{t('guest.legal.tax', { code: legal.taxCode })}</p>{/if}
				{#if legal.address}<p dir="auto">{legal.address}</p>{/if}
				{#if legal.phone}<p><a href={`tel:${legal.phone.replace(/[^+\d]/g, '')}`}><bdi dir="ltr">{legal.phone}</bdi></a></p>{/if}
				{#if legal.email}<p><a href={`mailto:${legal.email}`}><bdi dir="ltr">{legal.email}</bdi></a></p>{/if}
			</div>
		{/if}
		{#if slug && (manage || legal?.name)}
			<div class="links">
				{#if manage}<a href={`/book/${slug}/manage`}>{t('guest.manage')}</a>{/if}
				{#if legal?.name}
					<a href={`/book/${slug}/terms`}>{t('guest.footer.terms')}</a>
					<a href={`/book/${slug}/privacy`}>{t('guest.footer.privacy')}</a>
				{/if}
			</div>
		{/if}
		<p class="small">
			{#if credit}<span>{t('guest.photoCredit')}</span>{/if}
			{#if owner}<span dir="auto">{t('guest.footer.copyright', { year: String(new Date().getFullYear()), name: owner })}</span>{/if}
		</p>
	</footer>
{/if}

<style>
	.legal {
		display: flex;
		flex-wrap: wrap;
		align-items: flex-start;
		justify-content: space-between;
		gap: var(--space-4) var(--space-8);
		margin: 0;
		padding: var(--space-8) max(var(--space-4), calc((100% - var(--bottom-width)) / 2 + var(--space-6)));
		border-block-start: var(--border-width) solid var(--color-border);
		color: var(--color-text-muted);
		text-align: start;
		font: var(--font-body);
	}
	.who {
		display: flex;
		flex-direction: column;
		min-inline-size: 0;
	}
	p {
		margin: 0;
		overflow-wrap: anywhere;
	}
	.links {
		display: flex;
		flex-wrap: wrap;
		gap: 0 var(--space-6);
	}
	.small {
		display: flex;
		flex-wrap: wrap;
		gap: var(--space-1) var(--space-6);
		flex-basis: 100%;
		padding-block-start: var(--space-4);
		border-block-start: var(--border-width) solid var(--color-border);
		font: var(--font-caption);
	}
	@media (min-width: 640px) {
		.legal {
			padding-inline: max(var(--space-6), calc((100% - var(--bottom-width)) / 2 + var(--space-6)));
		}
	}
	a {
		color: var(--color-action-ink);
		min-block-size: var(--control-height);
		min-inline-size: var(--control-height);
		display: inline-flex;
		align-items: center;
	}
	.links a {
		font: var(--font-control);
	}
</style>
