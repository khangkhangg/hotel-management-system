<script lang="ts">
	import type { Snippet } from 'svelte';
	import Button from './Button.svelte';
	import { t } from '#lib/i18n.ts';

	type Props = { title: string; open?: boolean; wide?: boolean; full?: boolean; closeLabel?: string; onclose?: () => void; children: Snippet; actions?: Snippet };

	let { title, open = $bindable(false), wide = false, full = false, closeLabel, onclose, children, actions }: Props = $props();
	let dialog = $state<HTMLDialogElement>();
	const titleId = $props.id();

	// The browser's own modal dialog traps focus, closes on Escape and dims the page behind it.
	$effect(() => {
		if (!dialog) return;
		if (open && !dialog.open) {
			if (typeof dialog.showModal === 'function') dialog.showModal();
			else dialog.setAttribute('open', '');
			// On a touch screen the sheet itself holds focus, so no control wears a focus ring before it is touched.
			if (!(globalThis.matchMedia?.('(pointer: fine)').matches ?? true)) dialog.focus();
		}
		if (!open && dialog.open) {
			if (typeof dialog.close === 'function') dialog.close();
			else dialog.removeAttribute('open');
		}
	});

	function close() {
		open = false;
		onclose?.();
	}
</script>

<dialog bind:this={dialog} tabindex="-1" class:wide class:full aria-labelledby={titleId} onclose={() => dialog?.open || close()} oncancel={close}>
	<header>
		<h2 id={titleId}>{title}</h2>
		<Button variant="quiet" icon="close" iconOnly onclick={close}>{closeLabel ?? t('common.close')}</Button>
	</header>
	<div class="body">{@render children()}</div>
	{#if actions}<footer>{@render actions()}</footer>{/if}
</dialog>

<style>
	dialog:focus {
		outline: none;
	}
	dialog {
		box-sizing: border-box;
		inline-size: min(var(--form-width), calc(100% - 2 * var(--space-4)));
		padding: var(--pad-card);
		border: var(--border-width) solid var(--color-border);
		border-radius: var(--radius-panel);
		background: var(--color-surface);
		color: var(--color-text);
		/* A dialog opened from a centred card must not centre its own title and fields. */
		text-align: start;
		box-shadow: var(--shadow-float);
	}
	dialog.wide {
		inline-size: min(var(--drawer-width), calc(100% - 2 * var(--space-4)));
		max-block-size: calc(100dvh - 2 * var(--space-4));
		overflow-y: auto;
	}
	dialog.full {
		inline-size: 100%;
		max-inline-size: 100%;
		block-size: 100dvh;
		max-block-size: 100dvh;
		margin: 0;
		border: 0;
		border-radius: 0;
		overflow-y: auto;
	}
	dialog::backdrop {
		background: var(--color-ink);
		opacity: var(--scrim-opacity);
	}
	header {
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: var(--gap-group);
	}
	h2 {
		margin: 0;
		overflow-wrap: anywhere;
		font: var(--font-heading);
	}
	.body {
		display: flex;
		flex-direction: column;
		gap: var(--gap-group);
		margin-block: var(--space-4);
	}
	footer {
		display: flex;
		flex-wrap: wrap;
		justify-content: flex-end;
		gap: var(--gap-related);
	}
	footer :global(.button) {
		min-inline-size: var(--size-button-min);
		padding-inline: var(--space-4);
		white-space: nowrap;
	}
	footer :global(.quiet:not(.icon-only)) {
		border-color: var(--color-border-button);
		background: var(--color-button-secondary-bg);
	}
	footer :global(.danger) {
		min-inline-size: 0;
	}
	dialog.full footer { position: sticky; inset-block-end: 0; margin-inline: calc(-1 * var(--pad-card)); margin-block-end: calc(-1 * var(--pad-card)); padding: var(--space-3) var(--pad-card); background: var(--color-surface); border-block-start: var(--border-width) solid var(--color-border); }
</style>
