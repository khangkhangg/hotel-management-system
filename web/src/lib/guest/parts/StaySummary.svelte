<script lang="ts">
	import type { Booking } from '../booking.svelte.ts';
	import MonthlyLedger from '../MonthlyLedger.svelte';
	import { below } from '../narrow.ts';
	import { guestDay, plainDates } from '../monthly.ts';
	import { roomFirst, vatLine } from '../stay.ts';

	let { b }: { b: Booking } = $props();
	const narrow = below(640);
	const q = $derived(b.current);
	// An offer carries food at its own rate, so the room's VAT line would be wrong for it.
	const vat = $derived(q && !b.chosen?.offer && !q.monthly ? vatLine(b, q.total) : '');
</script>

{#snippet lines()}
	<ul class="plain">
		{#each roomFirst(q?.lines ?? [], b.typeName) as l, i (i)}<li class="line"><span>{b.extraName(plainDates(l.description, b.locale))}</span><bdi>{b.money(l.amount)}</bdi></li>{/each}
	</ul>
{/snippet}

{#if q}
	<aside class="card" data-part="summary" aria-label={b.t('guest.yourStay')}>
		{#if narrow.current && !q.monthly}
			<!-- On a phone the form comes first: the stay shrinks to one line the guest can open. -->
			<details data-part="fold">
				<summary class="folded"><strong>{b.typeName}</strong> · <bdi>{guestDay(b.from, b.locale)} → {guestDay(b.to, b.locale)}</bdi> · <bdi>{b.money(q.total)}</bdi></summary>
				{@render body()}
			</details>
		{:else}
			{@render body()}
		{/if}
	</aside>
{/if}

{#snippet body()}
	{#if q}
		<h2>{b.t('guest.yourStay')}</h2>
		<p>{b.nRooms > 1 ? `${b.nRooms} × ` : ''}{b.typeName}</p>
		<p><bdi>{guestDay(b.from, b.locale)}</bdi> → <bdi>{guestDay(b.to, b.locale)}</bdi> · {b.t('guest.nights', { count: b.nights })}</p>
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
			{#if vat}<p class="muted">{vat}</p>{/if}
			{#if b.terms}<p class="muted" data-rule>{b.t(b.terms.key, b.terms.params)}</p>{/if}
		{/if}
		{#if b.info.checkIn}<p class="muted">{b.t('guest.checkin.time', { time: b.info.checkIn })}</p>{/if}
		{#if b.info.legal.phone}<p class="muted"><bdi>{b.info.legal.phone}</bdi></p>{/if}
	{/if}
{/snippet}

<style>
	/* Beside the form the summary stays in view while the guest fills it in. */
	@media (min-width: 1024px) {
		aside {
			position: sticky;
			inset-block-start: var(--space-4);
		}
	}
</style>
