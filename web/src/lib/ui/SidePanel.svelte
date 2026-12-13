<script lang="ts">
	import type { Snippet } from 'svelte';
	import { t } from '#lib/i18n.ts';
	import Button from './Button.svelte';

	type Props = { title: string; wide?: boolean; open?: boolean; dirty?: boolean; onclose?: () => void; children: Snippet; actions?: Snippet; meta?: Snippet };
	let { title, wide = false, open = $bindable(false), dirty = false, onclose, children, actions, meta }: Props = $props();
	let dialog = $state<HTMLDialogElement>();
	let asking = $state(false);
	let opener: HTMLElement | null = null;
	const titleId = $props.id();
	// A body that scrolls takes the keyboard focus, so a person without a mouse can scroll it.
	let body = $state<HTMLDivElement>();
	let scrolls = $state(false);
	$effect(() => {
		if (!body) return;
		const check = () => (scrolls = body!.scrollHeight > body!.clientHeight);
		const resize = typeof ResizeObserver === 'function' ? new ResizeObserver(check) : null; // not in the test DOM
		const change = new MutationObserver(check);
		resize?.observe(body);
		change.observe(body, { childList: true, subtree: true, characterData: true });
		check();
		return () => (resize?.disconnect(), change.disconnect());
	});

	// The browser's modal dialog traps focus and closes on Escape, like Dialog.
	$effect(() => {
		if (!dialog) return;
		if (open && !dialog.open) {
			opener = document.activeElement instanceof HTMLElement ? document.activeElement : null;
			if (typeof dialog.showModal === 'function') dialog.showModal();
			else dialog.setAttribute('open', '');
			// The cursor starts in the first field, not on Close. Not on a touch screen: it would open the keyboard and ring the field on arrival.
			if (globalThis.matchMedia?.('(pointer: fine)').matches ?? true) queueMicrotask(() => dialog?.querySelector<HTMLElement>('.body input, .body select, .body textarea')?.focus());
			else dialog.focus(); // the sheet itself, so no control wears a focus ring before it is touched
		} else if (!open && dialog.open) {
			if (typeof dialog.close === 'function') dialog.close();
			else dialog.removeAttribute('open');
		}
	});

	// Ctrl or Command + Enter presses the footer's main button, like the front desk's other shortcuts.
	// A text box keeps Ctrl+Enter for itself (a reply or a note sends with it).
	function confirmPrimary(event: KeyboardEvent) {
		if (event.key !== 'Enter' || !(event.ctrlKey || event.metaKey) || (event.target as HTMLElement).tagName === 'TEXTAREA') return;
		const main = dialog?.querySelector<HTMLButtonElement>('footer .primary:not([disabled])');
		if (!main) return;
		event.preventDefault();
		main.click();
	}

	function finish() {
		if (!open) return;
		asking = false;
		open = false;
		onclose?.();
		// Focus goes back to what opened the panel, so keyboard users keep their place.
		setTimeout(() => opener?.isConnected && opener.focus(), 0);
	}

	// Unsaved changes are never thrown away without asking.
	function request() {
		if (dirty) asking = true;
		else finish();
	}
</script>

<dialog
	tabindex="-1"
	class:wide
	bind:this={dialog}
	aria-labelledby={titleId}
	onclose={finish}
	onkeydown={confirmPrimary}
	oncancel={(event) => {
		event.preventDefault();
		request();
	}}
