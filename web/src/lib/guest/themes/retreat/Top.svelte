<script lang="ts">
	import Icon from '#lib/ui/Icon.svelte';
	import type { Booking } from '../../booking.svelte.ts';
	import { offered } from '../../locale.ts';
	import GuestHeader from '../../parts/GuestHeader.svelte';

	let { b, sections = [] }: { b: Booking; sections?: [href: string, key: string][] } = $props();
	let open = $state(false);
</script>

<GuestHeader {b}>
	{#snippet actions()}
		<details class="menu" bind:open>
			<summary><Icon name="list" /> {b.t('guest.menu')}</summary>
			<div>
				{#each sections as [href, key] (href)}<a {href} onclick={() => (open = false)}>{b.t(key)}</a>{/each}
				<a href={`/book/${b.slug}/manage`}>{b.t('guest.manage')}</a>
				<!-- Only when open, so the other scripts' letters in the list download no fonts before that. -->
				{#if open && offered().length > 1}
					<label>
						<span>{b.t('guest.language')}</span>
						<select value={b.locale} onchange={(e) => b.pickLanguage(e.currentTarget.value)}>
							{#each offered() as l (l.code)}<option value={l.code} lang={l.code}>{l.name}</option>{/each}
						</select>
					</label>
				{/if}
			</div>
		</details>
	{/snippet}
</GuestHeader>

<style>
	.menu {
		position: relative;
	}
	summary {
		gap: 10px;
		min-block-size: 48px;
		padding-inline: 22px;
		border: 1px solid var(--color-text);
		border-radius: 999px;
		color: var(--color-text);
		font: var(--font-control);
		list-style: none;
	}
	div {
		position: absolute;
		inset-inline-end: 0;
		z-index: 6;
		display: flex;
		flex-direction: column;
		inline-size: max-content;
		min-inline-size: 200px;
		margin-block-start: 8px;
		padding: 12px 24px;
		border-radius: 32px;
		background: var(--color-surface);
		box-shadow: var(--shadow-float);
	}
	a,
	label {
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: 12px;
		min-block-size: 48px;
		color: inherit;
		text-decoration: none;
	}
	select {
		min-block-size: 44px;
		border: 1px solid var(--color-border);
		border-radius: 999px;
		padding-inline: 12px;
		background: var(--color-surface);
		color: inherit;
		font: var(--font-input);
	}
</style>
