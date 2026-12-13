<script lang="ts">
	import { page } from '$app/state';
	import { currentHref, type NavItem } from '#lib/nav.ts';
	import { t } from '#lib/i18n.ts';
	import { session } from '#lib/session.svelte.ts';
	import Button from '#lib/ui/Button.svelte';
	import Icon from '#lib/ui/Icon.svelte';
	import Select from '#lib/ui/Select.svelte';

	type Props = { items: NavItem[]; more: { id: string; label: string; items: NavItem[] }[]; expanded: boolean; overlay: boolean; hotel: string; ontoggle: () => void; moreLabel?: string; counts?: Record<string, { text: string; danger?: boolean }> };
	let { items, more, expanded, overlay, hotel, ontoggle, counts = {}, moreLabel = '' }: Props = $props();

	const properties = $derived(session.properties.map((p) => ({ id: p.id, label: p.name })));
	// The longest matching address is marked, so Money and Reports are not both marked
	const active = $derived(currentHref(page.url.pathname, [...items, ...more.flatMap((g) => g.items)].map((i) => i.href)));

	// A long list folds, so the owner's menu does not scroll. Money is a daily screen, so its group starts open.
	const long = $derived(more.reduce((n, g) => n + g.items.length, 0) > 10);
	// A screen far down the list is brought into view, so the marked one is never hidden.
	$effect(() => {
		page.url.pathname;
		document.querySelector('.more [aria-current="page"]')?.scrollIntoView?.({ block: 'nearest' });
	});
</script>

