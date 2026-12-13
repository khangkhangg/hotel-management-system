<script lang="ts">
	import { api } from '#lib/api.ts';
	import { fullMoney } from '#lib/booking/money.ts';
	import Button from '#lib/ui/Button.svelte';
	import SidePanel from '#lib/ui/SidePanel.svelte';
	import GuestMeals, { type Meals } from '../GuestMeals.svelte';
	import GuestVoice from '../GuestVoice.svelte';
	import StatusChip from '../parts/StatusChip.svelte';
	import { statusTone, stayDay, type Request, type Service } from './mystay.ts';
	import RoomCardSlot from './RoomCardSlot.svelte';
	import type { Arrival } from '#lib/guest/arrival.ts';
	import ServiceRequest from './ServiceRequest.svelte';

	type Stay = { hotel: string; address: string; currency: string; room: string; checkOut: string; from: string; to: string; breakfast: { from: string; to: string } | null; services: Service[]; requests: Request[]; arrival: Arrival | null };
	type Props = { token: string; slug: string; locale: string; zone?: string; t: (key: string, params?: Record<string, string | number>) => string; contact?: { phone?: string; email?: string }; oninvalid: () => void };
	let { token, slug, locale, t, contact = {}, oninvalid, zone }: Props = $props();

	let stay = $state<Stay | null>(null);
	let meals = $state<Meals | null>(null);
	let panel = $state<'' | 'chat' | 'meals'>('');
	let sent = $state(false);

	const load = () =>
		api
			.get<Stay>(`/api/manage/${token}/stay`)
			.then((s) => (stay = s))
			.catch(oninvalid);
	const loadMeals = () =>
		api
			.get<Meals>(`/api/manage/${token}/meals?lang=${locale}`)
			.then((m) => (meals = m))
			.catch(() => undefined);

	$effect(() => {
		load();
		loadMeals();
	});

	const money = (n: number) => fullMoney(n, stay?.currency ?? 'USD', locale);
	const when = (r: Request) => (r.date ? t('guest.service.when', { date: new Date(r.date + 'T00:00:00').toLocaleDateString(locale, { weekday: 'short', day: 'numeric', month: 'short' }), time: r.time }) : '');
</script>

{#if stay}
	<section class="card stack" aria-labelledby="today">
		<h2 id="today">{t('guest.mystay.today')}</h2>
		<p>{t('guest.mystay.until', { from: stayDay(stay.from, locale), to: stayDay(stay.to, locale) })}</p>
		{#if stay.breakfast}<p>{t('guest.mystay.breakfast', { from: stay.breakfast.from, to: stay.breakfast.to })}</p>{/if}
		<p>{t('guest.mystay.checkOut', { time: stay.checkOut })}</p>
		{#if stay.address}<p class="muted" dir="auto">{stay.hotel}, {stay.address}</p>{/if}
	</section>

	<RoomCardSlot arrival={stay.arrival} {t} />

	<div class="row">
		{#if meals?.on}<Button variant="secondary" onclick={() => (panel = 'meals')}>{t('guest.mystay.order')}</Button>{/if}
		<Button variant="secondary" onclick={() => (panel = 'chat')}>{t('guest.mystay.chat')}</Button>
		<Button variant="quiet" href={`/book/${slug}/terms`}>{t('guest.mystay.policies')}</Button>
	</div>
	<!-- A checked-in guest cannot change the stay online, so the way to ask is right here. -->
	<p class="muted">{t('manage.change')}
		{#if contact.phone}<a href={`tel:${contact.phone.replace(/[^+\d]/g, '')}`}><bdi>{contact.phone}</bdi></a>{/if}
		{#if contact.email}<a href={`mailto:${contact.email}`}><bdi>{contact.email}</bdi></a>{/if}
	</p>

	{#if stay.services.length}
		<section class="stack" aria-labelledby="services">
			<h2 id="services">{t('guest.mystay.services')}</h2>
			{#if sent}<StatusChip tone="info" text={t('guest.service.sent')} />{/if}
			<ServiceRequest {token} {slug} services={stay.services} currency={stay.currency} {locale} {t} onsent={() => ((sent = true), load())} />
		</section>
	{/if}

	<section class="stack" aria-labelledby="requests">
		<h2 id="requests">{t('guest.mystay.requests')}</h2>
		{#each stay.requests as r (r.id)}
			<div class="card stack">
				<p><strong>{r.service}</strong>{when(r) ? ' · ' + when(r) : ''} · {t('guest.service.peopleCount', { n: r.people })}</p>
				<StatusChip compact tone={statusTone(r.status)} text={t(`guest.service.status.${r.status}`)} />
				{#if r.reason}<p class="muted">{r.reason}</p>{/if}
				{#if r.price > 0}<p class="muted">{money(r.unit === 'per_person' ? r.price * r.people : r.price)}</p>{/if}
			</div>
		{:else}
			<p class="muted">{t('guest.mystay.noRequests')}</p>
		{/each}
	</section>

	{#if panel === 'meals' && meals}
		<SidePanel title={t('guest.mystay.order')} open onclose={() => (panel = '')}>
			<GuestMeals {token} data={meals} {locale} {t} onchange={() => (loadMeals(), load())} />
		</SidePanel>
	{:else if panel === 'chat'}
		<SidePanel title={t('manage.chat.title')} open onclose={() => (panel = '')}>
			<GuestVoice {token} {locale} {t} {zone} />
		</SidePanel>
	{/if}
{/if}

<style>
	.stack {
		display: flex;
		flex-direction: column;
		gap: var(--space-3);
	}
	.card {
		padding: var(--space-4);
		border: var(--border-width) solid var(--color-border);
		border-radius: var(--radius-md);
		background: var(--color-surface);
	}
	.row {
		display: flex;
		flex-wrap: wrap;
		gap: var(--gap-related);
	}
	h2,
	p {
		margin: 0;
	}
	h2 {
		font: var(--font-heading);
	}
	.muted {
		color: var(--color-text-muted);
	}
</style>
