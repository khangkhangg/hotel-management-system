<script lang="ts">
	import Button from '#lib/ui/Button.svelte';
	import type { Booking } from '../booking.svelte.ts';

	type Props = { b: Booking; label: string; value: string; min: number; max: number };
	let { b, label, value = $bindable(), min, max }: Props = $props();
	const n = $derived(Math.floor(+value) || 0);
</script>

<div class="stepper" data-part="stepper" role="group" aria-label={label}>
	<span>{label}</span>
	<Button variant="secondary" icon="minus" iconOnly disabled={n <= min} onclick={() => (value = String(n - 1))}>{b.t('guest.fewer', { label })}</Button>
	<output><bdi>{n}</bdi></output>
	<Button variant="secondary" icon="plus" iconOnly disabled={n >= max} onclick={() => (value = String(n + 1))}>{b.t('guest.more', { label })}</Button>
</div>

<style>
	.stepper {
		display: flex;
		align-items: center;
		gap: var(--gap-related);
	}
	span {
		flex: 1;
	}
	output {
		min-inline-size: var(--space-6);
		text-align: center;
	}
</style>
