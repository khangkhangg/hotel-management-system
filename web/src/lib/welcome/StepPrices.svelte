<script lang="ts">
	import { onMount } from 'svelte';
	import { api, errorText } from '#lib/api.ts';
	import { addDays } from '#lib/booking/dates.ts';
	import { currencySymbol, liveAmount, parseMoney } from '#lib/booking/money.ts';
	import { t } from '#lib/i18n.ts';
	import { session } from '#lib/session.svelte.ts';
	import Button from '#lib/ui/Button.svelte';
	import EmptyState from '#lib/ui/EmptyState.svelte';
	import Field from '#lib/ui/Field.svelte';
	import FormGrid from '#lib/ui/FormGrid.svelte';
	import LoadState from '#lib/ui/LoadState.svelte';

	type Type = { id: string; name: string };
	type Plan = { id: string; roomTypeId: string };
	let { goto: toStep }: { goto: (step: 'rooms') => void } = $props();
	let types = $state<Type[]>([]);
	let plans = $state<Plan[]>([]);
	let prices = $state<Record<string, string>>({});
	let loaded = $state(false);
	let message = $state('');
	const currency = $derived(session.properties.find((p) => p.id === session.activeProperty)?.currency ?? 'USD');

	function load() {
		message = '';
		Promise.all([api.get<Type[]>('/api/room-types'), api.get<Plan[]>('/api/rate-plans')])
			.then(([ty, pl]) => ((types = ty), (plans = pl), (loaded = true)))
			.catch((e) => (message = errorText(e)));
	}
	onMount(load);

	/** One base price per room type, for the next year. A type with an empty box is left alone. */
	export async function save(): Promise<void> {
		for (const ty of types) {
			const text = (prices[ty.id] ?? '').trim();
			if (text === '') continue;
			const price = parseMoney(text, currency);
			if (price === null || price <= 0) throw new Error(t('welcome.prices.bad', { name: ty.name }));
			let planId = plans.find((p) => p.roomTypeId === ty.id)?.id;
			if (!planId) {
				planId = (await api.post<{ id: string }>('/api/rate-plans', { roomTypeId: ty.id, name: t('welcome.prices.plan') })).id;
				plans = [...plans, { id: planId, roomTypeId: ty.id }];
			}
			await api.put('/api/rates', { ratePlanId: planId, from: session.today, to: addDays(session.today, 364), price, minNights: 1 });
		}
	}
</script>

<LoadState {loaded} {message} what={t('welcome.step.prices')} onretry={load} />
{#if loaded}
	{#if types.length === 0}
		<EmptyState title={t('welcome.prices.noTypes')} text={t('welcome.prices.noTypesText')}>
			{#snippet action()}<Button variant="secondary" onclick={() => toStep('rooms')}>{t('welcome.prices.addRooms')}</Button>{/snippet}
		</EmptyState>
	{:else}
		<p class="muted">{t('welcome.prices.note', { currency })}</p>
		<FormGrid>
			{#each types as ty (ty.id)}
				<Field label={t('welcome.prices.perNight', { name: ty.name })} inputmode="decimal" bind:value={() => prices[ty.id] ?? '', (v) => (prices[ty.id] = v)} unit={currencySymbol(currency)} format={(v) => liveAmount(v, currency)} />
			{/each}
		</FormGrid>
	{/if}
{/if}

<style>
	.muted {
		margin: 0;
		color: var(--color-text-muted);
		font: var(--font-body);
	}
</style>
