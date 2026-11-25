<script lang="ts">
	// An on/off setting that takes effect at once. The state is a word as well as a position, so it
	// does not depend on colour. The button is the 44px touch target.
	type Props = { label: string; checked: boolean; on: string; off: string; disabled?: boolean; onchange: (value: boolean) => void };
	let { label, checked, on, off, disabled = false, onchange }: Props = $props();
</script>

<button type="button" class="switch" role="switch" aria-checked={checked} aria-label={label} {disabled} onclick={() => onchange(!checked)}>
	<span class="track" aria-hidden="true"><span class="knob"></span></span>
	<span class="word">{checked ? on : off}</span>
</button>

<style>
	.switch {
		display: inline-flex;
		align-items: center;
		gap: var(--gap-related);
		min-block-size: var(--control-height);
		padding: var(--space-0) var(--space-2);
		border: 0;
		border-radius: var(--radius-md);
		background: transparent;
		color: var(--color-text);
		font: var(--font-control);
		cursor: pointer;
	}
	.switch:disabled {
		cursor: not-allowed;
		opacity: 0.6;
	}
	.switch:focus-visible {
		outline: var(--border-width-strong) solid var(--color-focus);
		outline-offset: var(--border-width-strong);
	}
	.track {
		display: inline-flex;
		align-items: center;
		inline-size: calc(var(--size-checkbox) * 2.2);
		block-size: calc(var(--size-checkbox) * 1.2);
		padding: calc(var(--space-1) / 2);
		box-sizing: border-box;
		border-radius: var(--radius-full);
		background: var(--color-border-input);
	}
	.knob {
		inline-size: var(--size-checkbox);
		block-size: var(--size-checkbox);
		border-radius: var(--radius-full);
		background: var(--color-surface);
		transition: transform var(--duration-fast) var(--ease-standard);
	}
	[aria-checked='true'] .track {
		background: var(--color-action);
	}
	[aria-checked='true'] .knob {
		transform: translateX(var(--size-checkbox));
	}
	.word {
		min-inline-size: var(--space-8);
		text-align: start;
	}
	@media (prefers-reduced-motion: reduce) {
		.knob {
			transition: none;
		}
	}
</style>
