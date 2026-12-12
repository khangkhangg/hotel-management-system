<script lang="ts">
	type Option = { id: string; label: string };
	type Props = { options: Option[]; value?: string; onchange?: (id: string) => void; tabs?: boolean; chips?: boolean; label?: string };
	let { options, value = $bindable(), onchange, tabs = false, chips = false, label }: Props = $props();


	function pick(id: string) {
		value = id;
		onchange?.(id);
	}
</script>

<div class="segmented" class:chips class:wide={options.length > 4} class:fit={options.length > 4 && options.reduce((n, o) => n + o.label.length, 0) <= 30} class:many={options.length > 3 || options.reduce((n, o) => n + o.label.length, 0) > 34} role={tabs ? 'tablist' : label ? 'group' : undefined} aria-label={label} style="--count: {options.length}">
	{#each options as option (option.id)}
		<button type="button" role={tabs ? 'tab' : undefined} aria-pressed={tabs ? undefined : option.id === value} aria-selected={tabs ? option.id === value : undefined} onclick={() => pick(option.id)}>{option.label}</button>
	{/each}
</div>

<style>
	.segmented {
		position: relative;
		display: inline-grid;
		max-inline-size: calc(var(--count) * var(--form-width) / 2); /* a wide screen does not spread the choices across the page */
		grid-template-columns: repeat(var(--count), minmax(min-content, 1fr)); /* a column is never narrower than its longest word */
		box-sizing: border-box;
		min-block-size: var(--control-height);
		padding: var(--space-1);
		border: var(--border-width) solid var(--color-border);
		border-radius: var(--radius-control);
		background: var(--color-surface-muted);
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
	/* Two or three short choices size to their words, so the chosen border needs room around them. */
	.segmented:not(.many, .wide) button {
		padding-inline: var(--space-3);
	}
	/* Quiet, so the one filled green on a screen is its primary. The mark is on the button, so it follows the reading direction. */
	button[aria-pressed='true'], button[aria-selected='true'] {
		background: var(--color-surface);
		color: var(--color-text);
		box-shadow: inset 0 0 0 var(--border-width-strong) var(--color-action);
		font-weight: var(--font-weight-semibold);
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
	.wide.fit:not([role='tablist']) { grid-template-columns: repeat(var(--count), minmax(min-content, 1fr)); }
	.wide:not(.fit, [role='tablist']) button:last-of-type:nth-of-type(odd) { grid-column: 1 / -1; }
	/* Chips: no label breaks mid-word. Always with chips, and on a phone when four choices or long labels would not fit one row. */
	.chips,
	.many { --chip: 1; }
	.chips { display: flex; flex-wrap: wrap; gap: var(--space-1); }
	.chips button { flex: 1 1 auto; white-space: nowrap; padding-inline: var(--space-3); }
	@media (width < 640px) {
		.many { display: flex; flex-wrap: wrap; gap: var(--space-1); }
		.many button { flex: 1 1 auto; }
		.many.wide { display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); }
		/* Tabs never leave one word alone on a second row: up to four share equal columns. */
		.many[role='tablist']:not(.wide) { display: grid; grid-template-columns: repeat(var(--count), minmax(0, 1fr)); }
		.many[role='tablist']:not(.wide) button { white-space: normal; padding-inline: var(--space-1); }
		.many:not(.fit, .chips, [role='tablist']) { display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); }
		.many:not(.fit, .chips, [role='tablist']) button:last-of-type:nth-of-type(odd) { grid-column: 1 / -1; }
		/* Three long names share one row and wrap inside it, so none drops alone to a second row. */
		.many:not(.wide, .chips):has(button:nth-child(3):last-child) {
			display: grid;
			grid-template-columns: repeat(3, minmax(0, 1fr));
		}
		.many:not(.wide, .chips):has(button:nth-child(3):last-child) button {
			grid-column: auto;
			white-space: normal;
			padding-inline: var(--space-1);
		}
		.many.fit { grid-template-columns: repeat(var(--count), minmax(0, 1fr)); }
		.many.fit button { padding-inline: var(--space-1); white-space: normal; }
		.many button { white-space: nowrap; padding-inline: var(--space-2); } /* four tab names still share one row in Vietnamese */
	}
</style>
