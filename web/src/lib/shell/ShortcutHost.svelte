<script lang="ts">
	import { t } from '#lib/i18n.ts';
	import Dialog from '#lib/ui/Dialog.svelte';
	import { matchShortcut, shortcuts } from './shortcuts.ts';
	import { shortcutState, triggerNewBooking } from './shortcuts.svelte.ts';

	function onkeydown(e: KeyboardEvent) {
		const hit = matchShortcut(e, !!document.querySelector('dialog[open]'));
		if (hit === 'help') shortcutState.help = true;
		if (hit === 'new') {
			e.preventDefault();
			triggerNewBooking();
		}
	}
</script>

<svelte:window {onkeydown} />

<Dialog title={t('shortcuts.title')} bind:open={shortcutState.help}>
	<dl>
		{#each shortcuts as s (s.key)}
			<div><dt><kbd>{s.key === 'Escape' ? 'Esc' : s.key}</kbd></dt><dd>{t(s.label)}</dd></div>
		{/each}
	</dl>
</Dialog>

<style>
	dl {
		display: flex;
		flex-direction: column;
		gap: var(--gap-related);
		margin: 0;
	}
	div {
		display: flex;
		align-items: center;
		gap: var(--gap-group);
	}
	dt {
		flex: 0 0 calc(2 * var(--space-8));
	}
	dd {
		margin: 0;
		font: var(--font-body);
	}
	kbd {
		display: inline-block;
		min-inline-size: var(--space-6);
		padding: var(--space-1) var(--space-2);
		border: var(--border-width) solid var(--color-border-input);
		border-radius: var(--radius-control);
		background: var(--color-action-wash);
		color: var(--color-text);
		font: var(--font-control);
		text-align: center;
	}
</style>
