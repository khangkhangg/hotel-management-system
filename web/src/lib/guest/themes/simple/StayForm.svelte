<script lang="ts">
	import Button from '#lib/ui/Button.svelte';
	import Field from '#lib/ui/Field.svelte';
	import type { Booking } from '#lib/guest/booking.svelte.ts';
	import Stepper from '#lib/guest/parts/Stepper.svelte';
	import { onScreen } from '#lib/guest/onScreen.ts';

	let { b, onscreen }: { b: Booking; onscreen?: (on: boolean) => void } = $props();
	const format = (iso: string, options: Intl.DateTimeFormatOptions) => (iso ? new Intl.DateTimeFormat(b.locale, { ...options, timeZone: 'UTC' }).format(new Date(`${iso}T00:00:00Z`)) : '');
	// Chromium opens the device's picker only from the icon, so a tap anywhere on the written date asks for it.
	const pick = (e: MouseEvent) => {
		try {
			(e.currentTarget as HTMLInputElement).showPicker?.();
		} catch {
			/* the input stays typable */
		}
	};
</script>

{#snippet date(label: string, value: string, set: (v: string) => void, min: string)}
	<label class="date">
		<span>{label}</span>
		<strong>
			<span class="long">{format(value, { weekday: 'long' })}</span>
			<span class="short">{format(value, { weekday: 'short' })}</span>
			<bdi>{format(value, { day: 'numeric', month: 'short' })}</bdi>
		</strong>
		<input type="date" {value} {min} oninput={(e) => set(e.currentTarget.value)} onclick={pick} />
	</label>
{/snippet}

<form aria-label={b.t('guest.chooseDates')} data-part="search" onsubmit={b.search}>
	{#if b.seller}<p class="seller"><strong>{b.t('guest.sellerPrice', { name: b.info.sellerName })}</strong> {b.t('guest.sellerNote')}</p>{/if}
	<div class="cells">
		{@render date(b.t('guest.arrival'), b.from, (v) => (b.from = v), b.info.today ?? '')}
		{@render date(b.t('guest.departure'), b.to, (v) => (b.to = v), b.from)}
		<div class="count"><Stepper {b} label={b.t('guest.adults')} min={1} max={16} bind:value={b.adults} /></div>
		<div class="count"><Stepper {b} label={b.t('guest.rooms')} min={1} max={4} bind:value={b.rooms} /></div>
		<div class="go" use:onScreen={(v) => onscreen?.(v)}><Button type="submit" block disabled={b.busy || b.nights < 1}>{b.t('guest.search')}</Button></div>
	</div>
	<details>
		<summary>{b.t('guest.children')}{b.seller ? '' : `${b.t('guest.comma')}${b.t('guest.promo')}`}</summary>
		<div class="more">
			<Stepper {b} label={b.t('guest.children')} min={0} max={8} bind:value={b.children} />
			{#each b.ages as age, i (i)}<Field label={b.t('guest.childAge', { n: i + 1 })} inputmode="numeric" bind:value={() => age, (v) => b.setAge(i, v)} />{/each}
			{#if !b.seller}<Field label={b.t('guest.promo')} bind:value={b.promo} error={b.promoError ? b.t('guest.promo.invalid') : undefined} />{/if}
		</div>
	</details>
</form>

<style>
	form {
		border-block: var(--simple-rule);
	}
	.cells {
		display: grid;
		grid-template-columns: 1fr 1fr;
	}
	.date,
	.count {
		position: relative;
		min-inline-size: 0;
		padding: 16px var(--simple-pad);
		border-block-end: var(--simple-line);
	}
	.date:nth-of-type(odd),
	.count:nth-child(3) {
		border-inline-end: var(--simple-line);
	}
	.date:focus-within {
		outline: 4px solid var(--palette-text);
		outline-offset: -4px;
	}
	.date > span {
		display: block;
		font-weight: 700;
	}
	.date strong {
		display: block;
		white-space: nowrap; /* "Dec 10" stays on one line, so both cards match */
		font: 900 min(56px, 10vw) / 58px var(--font-family);
		font-variant-numeric: tabular-nums;
	}
	.long {
		display: block;
		font-size: 26px;
		line-height: 32px;
		overflow-wrap: anywhere;
	}
	.short {
		display: none;
	}
	/* Month names in these scripts are long words, so they step down to fit half a phone. */
	:global(:root:is(:lang(ar), :lang(ur), :lang(hi), :lang(bn))) .date strong {
		font-size: 30px;
		overflow-wrap: anywhere;
		white-space: normal;
	}
	input {
		position: absolute;
		inset: 0;
		inline-size: 100%;
		block-size: 100%;
		margin: 0;
		padding: 0;
		opacity: 0;
		font-size: 16px;
		cursor: pointer;
	}
	.go {
		grid-column: 1 / -1;
		padding: 20px;
	}
	.go :global(.button) {
		font-size: 28px;
		font-weight: 900;
	}
	summary {
		padding-inline: var(--simple-pad);
		font-weight: 700;
		color: var(--color-text);
		border-block-start: var(--simple-line);
	}
	.more {
		display: flex;
		flex-wrap: wrap;
		gap: 16px 32px;
		align-items: end;
		padding: 8px var(--simple-pad) 20px;
	}
	.seller {
		padding: 12px var(--simple-pad);
		border-block-end: var(--simple-line);
	}
	@media (min-width: 1024px) {
		.cells {
			grid-template-columns: minmax(0, 360fr) minmax(0, 360fr) minmax(0, 220fr) minmax(0, 220fr) minmax(0, 280fr);
		}
		.date,
		.count {
			padding-block: 24px;
			border: 0;
			border-inline-end: var(--simple-line);
		}
		.date strong {
			font-size: clamp(40px, 4.4vw, 64px);
			line-height: 66px;
			white-space: nowrap;
		}
		.long {
			display: none;
		}
		.short {
			display: inline;
		}
		.go {
			grid-column: auto;
			display: flex;
			align-items: center;
			padding: 24px;
		}
	}
</style>
