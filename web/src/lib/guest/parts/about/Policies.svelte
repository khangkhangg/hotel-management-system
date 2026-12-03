<script lang="ts">
	// The hotel's rules, one short block each. A long list shows the first three and folds the rest.
	import Icon from '#lib/ui/Icon.svelte';
	import type { Booking } from '../../booking.svelte.ts';

	let { b }: { b: Booking } = $props();
	const SHOWN = 3;
	const items = $derived(b.policyItems);
	const long = $derived(items.length > SHOWN && items.reduce((n, [, text]) => n + text.length, 0) > 600);
	const first = $derived(long ? items.slice(0, SHOWN) : items);
	const rest = $derived(long ? items.slice(SHOWN) : []);
</script>

{#snippet list(rows: [string, string][])}
	<dl>
		{#each rows as [field, text] (field)}
			<div class="item"><dt>{b.t(`guest.policy.${field}`)}</dt><dd dir="auto">{text}</dd></div>
		{/each}
	</dl>
{/snippet}

{#if items.length}
	<section class="policies" data-part="policies" aria-label={b.t('guest.policies')}>
		<h2>{b.t('guest.policies')}</h2>
		{@render list(first)}
		{#if rest.length}
			<details>
				<summary>{b.t('guest.policiesMore', { count: rest.length })}<Icon name="down" /></summary>
				{@render list(rest)}
			</details>
		{/if}
		{#if items.some(([field]) => b.machine(field))}<p class="muted">{b.t('guest.machine')}</p>{/if}
		{#if items.some(([field]) => b.untranslated(field))}<p class="muted">{b.t('guest.notTranslated')}</p>{/if}
	</section>
{/if}

<style>
	.policies {
		display: flex;
		flex-direction: column;
		gap: var(--space-4);
		min-inline-size: 0;
		text-align: start;
	}
	h2 {
		margin: 0;
		font: var(--bottom-heading);
	}
	dl,
	dd,
	p {
		margin: 0;
	}
	dl {
		display: flex;
		flex-direction: column;
		max-inline-size: 65ch;
	}
	.item {
		display: flex;
		flex-direction: column;
		gap: var(--space-1);
		padding-block: var(--space-4);
		border-block-start: var(--border-width) solid var(--color-border);
	}
	dt {
		font: var(--font-control);
	}
	dd {
		color: var(--color-text-muted);
		font: var(--font-body);
		white-space: pre-line;
		overflow-wrap: anywhere;
	}
	details {
		max-inline-size: 65ch;
	}
	summary {
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: var(--space-2);
		padding-inline: var(--space-4);
		border: var(--border-width) solid var(--color-border);
		border-radius: var(--radius-md);
		list-style: none;
		min-block-size: var(--control-height);
		color: var(--color-action-ink);
		font: var(--font-control);
		cursor: pointer;
	}
	details[open] summary :global(.icon) {
		transform: rotate(180deg);
	}
	details[open] summary {
		margin-block-end: var(--space-2);
	}
	.muted {
		color: var(--color-text-muted);
		font: var(--font-caption);
	}
</style>
