<script lang="ts">
	import { goto } from '$app/navigation';
	import Segmented from './Segmented.svelte';
	import Select from './Select.svelte';
	import { t } from '#lib/i18n.ts';

	type Tab = { id: string; label: string; href: string };
	type Group = { id: string; tabs: Tab[] };
	let { tabs, groups = [], value, label }: { tabs: Tab[]; groups?: Group[]; value: string; label: string } = $props();
	const group = $derived(groups.find((g) => g.tabs.some((x) => x.id === value)));
	// More than 4 tabs do not fit one phone row, so they wrap as links like the screens of a group
	// and 4 tabs wrap too on a 320 px screen, where the strip would cut the last one off
	let phone = $state(false);
	let narrow = $state(false);
	$effect(() => {
		const q = window.matchMedia?.('(max-width: 639px)');
		const n = window.matchMedia?.('(max-width: 359px)');
		if (!q || !n) return;
		const sync = () => ((phone = q.matches), (narrow = n.matches));
		sync();
		q.addEventListener('change', sync);
		n.addEventListener('change', sync);
		return () => (q.removeEventListener('change', sync), n.removeEventListener('change', sync));
	});
	const flat = $derived(!groups.length && !(phone && (tabs.length > 4 || (narrow && tabs.length > 3))));

	let bar: HTMLElement | undefined = $state();
	// The open tab is brought into view, so on a phone it is never hidden past the edge.
	$effect(() => {
		value;
		if (!groups.length) bar?.querySelector('[aria-pressed="true"]')?.scrollIntoView({ inline: 'center', block: 'nearest' });
	});

	const open = (id: string) => {
		const tab = tabs.find((x) => x.id === id);
		if (tab) goto(tab.href);
	};
</script>

<nav class="tabbar" class:grouped={groups.length} bind:this={bar} aria-label={label} style="--tabs: {tabs.length}">
	{#if phone && groups.length > 1}
		<!-- a group row above a screen row is two rows of tabs on a phone, so one picker lists every screen under its group -->
		<Select {label} options={groups.flatMap((g) => g.tabs.map((x) => ({ id: x.id, label: `${t(`tabs.group.${g.id}`)} · ${x.label}` })))} {value} onchange={open} hideLabel />
	{:else if flat}
		<Segmented tabs options={tabs} {value} onchange={open} />
	{:else}
		{#if groups.length > 1}
			<Segmented tabs options={groups.map((g) => ({ id: g.id, label: t(`tabs.group.${g.id}`) }))} value={group?.id ?? ''} onchange={(id) => open(groups.find((g) => g.id === id)!.tabs[0].id)} />
		{/if}
		{#if !groups.length || (phone && (group?.tabs.length ?? 0) > 3)}
			<!-- many tabs on a phone: one picker row, so nothing wraps or scrolls sideways -->
			<Select {label} options={(groups.length ? (group?.tabs ?? []) : tabs).map((x) => ({ id: x.id, label: x.label }))} {value} onchange={open} hideLabel />
		{:else}
			<div class="screens" role="tablist">
				{#each (groups.length ? group?.tabs : tabs) ?? [] as tab (tab.id)}
					<a href={tab.href} role="tab" aria-selected={tab.id === value} aria-current={tab.id === value ? 'page' : undefined}>{tab.label}</a>
				{/each}
			</div>
		{/if}
	{/if}
</nav>

<style>
	/* Many tabs scroll sideways inside this box, so the page itself never does. */
	.tabbar {
		overflow-x: auto;
		max-inline-size: 100%;
	}
	.tabbar :global(.segmented) {
		min-inline-size: calc(var(--tabs) * 4.5rem);
		inline-size: 100%;
	}
	/* Groups and their screens wrap, so nothing scrolls sideways */
	.grouped {
		display: flex;
		flex-direction: column;
		gap: var(--gap-related);
	}
	.grouped :global(.segmented) {
		min-inline-size: 0;
	}
	.screens {
		display: flex;
		flex-wrap: wrap;
		column-gap: var(--gap-group);
		border-block-end: var(--border-width) solid var(--color-border);
	}
	/* on a phone a row of screens scrolls sideways, so the last name never wraps alone onto a second row */
	@media (max-width: 639px) {
		.screens { flex-wrap: nowrap; overflow-x: auto; }
		.screens a { flex: none; }
	}
	a {
		display: flex;
		align-items: center;
		min-block-size: var(--control-height);
		min-inline-size: var(--control-height);
		justify-content: center;
		padding-inline: var(--space-2);
		border-block-end: var(--border-width-strong) solid transparent;
		color: var(--color-text-muted);
		font: var(--font-label);
		text-decoration: none;
	}
	a[aria-current='page'] {
		border-block-end-color: var(--color-action);
		color: var(--color-text);
	}
	a:focus-visible {
		outline: var(--border-width-strong) solid var(--color-focus);
		outline-offset: calc(-1 * var(--border-width-strong));
	}
</style>
