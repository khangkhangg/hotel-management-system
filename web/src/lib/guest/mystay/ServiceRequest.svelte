<script lang="ts">
	import { api, ApiError } from '#lib/api.ts';
	import { formatMoney } from '#lib/booking/money.ts';
	import Button from '#lib/ui/Button.svelte';
	import Field from '#lib/ui/Field.svelte';
	import Select from '#lib/ui/Select.svelte';
	import SidePanel from '#lib/ui/SidePanel.svelte';
	import DateSheet from '../parts/DateSheet.svelte';
	import StatusChip from '../parts/StatusChip.svelte';
	import { guestDay } from '../monthly.ts';
	import { askTotal, slotTimes, type Service } from './mystay.ts';

	type Props = { token: string; slug: string; services: Service[]; currency: string; locale: string; t: (key: string, params?: Record<string, string | number>) => string; onsent: () => void };
	let { token, slug, services, currency, locale, t, onsent }: Props = $props();

	let picked = $state<Service | null>(null);
	let date = $state('');
	let picking = $state(false);
	let time = $state('');
	let people = $state('1');
	let note = $state('');
	let error = $state('');
	let busy = $state(false);

	const money = (n: number) => formatMoney(n, currency, locale);
	const price = (s: Service) => (s.price === 0 ? t('guest.service.free') : s.unit === 'per_person' ? t('guest.service.price.person', { price: money(s.price) }) : money(s.price));
	const times = $derived(picked ? slotTimes(picked.openFrom, picked.openTo) : []);
	const count = $derived(Math.max(1, Math.floor(Number(people)) || 1));

	function open(s: Service) {
		picked = s;
		date = '';
		time = slotTimes(s.openFrom, s.openTo)[0] ?? '';
		people = '1';
		note = '';
		error = '';
	}

	async function send(event: SubmitEvent) {
		event.preventDefault();
		if (!picked) return;
		busy = true;
		error = '';
		try {
			await api.post(`/api/manage/${token}/requests`, { extraId: picked.id, date: picked.needsSlot ? date : '', time: picked.needsSlot ? time : '', people: count, note });
			picked = null;
			onsent();
		} catch (e) {
			error = e instanceof ApiError ? t(`guest.service.error.${e.code}`) : t('guest.error.generic');
		} finally {
			busy = false;
		}
	}
</script>

<ul class="list">
	{#each services as s (s.id)}
		<li class="item">
			{#if s.hasPhoto}<img class="photo" src={`/api/public/${slug}/extras/${s.id}/photo`} alt="" loading="lazy" />{/if}
			<div class="body">
				<h3>{s.name}</h3>
				{#if s.description}<p>{s.description}</p>{/if}
				<p class="muted">{price(s)}</p>
				{#if s.needsSlot && (s.openFrom || s.openTo)}<p class="muted">{t('guest.service.hours', { from: s.openFrom || '00:00', to: s.openTo || '24:00' })}</p>{/if}
				{#if s.leadHours > 0}<p class="muted">{t('guest.service.lead', { hours: s.leadHours })}</p>{/if}
				<div><Button variant="secondary" onclick={() => open(s)}>{t('guest.service.ask')}</Button></div>
			</div>
		</li>
	{/each}
</ul>

{#if picked}
	<SidePanel title={picked.name} open onclose={() => (picked = null)}>
		<form id="service-form" class="stack" onsubmit={send}>
			{#if picked.description}<p>{picked.description}</p>{/if}
			{#if picked.needsSlot}
				<Button type="button" variant="secondary" onclick={() => (picking = true)}>{t('guest.service.date')}{#if date}: <bdi>{guestDay(date, locale)}</bdi>{/if}</Button>
				<Select label={t('guest.service.time')} options={times.map((x) => ({ id: x, label: x }))} bind:value={time} />
			{/if}
			<Field label={t('guest.service.people')} type="number" inputmode="numeric" bind:value={people} />
			<Field label={t('guest.service.note')} bind:value={note} />
			<p class="muted">{picked.price === 0 ? t('guest.service.free') : t('guest.service.total', { amount: money(askTotal(picked.price, picked.unit, count)) })}</p>
			{#if error}<StatusChip tone="error" text={error} />{/if}
		</form>
		<DateSheet bind:open={picking} from={date} {locale} {t} single title={t('guest.service.date')} onchange={(f) => (date = f)} />
		{#snippet actions()}
			<Button type="submit" form="service-form" disabled={busy || (picked?.needsSlot && !date)}>{t('guest.service.send')}</Button>
		{/snippet}
	</SidePanel>
{/if}

<style>
	.list {
		list-style: none;
		margin: 0;
		padding: 0;
		display: flex;
		flex-direction: column;
		gap: var(--space-4);
	}
	.item {
		display: flex;
		gap: var(--space-4);
		padding: var(--space-4);
		border: var(--border-width) solid var(--color-border);
		border-radius: var(--radius-md);
		background: var(--color-surface);
	}
	.photo {
		inline-size: calc(var(--space-8) * 3);
		block-size: calc(var(--space-8) * 3);
		object-fit: cover;
		border-radius: var(--radius-control);
		flex: none;
	}
	.body {
		display: flex;
		flex-direction: column;
		gap: var(--space-2);
		min-inline-size: 0;
	}
	.stack {
		display: flex;
		flex-direction: column;
		gap: var(--space-4);
	}
	h3,
	p {
		margin: 0;
	}
	h3 {
		font: var(--font-heading);
	}
	.muted {
		color: var(--color-text-muted);
	}
	@media (max-width: 30rem) {
		.item {
			flex-direction: column;
		}
		.photo {
			inline-size: 100%;
			block-size: calc(var(--space-8) * 4.5);
		}
	}
</style>
