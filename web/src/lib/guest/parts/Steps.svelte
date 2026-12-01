<script lang="ts">
	import type { Booking } from '../booking.svelte.ts';

	let { b }: { b: Booking } = $props();
	const steps = ['room', 'details', 'done'] as const;
</script>

<nav data-part="steps" aria-label={b.t('guest.stepOf', { n: steps.indexOf(b.step) + 1, total: steps.length })}>
	{#each steps as s, i (s)}
		<span class:active={s === b.step} aria-current={s === b.step ? 'step' : undefined}>{i + 1}. {b.t(`guest.step.${s}`)}</span>
	{/each}
</nav>

<style>
	nav {
		display: flex;
		flex-wrap: wrap;
		gap: var(--space-4);
		padding: var(--space-3) max(var(--space-4), calc((100% - var(--page-width)) / 2 + var(--space-4)));
		font: var(--font-body);
		color: var(--color-text-muted);
	}
	.active {
		color: var(--color-text);
		font-weight: var(--font-weight-semibold);
	}
</style>
