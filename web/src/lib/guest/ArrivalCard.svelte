<script lang="ts">
	import type { Snippet } from 'svelte';
	import Button from '#lib/ui/Button.svelte';
	import { qrSvg, wifiPayload, type Arrival } from './arrival.ts';

	// The "Your room" card. The page that shows it must pass an arrival only once the hotel's release rule is met.
	// `extra` is a slot for the My stay page, which adds the room's own link or tag note here.
	type Props = { arrival: Arrival; t: (key: string, params?: Record<string, string | number>) => string; extra?: Snippet };
	let { arrival, t, extra }: Props = $props();

	let copied = $state('');
	async function copy(key: string, value: string) {
		try {
			await navigator.clipboard.writeText(value);
			copied = key;
		} catch {
			copied = '';
		}
	}
</script>

<section class="card stack" aria-labelledby="arrival-title">
	<h2 id="arrival-title">{t('manage.arrival.title')}</h2>
	{#if arrival.text}<p dir="auto">{arrival.text}</p>{/if}
	{#each arrival.rooms as room (room.number)}
		<div class="stack">
			<p>{t('manage.arrival.room')}: <strong><bdi>{room.number}</bdi></strong></p>
			{#if room.doorCode}
				<p class="row">
					<span>{t('manage.arrival.doorCode')}: <strong class="code"><bdi>{room.doorCode}</bdi></strong></span>
					<Button variant="secondary" onclick={() => copy(`door${room.number}`, room.doorCode)}>{copied === `door${room.number}` ? t('manage.arrival.copied') : t('manage.arrival.copy')}</Button>
				</p>
			{/if}
			{#if room.note}<p class="muted" dir="auto">{room.note}</p>{/if}
			{#if room.wifiName}
				<div class="wifi">
					<div class="stack">
						<p>{t('manage.arrival.wifiName')}: <strong><bdi>{room.wifiName}</bdi></strong></p>
						{#if room.wifiPassword}
							<p class="row">
								<span>{t('manage.arrival.wifiPassword')}: <strong class="code"><bdi>{room.wifiPassword}</bdi></strong></span>
								<Button variant="secondary" onclick={() => copy(`wifi${room.number}`, room.wifiPassword)}>{copied === `wifi${room.number}` ? t('manage.arrival.copied') : t('manage.arrival.copy')}</Button>
							</p>
						{/if}
						<p class="muted">{t('manage.arrival.scan')}</p>
					</div>
					<div class="qr" role="img" aria-label={t('manage.arrival.wifiName')}>
						<!-- eslint-disable-next-line svelte/no-at-html-tags -- the markup comes from the QR library, never from the guest or hotel text -->
						{@html qrSvg(wifiPayload(room.wifiName, room.wifiPassword))}
					</div>
				</div>
			{/if}
		</div>
	{/each}
	{@render extra?.()}
</section>

<style>
	h2 { margin: 0; font: var(--font-heading); }
	p { margin: 0; font: var(--font-body); }
	.card {
		padding: var(--space-4);
		border: var(--border-width) solid var(--color-border);
		border-radius: var(--radius-md);
		background: var(--color-surface);
	}
	.stack { display: flex; flex-direction: column; gap: var(--space-4); }
	.row { display: flex; flex-wrap: wrap; align-items: center; justify-content: space-between; gap: var(--space-4); }
	.muted { color: var(--color-text-muted); }
	.code { font-variant-numeric: tabular-nums; }
	.wifi { display: flex; flex-wrap: wrap; gap: var(--space-4); align-items: center; }
	.qr { inline-size: min(100%, calc(var(--form-width) / 3)); flex: none; background: var(--color-surface); padding: var(--space-2); border-radius: var(--radius-md); }
	.qr :global(svg) { display: block; width: 100%; height: auto; }
</style>