{#if overlay && expanded}
	<button class="backdrop" type="button" aria-label={t('nav.close')} onclick={ontoggle}></button>
{/if}

<aside class="sidebar" class:expanded class:overlay>
	<div class="head">
		{#if expanded}
			<div class="brand">
				{#if properties.length > 1}
					<Select label={t('topbar.property')} hideLabel options={properties} value={session.activeProperty ?? ''} onchange={(id) => session.selectProperty(id)} />
				{:else}
					<span class="hotel">{hotel}</span>
				{/if}
				<span class="by">{t('shell.byOperator')}</span>
			</div>
		{:else}
			<span class="mark" aria-hidden="true">{hotel.slice(0, 1).toLocaleUpperCase()}</span>
		{/if}
		<Button variant="quiet" icon="panel" iconOnly onclick={ontoggle}>{expanded ? t('nav.collapse') : t('nav.expand')}</Button>
	</div>
	<nav aria-label={t('nav.main')}>
		<ul>
			{#each items as item (item.id)}
				<li>
					<a href={item.href} aria-current={item.href === active ? 'page' : undefined} onclick={() => overlay && expanded && ontoggle()}>
						<Icon name={item.icon} />
						<span class="label">{item.label}</span>
						{#if counts[item.id]}<span class="count" class:danger={counts[item.id].danger} title={item.id === 'inbox' ? t('nav.inboxCount', { n: counts[item.id].text }) : undefined}>{counts[item.id].text}</span>{/if}
					</a>
				</li>
			{/each}
			{#if !expanded && more.length}
				<li>
					<button type="button" class="railmore" onclick={ontoggle}>
						<Icon name="more" />
						<span class="label">{moreLabel || t('nav.more')}</span>
					</button>
				</li>
			{/if}
		</ul>
	</nav>
	{#if more.length && expanded}
		<nav class="more" aria-label={t('nav.more')}>
			{#each more as group (group.id)}
				<details open={!long || group.items.some((i) => i.href === active || i.id === 'money')}>
					<summary class:plain={more.length < 2}>
						<h2>{group.label}</h2>
						{#each group.items.filter((i) => counts[i.id]).slice(0, 1) as item (item.id)}<span class="count" class:danger={counts[item.id].danger}>{counts[item.id].text}</span>{/each}
					</summary>
					<ul>
					{#each group.items as item (item.id)}
						<li>
							<a href={item.href} aria-current={item.href === active ? 'page' : undefined} onclick={() => overlay && expanded && ontoggle()}>
								<Icon name={item.icon} />
								<span class="label">{item.label}</span>
						{#if counts[item.id]}<span class="count" class:danger={counts[item.id].danger} title={item.id === 'inbox' ? t('nav.inboxCount', { n: counts[item.id].text }) : undefined}>{counts[item.id].text}</span>{/if}
							</a>
						</li>
					{/each}
				</ul>
				</details>
			{/each}
		</nav>
	{/if}
</aside>

<style>
	.sidebar {
		display: none;
		flex-direction: column;
		gap: var(--gap-group);
		box-sizing: border-box;
		inline-size: var(--rail-width);
		flex: none;
		padding: var(--space-3);
		background: var(--color-surface);
		border-inline-end: var(--border-width) solid var(--color-border);
		transition: inline-size var(--duration-slide) var(--ease-standard);
		overflow: hidden;
	}
	@media (min-width: 640px) {
		.sidebar {
			display: flex;
			position: sticky;
			inset-block-start: 0;
			block-size: 100dvh;
		}
	}
	.sidebar.expanded {
		inline-size: var(--sidebar-width);
	}
	.sidebar.overlay.expanded {
		display: flex; /* the open menu shows at any width, never a bare backdrop */
		position: fixed;
		inset-block: 0;
		inset-inline-start: 0;
		z-index: var(--layer-panel);
		box-shadow: var(--shadow-float);
	}
	.backdrop {
		position: fixed;
		inset: 0;
		z-index: var(--layer-panel);
		border: 0;
		background: var(--color-ink);
		opacity: var(--scrim-opacity);
	}
	.head {
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: var(--gap-related);
		min-block-size: var(--control-height);
	}
	.sidebar:not(.expanded) .head {
		flex-direction: column;
		gap: var(--space-3);
	}
	.mark {
		display: grid;
		place-items: center;
		inline-size: var(--control-height);
		block-size: var(--control-height);
		border-radius: var(--radius-md);
		background: var(--brand);
		color: var(--color-surface);
		font: var(--font-heading);
	}
	.brand {
		flex: 1 1 auto;
		min-inline-size: 0;
		display: flex;
		flex-direction: column;
		gap: var(--space-1);
	}
	.hotel {
		font: var(--font-heading);
		color: var(--color-text);
		display: -webkit-box;
		-webkit-box-orient: vertical;
		-webkit-line-clamp: 2;
		line-clamp: 2;
		overflow: hidden;
		overflow-wrap: anywhere;
	}
	.by {
		font: var(--font-caption);
		color: var(--color-text-subtle);
	}
	ul {
		list-style: none;
		margin: 0;
		padding: 0;
		display: flex;
		flex-direction: column;
		gap: var(--space-1);
	}
	a,
	.railmore {
		display: flex;
		align-items: center;
		gap: var(--gap-related);
		min-block-size: var(--control-height);
		padding-inline: var(--space-3);
		border: 0;
		border-radius: var(--radius-md);
		background: none;
		color: var(--color-text-subtle);
		font: var(--font-control);
		text-decoration: none;
		cursor: pointer;
		inline-size: 100%;
		box-sizing: border-box;
	}
	/* the rail: an icon with a 12 px label under it, never an icon alone */
	.sidebar:not(.expanded) a,
	.sidebar:not(.expanded) .railmore {
		flex-direction: column;
		justify-content: center;
		gap: var(--space-1);
		padding-inline: 0;
		padding-block: var(--space-2);
		text-align: center;
	}
	.sidebar:not(.expanded) {
		padding-inline: var(--space-1);
	}
	.sidebar:not(.expanded) .label {
		font: var(--font-label);
		hyphens: auto;
		overflow-wrap: anywhere;
	}
	@media (hover: hover) {
		a:hover,
		.railmore:hover {
			background: var(--color-button-quiet-bg-hover);
			color: var(--color-text);
		}
	}
	a[aria-current='page'] {
		background: var(--color-action-wash);
		color: var(--color-action-ink);
	}
	a:focus-visible,
	.railmore:focus-visible {
		outline: var(--border-width-strong) solid var(--color-focus);
		outline-offset: var(--border-width-strong);
	}
	.count {
		margin-inline-start: auto;
		padding-inline: var(--space-2);
		border-radius: var(--radius-full);
		background: var(--color-action-wash);
		color: var(--color-action-ink);
		font: var(--font-caption);
		white-space: nowrap;
	}
	.count.danger {
		background: var(--color-status-danger-bg);
		color: var(--color-status-danger-fg);
	}
	.sidebar:not(.expanded) .count {
		margin-inline-start: 0;
		white-space: normal;
	}
	.more {
		display: flex;
		flex-direction: column;
		gap: var(--gap-related);
		padding-block-start: var(--gap-group);
		border-block-start: var(--border-width) solid var(--color-divider);
		overflow-y: auto;
		scrollbar-width: thin;
		/* a soft fade at either end says there is more that way; it goes when the list is scrolled to that end */
		scroll-snap-type: y proximity;
		background: linear-gradient(var(--color-surface) 30%, transparent) top / 100% var(--space-8) no-repeat local, linear-gradient(var(--color-border), transparent) top / 100% var(--space-3) no-repeat scroll, linear-gradient(to top, var(--color-surface) 30%, transparent) bottom / 100% var(--space-8) no-repeat local, linear-gradient(to top, var(--color-border), transparent) bottom / 100% var(--space-3) no-repeat scroll;
	}
	.more h2,
	summary { display: flex; align-items: center; justify-content: space-between; gap: var(--gap-related); min-block-size: var(--control-height); padding-inline-end: var(--space-3); cursor: pointer; }
	summary.plain { display: none; }
	summary h2::after { content: ' ▾'; }
	details:not([open]) summary h2::after { content: ' ▸'; }
	details[open] summary .count { display: none; }
	.more li {
		scroll-snap-align: start;
	}
	/* room under the marked screen, so snapping to a whole row never clips it */
	.more a {
		scroll-margin-block-end: var(--control-height);
	}
	.more h2 {
		margin: 0;
		padding-inline: var(--space-3);
		font: var(--font-caption);
		color: var(--color-text-muted);
	}
	/* 36 px rows with a mouse on a wide screen; the token stays 44 px for touch and narrower screens */
	.sidebar.expanded a {
		min-block-size: var(--control-height-compact);
	}
</style>
