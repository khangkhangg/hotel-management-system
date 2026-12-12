<script lang="ts">
	type Option = { id: string; label: string };
	type Props = { options: Option[]; value?: string; onchange?: (id: string) => void; tabs?: boolean; chips?: boolean; label?: string };
	let { options, value = $bindable(), onchange, tabs = false, chips = false, label }: Props = $props();

	const index = $derived(options.findIndex((o) => o.id === value));

	function pick(id: string) {
		value = id;
		onchange?.(id);
	}
</script>

<div class="segmented" class:chips class:wide={options.length > 4} class:fit={options.length > 4 && options.reduce((n, o) => n + o.label.length, 0) <= 30} class:many={options.length > 3 || options.reduce((n, o) => n + o.label.length, 0) > 34} role={tabs ? 'tablist' : label ? 'group' : undefined} aria-label={label} class:none={index < 0} style="--count: {options.length}; --index: {index}">
	<span class="thumb"></span>
	{#each options as option (option.id)}
		<button type="button" role={tabs ? 'tab' : undefined} aria-pressed={tabs ? undefined : option.id === value} aria-selected={tabs ? option.id === value : undefined} onclick={() => pick(option.id)}>{option.label}</button>
	{/each}
</div>

<style>
	.segmented {
		position: relative;
		display: inline-grid;
		max-inline-size: calc(var(--count) * var(--form-width) / 2); /* a wide screen does not spread the choices across the page */
		grid-template-columns: repeat(var(--count), minmax(0, 1fr));
		box-sizing: border-box;
		min-block-size: var(--control-height);
		padding: var(--space-1);
		border: var(--border-width) solid var(--color-border);
		border-radius: var(--radius-control);
		background: var(--color-surface-muted);
	}
	.none .thumb {
		display: none;
	}

	.thumb {
		position: absolute;
		inset-block: var(--space-1);
		inset-inline-start: var(--space-1);
		inline-size: calc((100% - 2 * var(--space-1)) / var(--count));
		border-radius: var(--radius-md);
		background: var(--color-action);
		transform: translateX(calc(max(var(--index), 0) * 100%));
		transition: transform var(--duration-screen) var(--ease-standard);
	}
	/* Right to left: the segments run from the right, so the thumb moves left. */
	:global([dir='rtl']) .thumb {
		transform: translateX(calc(max(var(--index), 0) * -100%));
	}
	button {
		position: relative;
		min-block-size: var(--control-height-compact);
		padding-inline: var(--space-1);
		display: flex;
		align-items: center;
		justify-content: center;
		text-align: center;
		border: 0;
		border-radius: var(--radius-md);
		background: transparent;
		color: var(--color-text);
		font: var(--font-label);
		font-size: var(--font-size-sm);
		line-height: var(--line-height-sm);
		/* Words wrap inside a choice, so five choices still fit a phone and none runs into the next. */
		overflow-wrap: break-word;
		cursor: pointer;
		transition: color var(--duration-fast) var(--ease-out);
	}
	button[aria-pressed='true'], button[aria-selected='true'] {
		color: var(--color-action-text);
	}
	button:focus-visible {
		outline: var(--border-width-strong) solid var(--color-focus);
		outline-offset: calc(-1 * var(--border-width-strong));
	}
	/* Design system, Screen sizes: controls are 44px on phones and tablets, so a thumb can hit each segment. */
	@media not all and (min-width: 1024px), (pointer: coarse) {
		.segmented {
			min-block-size: calc(var(--control-height) + var(--space-1) * 2);
		}
		button {
			min-block-size: var(--control-height);
			min-inline-size: var(--control-height);
		}
	}

	/* Five or more choices: equal cells in two columns across the full width, the selected one filled. */
	.wide:not([role='tablist']) { display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); gap: var(--space-1); inline-size: 100%; max-inline-size: none; }
	.wide.fit:not([role='tablist']) { grid-template-columns: repeat(var(--count), minmax(0, 1fr)); }
	.wide:not([role='tablist']) .thumb { display: none; }
	.wide:not([role='tablist']) button[aria-pressed='true'], .wide:not([role='tablist']) button[aria-selected='true'] { background: var(--color-action); }
	/* Chips: no label breaks mid-word. Always with chips, and on a phone when four choices or long labels would not fit one row. */
	.chips,
	.many { --chip: 1; }
	.chips { display: flex; flex-wrap: wrap; gap: var(--space-1); }
	.chips .thumb { display: none; }
	.chips button { flex: 1 1 auto; white-space: nowrap; padding-inline: var(--space-3); }
	.chips button[aria-pressed='true'], .chips button[aria-selected='true'] { background: var(--color-action); }
	@media (width < 640px) {
		.many { display: flex; flex-wrap: wrap; gap: var(--space-1); }
		.many button { flex: 1 1 auto; }
		.many.wide { display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); }
		/* Tabs never leave one word alone on a second row: up to four share equal columns. */
		.many[role='tablist']:not(.wide) { display: grid; grid-template-columns: repeat(var(--count), minmax(0, 1fr)); }
		.many[role='tablist']:not(.wide) button { white-space: normal; padding-inline: var(--space-1); }
		.many.fit { grid-template-columns: repeat(var(--count), minmax(0, 1fr)); }
		.many.fit button { padding-inline: var(--space-1); white-space: normal; }
		.many .thumb { display: none; }
		.many button { white-space: nowrap; padding-inline: var(--space-2); } /* four tab names still share one row in Vietnamese */
		.many button[aria-pressed='true'], .many button[aria-selected='true'] { background: var(--color-action); }
	}
</style>
