<script lang="ts">
	import Button from '#lib/ui/Button.svelte';
	import Dialog from '#lib/ui/Dialog.svelte';
	import Field from '#lib/ui/Field.svelte';
	import Icon from '#lib/ui/Icon.svelte';
	import type { Booking } from '#lib/guest/booking.svelte.ts';
	import Calendar from '#lib/guest/parts/Calendar.svelte';
	import Stepper from '#lib/guest/parts/Stepper.svelte';

	let { b, narrow }: { b: Booking; narrow: boolean } = $props();
	let open = $state(false);
	let root = $state<HTMLElement>();

	const day = (iso: string) => (iso ? new Intl.DateTimeFormat(b.locale, { weekday: 'short', day: 'numeric', month: 'short', timeZone: 'UTC' }).format(new Date(`${iso}T00:00:00Z`)) : '');
	const guests = $derived(`${b.t('guest.adults')} ${+b.adults || 1}${b.nChildren ? `, ${b.t('guest.children')} ${b.nChildren}` : ''}`);
	const from = $derived(Math.min(...b.cards.flatMap((c) => c.from ?? [])));

	function search(event: SubmitEvent) {
		open = false;
		b.search(event);
	}
</script>

<svelte:window
	onpointerdown={(e) => {
		if (open && !narrow && !root?.contains(e.target as Node)) open = false;
	}}
	onkeydown={(e) => {
		if (e.key === 'Escape') open = false;
	}}
/>

{#snippet form()}
	<form onsubmit={search}>
		<Calendar {b} months={2} />
		<div>
			<Stepper {b} label={b.t('guest.adults')} min={1} max={16} bind:value={b.adults} />
			<Stepper {b} label={b.t('guest.children')} min={0} max={8} bind:value={b.children} />
			{#each b.ages as age, i (i)}<Field label={b.t('guest.childAge', { n: i + 1 })} inputmode="numeric" bind:value={() => age, (v) => b.setAge(i, v)} />{/each}
			<Stepper {b} label={b.t('guest.rooms')} min={1} max={4} bind:value={b.rooms} />
			{#if !b.seller}<Field label={b.t('guest.promo')} bind:value={b.promo} error={b.promoError ? b.t('guest.promo.invalid') : undefined} />{/if}
		</div>
		<div class="submit"><Button type="submit" block disabled={b.busy || b.nights < 1}>{b.t('guest.search.short')}</Button></div>
	</form>
{/snippet}

{#snippet cell(label: string, value: string)}
	<button type="button" class="cell" aria-expanded={open} onclick={() => (open = !open)}>
		<span class="label">{label}</span><strong><bdi>{value}</bdi></strong>
	</button>
{/snippet}

<div class="search" class:wide={!narrow} data-part="search-bar" role="search" aria-label={b.t('guest.chooseDates')} bind:this={root}>
	{#if narrow}
		<button type="button" class="one" onclick={() => (open = true)}>
			<span class="what">
				<strong><bdi>{day(b.from)}</bdi> – <bdi>{day(b.to)}</bdi>, {guests}</strong>
				{#if Number.isFinite(from)}<span class="label">{b.t('guest.roomsFrom', { amount: b.money(from) })}</span>{/if}
			</span>
			<span class="go">{b.t('guest.change')} <Icon name="down" /></span>
		</button>
		{#if open}
			<Dialog title={b.t('guest.chooseDates')} closeLabel={b.t('guest.close')} full bind:open>
				<div class="dates">
					<p>{b.t('guest.arrive')}<strong><bdi>{day(b.from)}</bdi></strong></p>
					<p>{b.t('guest.leave')}<strong><bdi>{day(b.to)}</bdi></strong></p>
					<p>{b.t('guest.nights', { count: b.nights })}</p>
				</div>
				<div class="sheet">{@render form()}</div>
			</Dialog>
		{/if}
	{:else}
		<div class="cells">
			{@render cell(b.t('guest.arrive'), day(b.from))}
			{@render cell(b.t('guest.leave'), day(b.to))}
			{@render cell(b.t('guest.guests'), guests)}
			{@render cell(b.t('guest.rooms'), String(b.nRooms))}
			<div class="end"><Button disabled={b.busy || b.nights < 1} onclick={() => ((open = false), b.search())}>{b.t('guest.search.short')}</Button></div>
		</div>
		{#if open}<div class="drop">{@render form()}</div>{/if}
	{/if}
</div>

<style>
	.search {
		position: relative;
		color: var(--color-text);
		text-align: start;
	}
	.wide {
		block-size: 100%;
	}
	.cells,
	.one {
		display: flex;
		inline-size: 100%;
		box-sizing: border-box;
		background: var(--palette-surface);
		border: 1px solid var(--palette-border-strong);
		border-radius: 8px;
	}
	.cells {
		block-size: 100%;
	}
	button.cell,
	.one {
		font: inherit;
		color: inherit;
		text-align: start;
		cursor: pointer;
	}
	.cell {
		flex: 1;
		min-inline-size: 0;
		display: flex;
		flex-direction: column;
		justify-content: center;
		padding: 0 24px;
		border: 0;
		border-inline-end: 1px solid var(--palette-border-strong);
		background: none;
	}
	.cell strong {
		font-size: 18px;
		white-space: nowrap;
		overflow: hidden;
		text-overflow: ellipsis;
		max-inline-size: 100%;
	}
	.label {
		display: block;
		font-size: 14px;
		line-height: 20px;
		color: var(--color-text-muted);
	}
	.end {
		display: flex;
		align-items: center;
		padding-inline: 11px;
	}
	.end :global(.button) {
		min-inline-size: 128px;
	}
	.one {
		align-items: center;
		justify-content: space-between;
		gap: 12px;
		min-block-size: 72px;
		padding: 8px 20px;
	}
	.what {
		display: flex;
		flex-direction: column;
		font-size: 15px;
		line-height: 22px;
	}
	.go {
		display: flex;
		align-items: center;
		gap: 6px;
	}
	.drop {
		position: absolute;
		inset-inline: 0;
		inset-block-start: calc(100% + 8px);
		max-block-size: 70vh;
		overflow-y: auto;
		margin-inline: auto;
		max-inline-size: 760px;
		min-inline-size: min(700px, 90vw);
		padding: 20px;
		background: var(--palette-surface);
		border: 1px solid var(--palette-border-strong);
		z-index: 6;
	}
	.dates {
		padding: 8px 20px 24px;
		background: var(--modern-navy);
		color: var(--modern-on-navy);
	}
	.dates p {
		margin-block-end: 8px;
		font-size: 14px;
	}
	.dates strong {
		display: block;
		font: 600 44px / 48px var(--modern-serif);
	}
	.sheet {
		padding-inline: 6px;
	}
	.sheet :global([data-part='stepper']) {
		padding-inline: 14px;
	}
	.sheet .submit {
		position: sticky;
		inset-block-end: 0;
		padding: 12px 14px;
		background: var(--palette-surface);
		border-block-start: 1px solid var(--palette-border);
	}
</style>
