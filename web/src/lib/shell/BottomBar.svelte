<script lang="ts">
	import { page } from '$app/state';
	import { currentHref, type NavItem } from '#lib/nav.ts';
	import { t, offered } from '#lib/i18n.ts';
	import LanguagePicker from './LanguagePicker.svelte';
	import Icon from '#lib/ui/Icon.svelte';
	import { session } from '#lib/session.svelte.ts';
	import { roleLabels, roles, type Role } from '#lib/nav.ts';
	import Select from '#lib/ui/Select.svelte';
	import Button from '#lib/ui/Button.svelte';
	import { shortcutState } from './shortcuts.svelte.ts';

	let { items, more = [], user = '', role = '', moreLabel = '', onsignout, counts = {} }: { items: NavItem[]; more?: { id: string; label: string; items: NavItem[] }[]; user?: string; role?: string; moreLabel?: string; onsignout?: () => void; counts?: Record<string, { text: string; danger?: boolean }> } = $props();
	let open = $state(false);
	const views = $derived([{ id: '', label: t('viewAs.owner') }, ...roles.filter((r) => r !== 'owner').map((r) => ({ id: r, label: roleLabels[r] }))]);
	const phoneCount = (id: string) => counts[id] && (Number(counts[id].text) > 9 ? '9+' : counts[id].text);
	let button: HTMLButtonElement;
	// A long list folds, so the owner's menu does not scroll. Money is a daily screen, so its group starts open.
	const long = $derived(more.reduce((n, g) => n + g.items.length, 0) > 10);
	const inMore = $derived(more.some((g) => g.items.some((i) => current(i.href))));
	$effect(() => {
		page.url.pathname;
		open = false;
	});

	const active = $derived(currentHref(page.url.pathname, [...items, ...more.flatMap((g) => g.items)].map((i) => i.href)));
	const current = (href: string) => href === active;

	function escape(event: KeyboardEvent) {
		if (!open || event.key !== 'Escape') return;
		open = false;
		button.focus();
	}
</script>

<svelte:window onkeydown={escape} />

