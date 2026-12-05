<script lang="ts">
	import Button from '#lib/ui/Button.svelte';
	import Dialog from '#lib/ui/Dialog.svelte';
	import Field from '#lib/ui/Field.svelte';
	import type { Booking } from '../booking.svelte.ts';

	let { b }: { b: Booking } = $props();
	let open = $state(false);
	const day = (iso: string) => (iso ? new Intl.DateTimeFormat(b.locale, { weekday: 'short', day: 'numeric', month: 'short', timeZone: 'UTC' }).format(new Date(`${iso}T00:00:00Z`)) : '');

	function search(event: SubmitEvent) {
		open = false;
		b.search(event);
	}
</script>

{#snippet fields()}
	<form onsubmit={search}>
		<Field label={b.t('guest.arrival')} type="date" bind:value={b.from} />
		<Field label={b.t('guest.departure')} type="date" bind:value={b.to} />
		<Field label={b.t('guest.adults')} inputmode="numeric" bind:value={b.adults} />
		<Field label={b.t('guest.children')} inputmode="numeric" bind:value={b.children} />
		{#each b.ages as age, i (i)}<Field label={b.t('guest.childAge', { n: i + 1 })} inputmode="numeric" bind:value={() => age, (v) => b.setAge(i, v)} />{/each}
		<Field label={b.t('guest.rooms')} inputmode="numeric" bind:value={b.rooms} />
		{#if !b.seller}<Field label={b.t('guest.promo')} bind:value={b.promo} error={b.promoError ? b.t('guest.promo.invalid') : undefined} />{#if b.promoError}<Button variant="quiet" onclick={b.removePromo}>{b.t('guest.promo.remove')}</Button>{/if}{/if}
		<Button type="submit" disabled={b.busy || b.nights < 1}>{b.t('guest.search')}</Button>
	</form>
{/snippet}

<div data-part="search">
	{#if b.seller}<p class="seller"><strong>{b.t('guest.sellerPrice', { name: b.info.sellerName })}</strong> <span class="muted">{b.t('guest.sellerNote')}</span></p>{/if}
	<!-- CSS picks the bar or the fields, so the server's drawing is already right on a phone. -->
	<button type="button" class="bar" onclick={() => (open = true)}>
		<span><bdi>{day(b.from)}</bdi> – <bdi>{day(b.to)}</bdi> · {b.t('guest.nights', { count: b.nights })} · {b.t('guest.adults')} {b.adults} · {b.t('guest.rooms')} {b.rooms}</span>
		<strong>{b.t('guest.change')}</strong>
	</button>
	{#if open}
		<Dialog title={b.t('guest.chooseDates')} closeLabel={b.t('guest.close')} full bind:open>{@render fields()}</Dialog>
	{:else}
		<div class="inline">{@render fields()}</div>
	{/if}
</div>

<style>
	form {
		display: grid;
		grid-template-columns: repeat(auto-fit, minmax(var(--field-min), 1fr));
		align-items: end;
		gap: var(--gap-related);
	}
	@media (max-width: 639px) {
		form > :global(button[type='submit']) {
			grid-column: 1 / -1;
		}
	}
	.seller {
		margin-block-end: var(--space-3);
	}
	.bar {
		display: flex;
		justify-content: space-between;
		align-items: center;
		gap: var(--space-3);
		inline-size: 100%;
		min-block-size: var(--control-height);
		padding: var(--space-2) var(--space-3);
		border: var(--border-width) solid var(--color-border-button);
		border-radius: var(--radius-control);
		background: var(--color-surface);
		color: var(--color-text);
		font: var(--font-body);
		text-align: start;
		cursor: pointer;
	}
	strong {
		color: var(--color-action-ink);
	}
	.inline {
		display: none;
	}
	@media (min-width: 640px) {
		.bar {
			display: none;
		}
		.inline {
			display: block;
		}
	}
</style>
