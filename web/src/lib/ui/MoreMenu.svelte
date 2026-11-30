<script lang="ts">
	import Button from './Button.svelte';

	type Item = { label: string; onclick: () => void; danger?: boolean; disabled?: boolean; hint?: string };
	let { label, items, below = false }: { label: string; items: Item[]; below?: boolean } = $props();
	let open = $state(false);
	let root: HTMLDivElement;

	function choose(item: Item) {
		open = false;
		item.onclick();
	}
	// Escape closes the menu only. Without preventDefault the panel around it would close as well.
	function key(event: KeyboardEvent) {
		if (event.key !== 'Escape' || !open) return;
		event.preventDefault();
		event.stopPropagation();
		open = false;
		root.querySelector('button')?.focus();
	}
	function outside(event: MouseEvent) {
		if (open && !root.contains(event.target as Node)) open = false;
	}
</script>

<svelte:window onclick={outside} />

<div class="menu" bind:this={root} onkeydown={key} role="presentation">
	<Button variant="quiet" icon="more" iconOnly onclick={() => (open = !open)}>{label}</Button>
	{#if open}
		<ul role="menu" aria-label={label} class:below>
			{#each items as item (item.label)}
				<li role="none"><button type="button" role="menuitem" class:danger={item.danger} aria-disabled={item.disabled ? 'true' : undefined} onclick={() => !item.disabled && choose(item)}>{item.label}{#if item.disabled && item.hint}<small>{item.hint}</small>{/if}</button></li>
			{/each}
		</ul>
	{/if}
</div>

<style>
	.menu { position: relative; }
	ul { position: absolute; inset-inline-start: 0; inset-block-end: 100%; margin: 0 0 var(--space-1); padding: var(--space-1); list-style: none; min-inline-size: var(--field-min); background: var(--color-surface); border: var(--border-width) solid var(--color-border); border-radius: var(--radius-control); box-shadow: var(--shadow-float); z-index: var(--layer-toast); }
	button[role='menuitem'] { display: block; inline-size: 100%; min-block-size: var(--control-height); padding-inline: var(--space-3); border: 0; border-radius: var(--radius-md); background: none; color: var(--color-text); font: var(--font-control); text-align: start; cursor: pointer; }
	button[role='menuitem']:focus-visible { outline: var(--border-width-strong) solid var(--color-focus); outline-offset: calc(-1 * var(--border-width-strong)); }
	ul.below { inset-block-end: auto; inset-block-start: 100%; margin: var(--space-1) 0 0; }
	button[aria-disabled='true'] {
		color: var(--color-text-muted);
		cursor: not-allowed;
	}
	button[role='menuitem'][aria-disabled='true']:hover {
		background: none;
	}
	small {
		display: block;
		font: var(--font-caption);
	}
	button.danger { color: var(--color-status-danger-fg); }
	@media (hover: hover) {
		button[role='menuitem']:hover { background: var(--color-action-wash); }
	}
</style>
