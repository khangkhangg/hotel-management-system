<script lang="ts">
	import { t } from '#lib/i18n.ts';
	import type { Snippet } from 'svelte';

	// One block of a screen: a heading, a line that says what it is for, and the content. Every screen builds from these,
	// so spacing, borders and headings are the same everywhere.
	type Props = { title: string; note?: string; actions?: Snippet; children: Snippet; fold?: boolean };
	let { title, note, actions, children, fold = false }: Props = $props();
	// a long page folds some blocks on a phone, so the guest of the screen finds the next heading
	const phone = typeof window !== 'undefined' && !!window.matchMedia?.('(max-width: 639px)').matches;
</script>

<section class="section">
	<header>
		<div>
			<h2>{title}</h2>
			{#if note}<p class="note">{note}</p>{/if}
		</div>
		{#if actions}<div class="actions">{@render actions()}</div>{/if}
	</header>
	{#if fold && phone}
		<details><summary>{t('common.show')}</summary>{@render children()}</details>
	{:else}
		{@render children()}
	{/if}
</section>

<style>
	summary {
		display: flex;
		align-items: center;
		min-block-size: var(--target-min);
		justify-content: center;
		padding-inline: var(--pad-control-x);
		border: var(--border-width) solid var(--color-border-button);
		border-radius: var(--radius-control);
		color: var(--color-text);
		font: var(--font-control);
		cursor: pointer;
	}
	.section {
		display: flex;
		flex-direction: column;
		gap: var(--gap-group);
		padding: var(--space-4);
		border: var(--border-width) solid var(--color-border);
		border-radius: var(--radius-card);
		background: var(--color-surface);
		font: var(--font-body);
	}
	header {
		display: flex;
		flex-wrap: wrap;
		align-items: baseline;
		justify-content: space-between;
		gap: var(--gap-related);
	}
	h2 {
		margin: 0;
		font: var(--font-heading);
	}
	.note {
		margin: var(--space-1) 0 0;
		color: var(--color-text-muted);
	}
	/* the title takes what the actions leave, so short actions such as paging arrows sit on the title's row, at its end */
	header > div:not(.actions) {
		flex: 1 1 var(--field-min);
		min-inline-size: 0;
	}
	/* a search box in the actions row fills the row instead of shrinking to a corner */
	.actions:has(:global(.search)) { flex: 1 1 var(--field-min); margin-inline-start: 0; }
	/* A segmented control under the title runs the full width of the card. */
	.actions:has(:global(.segmented)) {
		flex: 1 1 100%;
	}
	.actions {
		margin-inline-start: auto;
		display: flex;
		flex-wrap: wrap;
		gap: var(--gap-related);
	}
	/* a search under the title starts at the title edge and fills the row */
	@media (width < 640px) {
		.actions:has(:global(.search)) {
			margin-inline-start: 0;
			inline-size: 100%;
		}
		.actions :global(.search) {
			max-inline-size: none;
		}
	}
</style>
