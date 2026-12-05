<script lang="ts">
	import { page } from '$app/state';
	import { onMount } from 'svelte';
	import { api, ApiError } from '#lib/api.ts';
	import { direction, pickLocale, translate } from '#lib/guest/locale.ts';
	import Button from '#lib/ui/Button.svelte';
	import Select from '#lib/ui/Select.svelte';

	type Stay = { state: 'ask' | 'already' | 'cancelled'; hotel: string; phone: string; roomType: string; checkIn: string; checkOut: string; nights: number; guest: string };

	const locale = pickLocale({ url: page.url.searchParams.get('lang') ?? undefined, browser: typeof navigator === 'undefined' ? [] : navigator.languages, fallback: 'en' });
	const t = (key: string, params: Record<string, string | number> = {}) => translate(locale, key, params);
	const url = `/api/reconfirm/${page.params.org}/${page.params.token}`;
	const kept = `hotel.reconfirm.${page.params.token?.slice(0, 16)}`;
	const times = ['', ...Array.from({ length: 18 }, (_, i) => `${String(i + 6).padStart(2, '0')}:00`)];

	let stay = $state<Stay | null>(null);
	let phase = $state<'load' | 'ask' | 'done' | 'invalid' | 'offline'>('load');
	let arrival = $state('');
	let busy = $state(false);
	let help = $state(false);

	const day = (iso: string) => new Date(iso + 'T00:00:00').toLocaleDateString(locale, { weekday: 'short', day: 'numeric', month: 'short' });
	const arrivals = times.map((x) => ({ id: x, label: x || t('reconfirm.notSure') }));

	onMount(async () => {
		try {
			stay = await api.get<Stay>(url);
			phase = 'ask';
			try {
				arrival = localStorage.getItem(kept) ?? '';
			} catch {
				/* storage blocked: the choice is just not remembered */
			}
		} catch (e) {
			phase = e instanceof ApiError ? 'invalid' : 'offline';
		}
	});

	async function confirm() {
		busy = true;
		try {
			localStorage.setItem(kept, arrival);
		} catch {
			/* storage blocked: the answer waits in this page until it closes */
		}
		try {
			await api.post(url, { arrival });
			try {
				localStorage.removeItem(kept);
			} catch {
				/* nothing was kept */
			}
			phase = 'done';
		} catch (e) {
			phase = e instanceof ApiError ? (e.status === 404 ? 'invalid' : 'ask') : 'offline';
		}
		busy = false;
	}
</script>

<svelte:head>
	<title>{t('reconfirm.title')}</title>
	<meta name="robots" content="noindex,nofollow" />
</svelte:head>

<main class="page" dir={direction(locale)}>
	{#if stay}<p class="hotel">{stay.hotel}</p>{/if}
	<h1>{t('reconfirm.title')}</h1>
	{#if phase === 'invalid'}
		<p role="alert">{t('reconfirm.invalid')}</p>
		<p>{t('reconfirm.invalidNext')}</p>
	{:else if phase === 'done'}
		<p role="status">{t('reconfirm.done')}</p>
	{:else if stay?.state === 'cancelled'}
		<p role="status">{t('reconfirm.cancelled')}</p>
	{:else if stay?.state === 'already'}
		<p role="status">{t('reconfirm.already')}</p>
	{:else if stay}
		<p class="stay">{t('reconfirm.stay', { room: stay.roomType, from: day(stay.checkIn), to: day(stay.checkOut) })}</p>
		<p class="stay">{t('reconfirm.nights', { count: stay.nights })}</p>
		<p class="guest">{stay.guest}</p>
		{#if phase === 'offline'}
			<p role="alert" class="offline">{t('reconfirm.offline')}</p>
		{/if}
		<Select label={t('reconfirm.arrival')} options={arrivals} bind:value={arrival} />
		{#if arrival === '23:00' && stay?.phone}<p class="stay">{t('reconfirm.night', { phone: stay.phone })}</p>{/if}
		<Button block disabled={busy} onclick={confirm}>{phase === 'offline' ? t('reconfirm.retry') : t('reconfirm.button')}</Button>
		<Button block variant="secondary" onclick={() => (help = !help)}>{t('reconfirm.change')}</Button>
		{#if help}<p>{t('reconfirm.changeHelp')}</p>{/if}
	{:else if phase === 'offline'}
		<p role="alert" class="offline">{t('reconfirm.offline')}</p>
		<Button block onclick={() => location.reload()}>{t('reconfirm.retry')}</Button>
	{/if}
</main>

<style>
	.page {
		display: flex;
		flex-direction: column;
		gap: var(--gap-related);
		max-inline-size: var(--form-width);
		margin-inline: auto;
		padding: var(--space-6) var(--space-4);
		font: var(--font-body);
	}
	h1 {
		margin: 0;
		font: var(--font-heading);
	}
	p {
		margin: 0;
	}
	.hotel,
	.guest {
		color: var(--color-text-muted);
	}
</style>
