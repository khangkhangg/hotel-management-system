<script lang="ts">
	import Button from '#lib/ui/Button.svelte';
	import Dialog from '#lib/ui/Dialog.svelte';
	import Calendar from '../../parts/Calendar.svelte';
	import type { Booking } from '../../booking.svelte.ts';
	import { below } from '../../narrow.ts';
	import Nights from './Nights.svelte';

	let { b, open = $bindable(false), onsearch }: { b: Booking; open?: boolean; onsearch: () => void } = $props();
	const narrow = below(640);

	function submit(event: SubmitEvent) {
		event.preventDefault();
		open = false;
		onsearch();
	}
	// Closing after a change searches again, so the rooms never stay empty.
	const close = () => {
		if (!b.searched) b.search();
	};
</script>

{#if open}
	<Dialog title={b.t('guest.yourNights')} closeLabel={b.t('guest.close')} full={narrow.current} bind:open onclose={close}>
		<form data-sheet="stay" onsubmit={submit}>
			<div class="chosen"><Nights {b} /></div>
			<Calendar {b} months={2} />
			<div class="go"><Button type="submit" block disabled={b.busy || b.nights < 1}>{b.t('guest.search')}</Button></div>
		</form>
	</Dialog>
{/if}

<style>
	form {
		display: flex;
		flex-direction: column;
		gap: 16px;
	}
	.chosen {
		padding: 12px 20px;
		border-radius: 20px;
		background: var(--palette-surface);
	}
	/* The button stays in reach while the months scroll. */
	.go {
		position: sticky;
		inset-block-end: -20px;
		margin-block-end: -20px;
		padding-block: 12px 20px;
		background: var(--color-page);
	}
	.go :global(.button) {
		min-block-size: 52px;
	}
</style>
