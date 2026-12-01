<script lang="ts">
	// What a long stay pays on every bill, and the way to stop one of them.
	import { api, errorText } from '#lib/api.ts';
	import { t } from '#lib/i18n.ts';
	import { connection } from '#lib/shell/connection.svelte.ts';
	import Button from '#lib/ui/Button.svelte';
	import Dialog from '#lib/ui/Dialog.svelte';
	import PanelSection from '#lib/ui/PanelSection.svelte';
	import { toasts } from '#lib/ui/toast.svelte.ts';
	import { formatDay } from './dates.ts';
	import { formatMoney } from './money.ts';

	type Charge = { id: string; description: string; quantity: number; price: number; to: string | null };
	type Props = { id: string; currency: string; canEnd: boolean; onchange?: () => void };
	let { id, currency, canEnd, onchange }: Props = $props();

	let charges = $state<Charge[]>([]);
	let ending = $state<Charge | null>(null);
	let message = $state('');
	const load = async () => (charges = await api.get<Charge[]>(`/api/reservations/${id}/recurring-charges`));
	$effect(() => void load().catch((e) => (message = errorText(e))));

	const name = (c: Charge) => (c.quantity > 1 ? `${c.description} × ${c.quantity}` : c.description);

	async function end(c: Charge) {
		ending = null;
		message = '';
		try {
			await api.delete(`/api/reservations/${id}/recurring-charges/${c.id}`);
			toasts.show(t('charges.ended', { name: c.description }));
			await load();
			onchange?.();
		} catch (e) {
			message = errorText(e);
		}
	}
</script>

{#if message}<p class="notice danger" role="alert">{message}</p>{/if}
{#if charges.length}
	<PanelSection title={t('charges.title')}>
		<ul>
			{#each charges as c (c.id)}
				<li>
					<span>{name(c)}</span>
					<span class="price">{t('charges.price', { amount: formatMoney(c.price * c.quantity, currency) })}</span>
					{#if c.to}
						<small>{t('charges.endedOn', { day: formatDay(c.to) })}</small>
					{:else if canEnd}
						<Button variant="quiet" disabled={!connection.online} onclick={() => (ending = c)}
							>{t('charges.end')} <span class="visually-hidden">{c.description}</span></Button
						>
					{/if}
				</li>
			{/each}
		</ul>
	</PanelSection>
{/if}

{#if ending}
	{@const charge = ending}
	<Dialog title={t('charges.endTitle', { name: charge.description })} open={true} onclose={() => (ending = null)}>
		<p>{t('charges.endBody')}</p>
		{#snippet actions()}<Button onclick={() => end(charge)}>{t('charges.endConfirm')}</Button>{/snippet}
	</Dialog>
{/if}

<style>
	ul {
		margin: 0;
		padding: 0;
		list-style: none;
	}
	li {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: var(--gap-related);
		min-block-size: var(--space-6);
	}
	.price {
		margin-inline-start: auto;
		font-variant-numeric: tabular-nums;
	}
	small {
		color: var(--color-text-muted);
	}
</style>