<nav class="bottom" aria-label={t('nav.bottom')}>
	<ul style="--count: {items.length + (more.length || user ? 1 : 0)}">
		{#each items as item (item.id)}
			<li>
				<a href={item.href} title={item.label} aria-current={current(item.href) ? 'page' : undefined}>
					<span class="glyph"><Icon name={item.icon} />{#if counts[item.id]}<span class="count" class:danger={counts[item.id].danger} title={item.id === 'inbox' ? t('nav.inboxCount', { n: counts[item.id].text }) : undefined}>{phoneCount(item.id)}</span>{/if}</span>
						<span>{item.label}</span>
				</a>
			</li>
		{/each}
		{#if more.length || user}
			<li>
				<button bind:this={button} type="button" aria-expanded={open} aria-current={inMore ? 'page' : undefined} onclick={() => (open = !open)}>
					<Icon name="list" />
					<span>{moreLabel || t('nav.more')}</span>
				</button>
			</li>
		{/if}
	</ul>
</nav>
{#if open}
	<button type="button" class="backdrop" aria-label={t('nav.close')} onclick={() => (open = false)}></button>
	<div class="sheet" role="dialog" aria-label={moreLabel || t('nav.more')}>
			<div class="sheethead"><p class="hotel"><strong>{session.propertyName}</strong><span class="by">{t('shell.byOperator')}</span></p><button type="button" class="x" aria-label={t('nav.close')} onclick={() => (open = false)}><Icon name="close" /></button></div>
		{#each more as group (group.id)}
			<details open={!long || group.items.some((i) => i.href === active || i.id === 'money')}>
				<summary><h2>{group.label}</h2></summary>
				<ul>
				{#each group.items as item (item.id)}
					<li><a href={item.href} aria-current={current(item.href) ? 'page' : undefined}><Icon name={item.icon} /><span>{item.label}</span></a></li>
				{/each}
			</ul>
			</details>
		{/each}
		{#if user && onsignout}
			<div class="account">
				<p class="who"><strong>{user}</strong> <span>{role}</span></p>
				{#if session.role === 'owner'}<Select label={t('shell.viewAs')} options={views} value={session.viewingAs ?? ''} onchange={(id) => void session.setViewAs(id as Role | '')} />{/if}
				{#if offered().length > 1}<LanguagePicker />{:else}<p class="who"><span>{t('shell.language')}</span> <span>{t('shell.languageName')}</span></p>{/if}
				<Button variant="quiet" block onclick={() => ((open = false), (shortcutState.help = true))}>{t('shell.help')}</Button>
				<Button variant="quiet" block onclick={onsignout}>{t('shell.signOut')}</Button>
			</div>
		{/if}
	</div>
{/if}

<style>
	.bottom {
		position: fixed;
		inset-inline: 0;
		inset-block-end: 0;
		z-index: var(--layer-sticky);
		background: var(--color-surface);
		border-block-start: var(--border-width) solid var(--color-border);
		box-shadow: var(--shadow-bar);
		padding-block-end: env(safe-area-inset-bottom);
	}
	@media (min-width: 640px) {
		.bottom {
			display: none;
		}
	}
	ul {
		list-style: none;
		margin: 0;
		padding: 0;
		display: grid;
		grid-template-columns: repeat(var(--count), minmax(0, 1fr));
	}
	a,
	button:not(.backdrop) {
		display: flex;
		flex-direction: column;
		align-items: center;
		justify-content: flex-start; /* icons share one row even when one label wraps to 2 lines */
		gap: var(--space-1);
		padding-block: var(--space-2);
		min-block-size: var(--bottom-bar-height);
		padding-inline: var(--space-1);
		color: var(--color-text-subtle);
		font: var(--font-caption);
		text-decoration: none;
		text-align: center;
	}
	a > span:last-child,
	button:not(.backdrop) > span:last-child {
		max-inline-size: 100%;
		overflow-wrap: anywhere; /* a long name wraps to a second line, never cut */
		line-height: 1.15;
	}
	[aria-current='page'] {
		color: var(--color-action-ink);
		background: var(--color-action-wash);
		border-radius: var(--radius-control);
	}
	a:focus-visible,
	button:focus-visible {
		outline: var(--border-width-strong) solid var(--color-focus);
		outline-offset: calc(-1 * var(--border-width-strong));
	}
	button:not(.backdrop) {
		inline-size: 100%;
		border: 0;
		background: transparent;
		cursor: pointer;
	}
	.backdrop {
		position: fixed;
		inset: 0;
		z-index: var(--layer-popover);
		border: 0;
		background: var(--color-ink);
		opacity: var(--scrim-opacity);
	}
	.sheet {
		position: fixed;
		inset-inline: 0;
		inset-block-end: calc(var(--bottom-bar-height) + env(safe-area-inset-bottom));
		z-index: var(--layer-panel);
		max-block-size: 70dvh;
		overflow-y: auto;
		padding: var(--space-3);
		background: var(--color-surface);
		border-block-start: var(--border-width) solid var(--color-border);
		box-shadow: var(--shadow-float);
	}
	.sheethead { inline-size: 100%; display: flex; align-items: flex-start; justify-content: space-between; gap: var(--space-2); }
	.hotel { flex: 1; margin: 0; display: flex; flex-direction: column; min-inline-size: 0; overflow-wrap: anywhere; }
	.sheethead .x { flex: none; inline-size: var(--control-height-compact); display: grid; place-items: center; min-inline-size: var(--control-height-compact); min-block-size: var(--control-height-compact); border: 0; border-radius: var(--radius-md); background: transparent; color: var(--color-text-muted); cursor: pointer; }
	.by {
		margin: 0;
		color: var(--color-text-subtle);
		font: var(--font-caption);
	}
	.account {
		display: flex;
		flex-direction: column;
		gap: var(--gap-tight);
		padding-block-start: var(--gap-group);
		margin-block-start: var(--gap-group);
		border-block-start: var(--border-width) solid var(--color-divider);
	}
	.account :global(.button) {
		justify-content: flex-start;
		padding-inline: var(--space-2);
	}
	.who {
		display: flex;
		justify-content: space-between;
		margin: 0;
		padding-inline: var(--space-2);
		font: var(--font-body);
	}
	.glyph {
		position: relative;
		display: inline-flex;
	}
	.count {
		position: absolute;
		inset-block-start: calc(var(--space-1) * -1);
		inset-inline-start: 100%;
		margin-inline-start: calc(var(--space-2) * -1);
		min-inline-size: var(--space-4);
		padding-inline: var(--space-1);
		border-radius: var(--radius-full);
		background: var(--color-action);
		color: var(--color-text-inverse);
		font: var(--font-caption);
		line-height: var(--space-4);
		text-align: center;
	}
	.count.danger {
		background: var(--color-status-danger-fg);
	}
	.sheet h2 {
		margin: var(--space-2) 0;
		font: var(--font-label);
		color: var(--color-text-subtle);
	}
	.sheet ul {
		display: block;
	}
	.sheet a {
		flex-direction: row;
		justify-content: flex-start;
		min-block-size: var(--control-height);
		padding-inline: var(--space-2);
		font: var(--font-body);
	}
	@media (min-width: 640px) {
		.backdrop,
		.sheet {
			display: none;
		}
	}
	summary { display: flex; align-items: center; min-block-size: var(--control-height); cursor: pointer; }
	summary h2::after { content: ' ▾'; }
	details:not([open]) summary h2::after { content: ' ▸'; }
</style>
