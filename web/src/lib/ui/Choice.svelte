<script lang="ts">
	import Segmented from './Segmented.svelte';
	import Select from './Select.svelte';

	type Option = { id: string; label: string };
	type Props = { label: string; options: Option[]; value: string; onchange: (id: string) => void; chips?: boolean; hideLabel?: boolean };
	let { label, options, value, onchange, chips = false, hideLabel = false }: Props = $props();
	const labelId = $props.id();
</script>

<!-- Design system, Avoid 12: no dropdown for 5 options or fewer. One option is a fact, not a choice. Four long names do not fit side by side, so they get a dropdown. -->
{#if options.length > 5 || (options.length > 3 && options.some((o) => o.label.length > 14))}
	<Select {label} {options} {value} {onchange} />
{:else}
	<div class="choice" role="group" aria-labelledby={labelId}>
		<span id={labelId} class="label" class:visually-hidden={hideLabel}>{label}</span>
		{#if options.length === 1}
			<span class="fact">{options[0].label}</span>
		{:else}
			<Segmented {options} {value} {onchange} {chips} />
		{/if}
	</div>
{/if}

<style>
	.choice {
		display: flex;
		flex-direction: column;
		gap: var(--gap-tight);
	}
	.label {
		font: var(--font-label);
		color: var(--color-text-subtle);
	}
	/* A choice runs as wide as the fields around it. */
	.choice :global(.segmented:not(.chips, .many)) {
		display: grid;
		inline-size: 100%;
		max-inline-size: none;
	}

	.fact {
		padding-inline: var(--pad-control-x);
		border: var(--border-width) solid var(--color-border-input);
		border-radius: var(--radius-control);
		background: var(--color-surface-muted);
		display: flex;
		align-items: center;
		min-block-size: var(--control-height);
		font: var(--font-body);
	}
</style>
