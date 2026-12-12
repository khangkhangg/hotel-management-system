<script lang="ts">
	type Props = { label: string; checked?: boolean; hideLabel?: boolean; disabled?: boolean; describedby?: string; short?: string };
	let { label, checked = $bindable(false), hideLabel = false, disabled = false, describedby, short }: Props = $props();
	const id = $props.id();
</script>

<div class="check">
	<input {id} type="checkbox" bind:checked {disabled} aria-describedby={describedby} aria-label={short ? label : undefined} />
	<label for={id} class:visually-hidden={hideLabel}>{short ?? label}</label>
</div>

<style>
	.check {
		position: relative;
		display: flex;
		align-items: center;
		gap: var(--gap-related);
		min-block-size: var(--control-height);
	}
	input {
		inline-size: var(--size-checkbox);
		block-size: var(--size-checkbox);
		margin: 0;
		accent-color: var(--color-action);
	}
	input:focus-visible {
		outline: var(--border-width-strong) solid var(--color-focus);
		outline-offset: var(--border-width-strong);
	}
	label::before {
		content: '';
		position: absolute;
		inset-block: 0;
		inset-inline-start: 0;
		inline-size: var(--control-height);
	}
	label {
		display: flex;
		align-items: center;
		min-block-size: var(--control-height);
		font: var(--font-body);
		color: var(--color-text);
	}
</style>
