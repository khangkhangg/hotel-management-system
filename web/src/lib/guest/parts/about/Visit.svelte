<script lang="ts">
	// Where the hotel is, how to reach it, and when the desk opens. Shows only what the owner has filled in.
	import Button from '#lib/ui/Button.svelte';
	import Fold from './Fold.svelte';
	import Icon, { type IconName } from '#lib/ui/Icon.svelte';
	import type { Booking } from '../../booking.svelte.ts';
	import { directionsUrl, embedUrl, hoursText, telHref, waHref } from '../../visit.ts';

	// times: the stay facts above already say check-in and check-out, so the page can leave them out here.
	let { b, times = true }: { b: Booking; times?: boolean } = $props();

	const address = $derived(b.info.address || b.info.legal.address);
	const phone = $derived(b.info.legal.phone);
	const email = $derived(b.info.legal.email);
	const wa = $derived(b.info.visit?.whatsapp ?? '');
	const hours = $derived(hoursText(b.info.checkIn, b.info.visit?.checkOut ?? ''));
	const directions = $derived(directionsUrl(address, b.mapUrl));
	const embed = $derived(embedUrl(address, b.mapUrl));
	const desk = $derived(b.info.visit?.deskHours ?? '');
	const dists = $derived(b.info.visit?.distances ?? []);
	const clock = $derived(times ? [hours.checkIn && b.t('guest.checkin.time', { time: hours.checkIn }), hours.checkOut && b.t('guest.checkout.time', { time: hours.checkOut })].filter(Boolean) : []);
	const any = $derived(!!(address || phone || email || wa || clock.length || desk || dists.length || embed));
	const reach = $derived(
		(
			[
				['phone', 'guest.phone', phone, telHref(phone), ''],
				['chat', 'guest.whatsapp', wa, waHref(wa), '_blank'],
				['mail', 'guest.email', email, `mailto:${email}`, '']
			] as [IconName, string, string, string, string][]
		).filter(([, , value]) => value)
	);
</script>

{#if any}
	<section class="visit" class:with-map={!!embed} data-part="visit" aria-label={b.t('guest.findUs')}>
		<Fold title={b.t('guest.findUs')}>
		<div class="body">
		<div class="info">
			{#if address}
				<div class="entry">
					<span class="mark"><Icon name="pin" /></span>
					<div class="text"><span class="label">{b.t('guest.address')}</span><span dir="auto">{address}</span></div>
				</div>
			{/if}
			{#if directions && !embed}
				<div class="go"><Button variant="secondary" href={directions}>{b.t('guest.directions')}</Button></div>
			{/if}
			{#each reach as [icon, label, value, href, target] (label)}
				<a class="entry link" {href} target={target || undefined} rel={target ? 'noopener' : undefined}>
					<span class="mark"><Icon name={icon} /></span>
					<span class="text"><span class="label">{b.t(label)}</span><bdi dir="ltr">{value}</bdi></span>
				</a>
			{/each}
			{#if desk}
				<div class="entry">
					<span class="mark"><Icon name="clock" /></span>
					<div class="text"><span class="label">{b.t('guest.deskHours')}</span><span dir="auto">{desk}</span></div>
				</div>
			{/if}
			{#if clock.length}
				<div class="entry">
					<span class="mark"><Icon name="key" /></span>
					<div class="text"><span class="label">{b.t('guest.facts.times')}</span>{#each clock as line (line)}<span>{line}</span>{/each}</div>
				</div>
			{/if}
			{#if dists.length}
				<ul class="dists" aria-label={b.t('guest.nearby')}>
					{#each dists as d (d.label)}<li><span>{d.label}</span> <bdi dir="ltr">{b.t(d.unit === 'min' ? 'guest.distMin' : 'guest.distKm', { n: String(d.amount) })}</bdi></li>{/each}
				</ul>
			{/if}
		</div>
		{#if embed}
			<div class="map-box">
				<iframe class="map" title={b.t('guest.mapTitle')} src={embed} loading="lazy" referrerpolicy="no-referrer"></iframe>
				<p class="map-fallback"><a class="link" href={directions} target="_blank" rel="noopener noreferrer">{b.t('guest.directions')}</a></p>
			</div>
		{/if}
		</div>
		</Fold>
	</section>
{/if}

<style>
	.body {
		display: grid;
		grid-template-columns: minmax(0, 1fr);
		gap: var(--space-6);
	}
	.visit {
		min-inline-size: 0;
		padding: var(--space-6);
		border: var(--border-width) solid var(--color-border);
		border-radius: var(--radius-md);
		background: var(--color-surface);
		text-align: start;
	}
	@media (min-width: 640px) {
		.visit.with-map .body {
			grid-template-columns: minmax(0, 1fr) minmax(0, 1fr);
		}
	}
	.info {
		display: flex;
		flex-direction: column;
		gap: var(--space-2);
		min-inline-size: 0;
	}
	.entry {
		display: flex;
		align-items: center;
		gap: var(--space-4);
		min-block-size: var(--control-height);
		color: var(--color-text);
		text-decoration: none;
	}
	.link:hover .text bdi {
		text-decoration: underline;
	}
	.mark {
		display: grid;
		place-items: center;
		flex: none;
		inline-size: var(--control-height);
		block-size: var(--control-height);
		border-radius: var(--radius-full);
		background: var(--color-surface-muted);
		color: var(--color-action-ink);
	}
	.text {
		display: flex;
		flex-direction: column;
		min-inline-size: 0;
		font: var(--font-body);
		overflow-wrap: anywhere;
	}
	.label {
		color: var(--color-text-muted);
		font: var(--font-caption);
	}
	.go {
		padding-inline-start: calc(var(--control-height) + var(--space-4));
	}
	.dists {
		display: flex;
		flex-direction: column;
		margin: var(--space-2) 0 0;
		padding: 0;
		list-style: none;
		border-block-start: var(--border-width) solid var(--color-border);
		font: var(--font-body);
	}
	.dists li {
		display: flex;
		justify-content: space-between;
		gap: var(--space-4);
		padding-block: var(--space-2);
	}
	.map-box {
		display: flex;
		flex-direction: column;
		gap: var(--space-2);
		min-inline-size: 0;
	}
	.map-fallback {
		margin: 0;
	}
	.map-fallback a {
		color: var(--color-action-ink);
		display: inline-flex;
		align-items: center;
		min-block-size: var(--control-height);
		font: var(--font-control);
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
