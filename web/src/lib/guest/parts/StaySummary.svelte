<script lang="ts">
	import type { Booking } from '../booking.svelte.ts';
	import MonthlyLedger from '../MonthlyLedger.svelte';
	import { below } from '../narrow.ts';
	import { vatForStay } from '../stay.ts';

	let { b }: { b: Booking } = $props();
	const narrow = below(640);
	const q = $derived(b.current);
	// An offer carries food at its own rate, so the room's VAT line would be wrong for it.
	const vat = $derived(q && b.info.legal.vatPercent && !b.chosen?.offer && !q.monthly ? vatForStay(q.total, b.from, b.to, b.info.legal.vatPercent, b.info.legal.vatPeriods) : null);
</script>

{#snippet lines()}
	<ul class="plain">
		{#each q?.lines ?? [] as l, i (i)}<li class="line"><span>{l.description}</span><bdi>{b.money(l.amount)}</bdi></li>{/each}
	</ul>
{/snippet}

{#if q}
	<aside class="card" data-part="summary" aria-label={b.t('guest.yourStay')}>
		<h2>{b.t('guest.yourStay')}</h2>
		<p>{b.nRooms > 1 ? `${b.nRooms} × ` : ''}{b.typeName}</p>
		<p><bdi>{b.from}</bdi> → <bdi>{b.to}</bdi> · {b.t('guest.nights', { count: b.nights })}</p>
		<p>{b.t('guest.stay.guests', { adults: +b.adults || 1, children: +b.children || 0 })}</p>
		{#if q.monthly}
			<MonthlyLedger monthly={q.monthly} locale={b.locale} money={b.money} t={b.t} />
		{:else}
			{#if narrow.current}
				<details><summary>{b.t('guest.priceDetails')}</summary>{@render lines()}</details>
			{:else}
				{@render lines()}
			{/if}
			<p class="line total"><span>{b.t('guest.total')} <span class="muted">{b.t('guest.withTaxes')}</span></span><strong><bdi>{b.money(q.total)}</bdi></strong></p>
			{#if vat}<p class="muted">{vat.rates.length === 1 ? b.t('guest.vat', { rate: vat.rates[0], amount: b.money(vat.amount) }) : b.t('guest.vatMixed', { rates: vat.rates.map((r) => r + '%').join(' / '), amount: b.money(vat.amount) })}</p>{/if}
			{#if b.terms}<p class="muted" data-rule>{b.t(b.terms.key, b.terms.params)}</p>{/if}
		{/if}
		{#if b.info.checkIn}<p class="muted">{b.t('guest.checkin.time', { time: b.info.checkIn })}</p>{/if}
		{#if b.info.legal.phone}<p class="muted"><bdi>{b.info.legal.phone}</bdi></p>{/if}
	</aside>
{/if}
