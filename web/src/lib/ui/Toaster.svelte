<script lang="ts">
	import Button from './Button.svelte';
	import { toasts } from './toast.svelte.ts';

	// In the top layer, so a message is seen above the page. An open panel makes the rest of the page inert, so while one
	// is open the region becomes a row inside it, just above its footer: it is where the eye already is and Undo can be pressed.
	let region = $state<HTMLDivElement>();
	$effect(() => {
		if (!region || !toasts.items.length) return;
		const modal = document.querySelector<HTMLDialogElement>('dialog[open]:modal');
		if (modal && region.parentElement !== modal) {
			if (region.matches(':popover-open')) region.hidePopover();
			region.removeAttribute('popover');
			region.dataset.inpanel = '';
			modal.insertBefore(region, modal.querySelector(':scope > footer'));
			modal.addEventListener('close', home, { once: true });
		}
	});
	function home() {
		if (!region) return;
		delete region.dataset.inpanel;
		region.setAttribute('popover', 'manual');
		document.body.appendChild(region);
		if (toasts.items.length) region.showPopover?.();
	}
	$effect(() => {
		if (!region || !region.hasAttribute('popover')) return;
		try {
			const open = region.matches(':popover-open');
			if (toasts.items.length && !open) region.showPopover();
			else if (!toasts.items.length && open) region.hidePopover();
		} catch {
			// No popover support: the region becomes a plain fixed box.
			region.removeAttribute('popover');
		}
	});
</script>

<div class="toaster" popover="manual" bind:this={region} aria-live="polite">
	{#each toasts.items as toast (toast.id)}
		<div class="toast" role="status" onmouseenter={() => toasts.hold(toast.id)} onmouseleave={() => toasts.release(toast.id)} onfocusin={() => toasts.hold(toast.id)} onfocusout={() => toasts.release(toast.id)}>
			<span>{toast.message}</span>
			{#if toast.undo}
				{@const undo = toast.undo}
				<Button
					variant="quiet"
					onclick={() => {
						undo.run();
						toasts.dismiss(toast.id);
					}}>{undo.label}</Button
				>
			{/if}
		</div>
	{/each}
</div>

<style>
	.toaster {
		margin: 0;
		padding: 0;
		border: 0;
		background: transparent;
		overflow: visible;
		inset: auto;
		position: fixed;
		/* Bottom right on wide screens, so a message never covers the main menu on the left;
		   above the footer and the bottom bar on phones. */
		inset-inline-end: var(--space-4);
		inset-block-end: calc(var(--space-4) + var(--control-height) * 2);
		z-index: var(--layer-toast);
		display: flex;
		flex-direction: column;
		gap: var(--gap-related);
		max-inline-size: min(var(--form-width), calc(100vw - var(--space-4) * 2));
		overflow-wrap: anywhere;
		pointer-events: none;
	}
	@media (min-width: 640px) {
		.toaster {
			inset-block-end: var(--space-4);
		}
	}
	.toaster:global([data-inpanel]) {
		position: static;
		inset: auto;
		max-inline-size: none;
		padding: var(--space-2) var(--space-4);
		pointer-events: auto;
	}
	.toaster:global([data-inpanel]) .toast {
		inline-size: 100%;
	}
	.toast {
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: var(--gap-group);
		padding: var(--space-3) var(--space-4);
		border: var(--border-width) solid var(--color-border);
		border-radius: var(--radius-control);
		background: var(--color-surface);
		color: var(--color-text);
		font: var(--font-body-strong);
		box-shadow: var(--shadow-float);
		/* Only a message with Undo takes clicks; plain news lets them through to the page below. */
		pointer-events: none;
		animation: rise var(--duration-fast) var(--ease-standard);
	}
	@media (width < 640px) {
		.toaster {
			inset-inline: var(--space-4);
			inset-block-end: calc(var(--bottom-bar-height) + var(--space-4));
			max-inline-size: none;
		}
	}
	.toast:has(:global(button)) {
		pointer-events: auto;
	}
	@keyframes rise {
		from {
			transform: translateY(var(--space-2));
		}
		to {
			transform: none;
		}
	}
</style>
