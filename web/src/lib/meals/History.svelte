<script lang="ts">
	import { api, errorText } from '#lib/api.ts';
	import { addDays, formatDay } from '#lib/booking/dates.ts';
	import { t } from '#lib/i18n.ts';
	import { session } from '#lib/session.svelte.ts';
	import Field from '#lib/ui/Field.svelte';
	import LoadState from '#lib/ui/LoadState.svelte';

	type Close = {
		date: string; slot: string; kind: 'counted' | 'as_booked'; by: string; walkIns: number; leftOver: number | null;
		booked: number; served: number; noShows: string[]; dishes: { name: string; served: number }[];
	};

	// Reports passes its own dates, which replaces the 2 date fields here
	let { range }: { range?: { from: string; to: string } } = $props();
	let to = $state(session.today);
	let from = $state(addDays(session.today, -6));
	let closes = $state<Close[] | null>(null);
	let message = $state('');
	let asked = 0;
	const dates = $derived(range ?? { from, to });

	async function load() {
		const turn = ++asked;
		message = '';
		closes = null;
		try {
			const got = await api.get<{ closes: Close[] }>(`/api/meals/history?from=${dates.from}&to=${dates.to}`);
			if (turn === asked) closes = got.closes;
		} catch (e) {
			if (turn === asked) message = errorText(e);
		}
	}
	$effect(() => {
		if (dates.from && dates.to) void load();
	});
</script>

{#if !range}
<Field type="date" label={t('meals.times.from')} bind:value={from} />
<Field type="date" label={t('meals.times.to')} bind:value={to} />
{/if}
<LoadState loaded={!!closes} {message} what={t('meals.history.title')} onretry={load} />
{#each closes ?? [] as c (c.date + c.slot)}
	<section>
		<h3>{t(`meals.slot.${c.slot}`)}, {formatDay(c.date)}</h3>
		<p>{t(`meals.history.${c.kind}`, { name: c.by })}</p>
		<p>{c.dishes.map((d) => `${d.name} ${d.served}`).join(', ')}</p>
		<p>{t(c.leftOver === null ? 'meals.history.figures' : 'meals.history.figuresLeft', { booked: c.booked, served: c.served, walkIns: c.walkIns, left: c.leftOver ?? 0 })}</p>
		{#if c.noShows.length}<p>{t('meals.history.noShow', { rooms: c.noShows.map((r) => r || t('meals.kitchen.noRoom')).join(', ') })}</p>{/if}
	</section>
{/each}
{#if closes && !closes.length}<p>{t('meals.history.none')}</p>{/if}

<style>
	h3,
	p {
		margin: 0;
	}
	h3 {
		font: var(--font-title);
	}
</style>
