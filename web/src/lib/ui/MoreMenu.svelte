<script lang="ts">
	import { tick } from 'svelte';
	import Button from './Button.svelte';

	type Item = { label: string; onclick: () => void; danger?: boolean; disabled?: boolean; hint?: string };
	let { label, items, below = false }: { label: string; items: Item[]; below?: boolean } = $props();
	let open = $state(false);
	let root: HTMLDivElement;
	let list = $state<HTMLUListElement>();
	let place = $state('');

	// The list is placed at fixed coordinates, so a scrolling table box cannot clip it and no row can paint over it.
	async function show() {
		open = !open;
		if (!open) return;
		await tick();
		if (!list) return;
		const t = root.querySelector('button')!.getBoundingClientRect();
		const h = list.offsetHeight;
		const gap = 4;
		const roomBelow = innerHeight - t.bottom;
		const goBelow = below ? roomBelow >= h + gap || t.top < h + gap : roomBelow >= h + gap && t.top < h + gap;
		const rtl = getComputedStyle(root).direction === 'rtl';
		const w = list.offsetWidth;
		// the list lines up with the button's far edge; a button near the near edge would push it off screen, so it opens the other way
		// inside a side panel the panel's edge counts, not the screen's
		const box = root.closest('dialog')?.getBoundingClientRect();
		const cutOff = rtl ? t.left + w > (box?.right || innerWidth) : t.right - w < (box?.left ?? 0);
		const side = cutOff ? `inset-inline-start:${Math.max(0, rtl ? innerWidth - t.right : t.left)}px` : rtl ? `inset-inline-end:${Math.max(0, t.left)}px` : `inset-inline-end:${Math.max(0, innerWidth - t.right)}px`;
		// a long menu that fits neither way starts at the top and scrolls
		place = `${side};${(goBelow ? roomBelow : t.top) < h + gap ? `inset-block-start:${gap}px` : goBelow ? `inset-block-start:${t.bottom + gap}px` : `inset-block-end:${innerHeight - t.top + gap}px`}`;
	}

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

{#if items.length}<div class="menu" bind:this={root} onkeydown={key} role="presentation">
	<Button variant="quiet" icon="more" iconOnly onclick={show}>{label}</Button>
	{#if open}
		<ul role="menu" bind:this={list} style={place} aria-label={label}>
			{#each items as item (item.label)}
				<li role="none"><button type="button" role="menuitem" class:danger={item.danger} aria-disabled={item.disabled ? 'true' : undefined} onclick={() => !item.disabled && choose(item)}>{item.label}{#if item.disabled && item.hint}<small>{item.hint}</small>{/if}</button></li>
			{/each}
		</ul>
	{/if}
</div>{/if}

<style>
	.menu { position: relative; }
	ul { position: fixed; max-block-size: calc(100dvh - var(--space-4)); overflow-y: auto; margin: 0; padding: var(--space-1); list-style: none; min-inline-size: var(--field-min); background: var(--color-surface); border: var(--border-width) solid var(--color-border); border-radius: var(--radius-control); box-shadow: var(--shadow-float); z-index: var(--layer-toast); }
	button[role='menuitem'] { display: block; inline-size: 100%; min-block-size: var(--control-height); padding-inline: var(--space-3); border: 0; border-radius: var(--radius-md); background: none; color: var(--color-text); font: var(--font-control); text-align: start; cursor: pointer; }
	button[role='menuitem']:focus-visible { outline: var(--border-width-strong) solid var(--color-focus); outline-offset: calc(-1 * var(--border-width-strong)); }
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
