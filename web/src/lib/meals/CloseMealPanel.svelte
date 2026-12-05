<script lang="ts">
	import { api, errorText } from '#lib/api.ts';
	import { formatDay, weekday } from '#lib/booking/dates.ts';
	import { liveQuantity, parseQuantity } from '#lib/booking/money.ts';
	import { t } from '#lib/i18n.ts';
	import Button from '#lib/ui/Button.svelte';
	import Field from '#lib/ui/Field.svelte';
	import SidePanel from '#lib/ui/SidePanel.svelte';
	import type { KitchenMeal } from './kitchen.ts';

	let { meal, open = $bindable(false), onclosed }: { meal: KitchenMeal; open?: boolean; onclosed: () => void } = $props();

	const dishes = $derived(meal.dishes.filter((d) => d.included + d.ordered > 0));
	let served = $state<Record<string, string>>({});
	let walkIns = $state('');
	let leftOver = $state('');
	const whole = (v: string) => liveQuantity(v).split('.')[0];
	let saving = $state(false);
	let failed = $state('');

	// Filled from the ticks only when no room is left waiting, so a half-ticked meal is never saved as counted by accident.
	$effect.pre(() => {
		if (!open) return;
		const all = meal.serving.length > 0 && meal.serving.every((r) => r.status !== 'waiting');
		served = Object.fromEntries(
			dishes.map((d) => [d.id, all ? String(meal.serving.reduce((n, r) => n + (r.dishes.find((x) => x.id === d.id)?.served ?? 0), 0)) : ''])
		);
		walkIns = leftOver = failed = '';
	});

	async function close(kind: 'counted' | 'as_booked') {
		saving = true;
		failed = '';
		try {
			await api.post('/api/meals/close', {
				date: meal.date,
				slot: meal.slot,
				kind,
				walkIns: (parseQuantity(walkIns) ?? 0) || 0,
				leftOver: leftOver === '' ? null : parseQuantity(leftOver),
				dishes: kind === 'counted' ? dishes.map((d) => ({ dishId: d.id, served: (parseQuantity(served[d.id]) ?? 0) })) : []
			});
			open = false;
			onclosed();
		} catch (e) {
			failed = errorText(e);
		} finally {
			saving = false;
		}
	}
</script>

<SidePanel title={t('meals.close.title', { slot: t(`meals.slot.${meal.slot}`) })} bind:open>
	<p>{weekday(meal.date)}, {formatDay(meal.date)}. {t('meals.close.booked', { n: meal.total })}</p>
	{#if failed}<p class="failed" role="alert">{failed}</p>{/if}
	{#each dishes.filter((d) => d.id in served) as d (d.id)}
		<Field inputmode="numeric" format={whole} label={t('meals.close.dish', { dish: d.name, n: d.included + d.ordered })} placeholder="0" bind:value={served[d.id]} />
	{/each}
	<Field inputmode="numeric" format={whole} label={t('meals.close.walkIns')} placeholder="0" bind:value={walkIns} />
	<Field inputmode="numeric" format={whole} label={t('meals.close.leftOver')} placeholder="0" bind:value={leftOver} />
	<p>{t('meals.close.help')}</p>
	{#snippet actions()}
		<Button variant="secondary" disabled={saving} onclick={() => close('as_booked')}>{t('meals.close.asBooked')}</Button>
		<Button disabled={saving || dishes.some((d) => !served[d.id])} onclick={() => close('counted')}>{t('meals.close.counted')}</Button>
	{/snippet}
</SidePanel>

<style>
	p {
		margin: 0;
		color: var(--color-text-muted);
	}
	.failed {
		color: var(--color-status-danger-fg);
	}
</style>