>
	<header>
		<div class="titles">
			<h2 id={titleId}>{title}</h2>
			{#if meta}<div class="meta">{@render meta()}</div>{/if}
		</div>
		<Button variant="quiet" icon="close" iconOnly onclick={request}>{t('common.close')}</Button>
	</header>
	{#if asking}
		<div class="ask" role="alert">
			<p>{t('panel.discardPrompt')}</p>
			<Button onclick={() => (asking = false)}>{t('common.keepEditing')}</Button>
			<Button variant="secondary" onclick={finish}>{t('common.discard')}</Button>
		</div>
	{/if}
	<!-- svelte-ignore a11y_no_noninteractive_tabindex -->
	<div class="body" bind:this={body} role={scrolls ? 'group' : undefined} aria-labelledby={scrolls ? titleId : undefined} tabindex={scrolls ? 0 : undefined}>{@render children()}</div>
	{#if actions}<footer>{@render actions()}</footer>{/if}
</dialog>

<style>
	/* a sheet with nothing to do shows no empty strip with a border */
	footer:not(:has(button, a, span, p)) {
		display: none;
	}
	/* a reason under one button must not drop its neighbour lower */
	footer:has(:global(.reasoned)) {
		align-items: flex-start;
	}
	dialog:focus {
		outline: none;
	}
	dialog {
		box-sizing: border-box;
		inset-block: 0;
		inset-inline-start: auto;
		inset-inline-end: 0;
		margin: 0;
		display: none;
		flex-direction: column;
		block-size: 100dvh;
		max-block-size: 100dvh;
		max-inline-size: none;
		inline-size: min(var(--side-panel-width), 100%);
		padding: 0;
		border: var(--border-width) solid var(--color-border);
		border-start-start-radius: var(--radius-panel);
		border-end-start-radius: var(--radius-panel);
		background: var(--color-surface);
		color: var(--color-text);
		text-align: start;
		box-shadow: var(--shadow-float);
	}
	dialog.wide {
		inline-size: min(var(--drawer-width), 100%);
	}
	dialog[open] {
		display: flex;
	}
	dialog::backdrop {
		background: var(--color-ink);
		opacity: var(--scrim-opacity);
	}
	@media (max-width: 640px) {
		dialog {
			inline-size: 100%;
			border: 0;
			border-radius: 0;
		}
	}
	header {
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: var(--gap-group);
		padding: var(--pad-card);
		border-block-end: var(--border-width) solid var(--color-divider);
	}
	.titles {
		display: flex;
		flex-direction: column;
		gap: var(--gap-tight);
		min-inline-size: 0;
	}
	h2 {
		margin: 0;
		overflow-wrap: anywhere;
		font: var(--font-heading);
	}
	.meta {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: var(--gap-related);
		color: var(--color-text-muted);
		font: var(--font-caption);
	}
	.ask {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: var(--gap-related);
		padding: var(--pad-card);
		background: var(--color-status-warning-bg);
		color: var(--color-status-warning-fg);
	}
	.ask p {
		margin: 0;
		flex: 1 1 100%;
		font: var(--font-body-strong);
	}
	.body {
		/* visually hidden text is absolute; without this it escapes the scroll area and gives the dialog a second scrollbar */
		position: relative;
		flex: 1 1 auto;
		display: flex;
		flex-direction: column;
		gap: var(--gap-section);
		padding: var(--pad-card);
		overflow-y: auto;
	}
	footer {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		justify-content: flex-end;
		gap: var(--gap-related);
		padding: var(--pad-card);
		padding-block-end: max(var(--pad-card), env(safe-area-inset-bottom));
		border-block-start: var(--border-width) solid var(--color-divider);
		background: var(--color-surface);
	}
	/* A hint takes its own line above the buttons, instead of being squeezed into a narrow column beside them. */
	/* On a phone the buttons share the rows evenly instead of leaving one alone at the right. */
	@media (width < 640px) {
		footer :global(button) { flex: 1 1 auto; }
	footer :global(.button) { white-space: normal; }
	}
		/* a panel whose state has no action gets no empty strip */
	footer:not(:has(:global(:is(button, a)))) {
		display: none;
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
	footer :global(small) {
		flex: 1 1 100%;
		min-inline-size: 0;
		margin-inline-end: auto;
		color: var(--color-text-muted);
		font: var(--font-body);
	}
</style>
