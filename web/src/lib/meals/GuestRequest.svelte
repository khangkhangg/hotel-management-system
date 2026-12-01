<script lang="ts">
	import { api, errorText } from '#lib/api.ts';
	import { t } from '#lib/i18n.ts';
	import Button from '#lib/ui/Button.svelte';
	import Field from '#lib/ui/Field.svelte';

	// The buttons of 1 guest request in Needs you.
	let { orderId, who, soldOut, ondone }: { orderId: string; who: string; soldOut: boolean; ondone: () => void } = $props();

	let reason = $state('');
	let busy = $state(false);
	let message = $state('');

	async function answer(path: 'accept' | 'decline') {
		busy = true;
		message = '';
		try {
			await api.post(`/api/meals/orders/${orderId}/${path}`, { reason });
			ondone();
		} catch (e) {
			message = errorText(e);
		} finally {
			busy = false;
		}
	}
</script>

<div class="answer">
	<Field label={t(soldOut ? 'meals.orders.reasonOverride' : 'meals.orders.reasonDecline')} bind:value={reason} />
	<Button variant="secondary" disabled={busy || !reason.trim()} onclick={() => answer('decline')}>{t('meals.orders.decline')}<span class="visually-hidden">, {who}</span></Button>
	<Button disabled={busy || (soldOut && !reason.trim())} onclick={() => answer('accept')}>{t(soldOut ? 'meals.orders.override' : 'meals.orders.accept')}<span class="visually-hidden">, {who}</span></Button>
	{#if message}<p role="alert">{message}</p>{/if}
</div>

<style>
	.answer {
		display: flex;
		flex-wrap: wrap;
		align-items: flex-end;
		gap: var(--gap-related);
		inline-size: 100%;
	}
	p {
		margin: 0;
	}
</style>
