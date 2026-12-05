<script lang="ts">
	import { t } from '#lib/i18n.ts';
	import Button from './Button.svelte';

	// A payment above the bill: says by how much and offers the one way forward. Shown inside the payment form.
	let { extra, onaccept }: { extra: string; onaccept: () => void } = $props();
</script>

<div class="notice danger" role="alert">
	<p>{t('error.over_balance', { amount: extra })}</p>
	<Button variant="secondary" onclick={onaccept}>{t('panel.recordCredit')}</Button>
</div>

<style>
	div {
		display: flex;
		flex-direction: column;
		align-items: flex-start;
		gap: var(--gap-related);
	}
	p {
		margin: 0;
	}
</style>
