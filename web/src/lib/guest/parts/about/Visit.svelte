<script lang="ts">
	// Where the hotel is, how to reach it, and when the desk opens. Shows only what the owner has filled in.
	import type { Booking } from '../../booking.svelte.ts';
	import { directionsUrl, embedUrl, hoursText, telHref, waHref } from '../../visit.ts';

	let { b }: { b: Booking } = $props();

	const address = $derived(b.info.address || b.info.legal.address);
	const phone = $derived(b.info.legal.phone);
	const email = $derived(b.info.legal.email);
	const wa = $derived(b.info.visit?.whatsapp ?? '');
	const hours = $derived(hoursText(b.info.checkIn, b.info.visit?.checkOut ?? ''));
	const directions = $derived(directionsUrl(address, b.mapUrl));
	const embed = $derived(embedUrl(address, b.mapUrl));
	const desk = $derived(b.info.visit?.deskHours ?? '');
	const dists = $derived(b.info.visit?.distances ?? []);
	const any = $derived(!!(address || phone || email || wa || hours.checkIn || hours.checkOut || desk || dists.length));
</script>

{#if any}
	<section class="visit" data-part="visit" aria-label={b.t('guest.location')}>
		<h2>{b.t('guest.findUs')}</h2>
		<div class="info">
			{#if address}
				<h3>{b.t('guest.location')}</h3>
				<p dir="auto">{address}</p>
				{#if directions && !embed}<a class="link" href={directions} target="_blank" rel="noopener">{b.t('guest.directions')}</a>{/if}
			{/if}
			{#if phone || email || wa}
				<h3>{b.t('guest.contact')}</h3>
				<ul class="ways">
					{#if phone}<li><a class="link" href={telHref(phone)}><bdi dir="ltr">{phone}</bdi></a></li>{/if}
					{#if wa}<li><a class="link" href={waHref(wa)} target="_blank" rel="noopener">{b.t('guest.whatsapp')}</a></li>{/if}
					{#if email}<li><a class="link" href={`mailto:${email}`}><bdi dir="ltr">{email}</bdi></a></li>{/if}
				</ul>
			{/if}
			{#if dists.length}
			<h3>{b.t('guest.nearby')}</h3>
			<ul class="dists">
				{#each dists as d (d.label)}<li><span>{d.label}</span> <bdi dir="ltr">{b.t(d.unit === 'min' ? 'guest.distMin' : 'guest.distKm', { n: String(d.amount) })}</bdi></li>{/each}
			</ul>
		{/if}
		{#if desk}
			<h3>{b.t('guest.deskHours')}</h3>
			<p dir="auto">{desk}</p>
		{/if}
		{#if hours.checkIn || hours.checkOut}
				<h3>{b.t('guest.reception')}</h3>
				<p>
					{#if hours.checkIn}{b.t('guest.checkinLabel')} <bdi>{hours.checkIn}</bdi>{/if}
					{#if hours.checkIn && hours.checkOut} · {/if}
					{#if hours.checkOut}{b.t('guest.checkoutLabel')} <bdi>{hours.checkOut}</bdi>{/if}
				</p>
			{/if}
		</div>
		{#if embed}
			<div class="map-box">
				<iframe class="map" title={b.t('guest.mapTitle')} src={embed} loading="lazy" referrerpolicy="no-referrer"></iframe>
				<p class="map-fallback"><a class="link" href={directions} target="_blank" rel="noopener noreferrer">{b.t('guest.directions')}</a></p>
			</div>
		{/if}
	</section>
{/if}

<style>
	.visit {
		display: grid;
		gap: var(--space-6);
		text-align: start;
	}
	@media (min-width: 640px) {
		.visit:has(.map) {
			grid-template-columns: 1fr 1fr;
		}
	}
	.info {
		display: flex;
		flex-direction: column;
		gap: var(--space-2);
	}
	h2 {
		grid-column: 1 / -1;
		margin: 0;
	}
	h3 {
		margin: var(--space-3) 0 0;
	}
	h3:first-child {
		margin-block-start: 0;
	}
	p,
	ul {
		margin: 0;
		padding: 0;
		list-style: none;
	}
	.dists li {
		display: flex;
		justify-content: space-between;
		gap: var(--gap-related);
	}
	.ways {
		display: flex;
		flex-direction: column;
	}
	.link {
		display: inline-flex;
		align-items: center;
		gap: var(--gap-related);
		min-block-size: var(--control-height);
		min-inline-size: var(--control-height);
		color: var(--color-action-ink);
	}
	.map-box {
		display: flex;
		flex-direction: column;
		gap: var(--space-2);
	}
	.map-fallback {
		margin: 0;
	}
	.map {
		flex: 1;
		inline-size: 100%;
		block-size: 100%;
		min-block-size: var(--card-min);
		border: var(--border-width) solid var(--color-border);
		border-radius: var(--radius-md);
	}
</style>
