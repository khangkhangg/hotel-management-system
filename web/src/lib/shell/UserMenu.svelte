<script lang="ts">
	import type { Snippet } from 'svelte';
	import HoverCard from '#lib/ui/HoverCard.svelte';
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import { landingAfterViewAs, roleLabels, roles, type Role } from '#lib/nav.ts';
	import { t, offered } from '#lib/i18n.ts';
	import LanguagePicker from './LanguagePicker.svelte';
	import { session } from '#lib/session.svelte.ts';
	import Icon from '#lib/ui/Icon.svelte';
	import StatusBadge from '#lib/ui/StatusBadge.svelte';
	import { shortcutState } from './shortcuts.svelte.ts';
	// keyboard shortcuts mean nothing on a touch screen
	const touch = typeof window !== 'undefined' && !!window.matchMedia?.('(pointer: coarse)').matches;

	let { onsignout, demo = false, viewing = '', onback, status }: { onsignout: () => void; demo?: boolean; viewing?: string; onback?: () => void; status?: Snippet } = $props();

	let open = $state(false);
	let root: HTMLElement;
	const name = $derived(session.current?.user.name ?? '');
	const initials = $derived(name.split(/\s+/).filter(Boolean).slice(0, 2).map((w) => w[0].toLocaleUpperCase()).join(''));
	const views = $derived([{ id: '', label: t('viewAs.owner') }, ...roles.filter((r) => r !== 'owner').map((r) => ({ id: r, label: roleLabels[r] }))]);

	const items = () => [...root.querySelectorAll<HTMLElement>('[role^="menuitem"]')];
	// The page on screen may not exist for the new role: go to that role's first menu item
	async function viewAs(role: Role | '') {
		await session.setViewAs(role);
		const to = session.effectiveRole && landingAfterViewAs(session.effectiveRole, page.url.pathname);
		if (to) await goto(to);
	}

	async function toggle() {
		open = !open;
		if (open) {
			await Promise.resolve();
			items()[0]?.focus();
		}
	}
	function choose(action: () => void) {
		open = false;
		action();
	}
	function key(event: KeyboardEvent) {
		if (!open) return;
		if (event.key === 'Escape') {
			event.preventDefault();
			event.stopPropagation();
			open = false;
			root.querySelector<HTMLElement>('.avatar')?.focus();
		}
		if (event.key !== 'ArrowDown' && event.key !== 'ArrowUp') return;
		event.preventDefault();
		const list = items();
		const at = list.indexOf(document.activeElement as HTMLElement);
		list[(at + (event.key === 'ArrowDown' ? 1 : -1) + list.length) % list.length]?.focus();
	}
	function outside(event: PointerEvent) {
		if (open && !root.contains(event.target as Node)) open = false;
	}
</script>

<svelte:window onpointerdown={outside} />

<div class="account" bind:this={root} onkeydown={key} role="presentation">
	<button type="button" class="avatar" aria-haspopup="menu" aria-expanded={open} onclick={toggle}>
		<span aria-hidden="true">{initials}</span>{#if demo || viewing}<span class="dot" aria-hidden="true"></span>{/if}<span class="visually-hidden">{t('shell.account')}</span>
	</button>
	{#if open}
		<div class="panel" role="menu" aria-label={t('shell.account')}>
			<div class="who" role="none">
				<strong>{name}</strong>
				<StatusBadge tone="info">{roleLabels[session.role as Role]}</StatusBadge>
			</div>
				{#if demo || viewing || status}
					<div class="chips" role="none">
						{#if demo}<HoverCard title={t('shell.demoChip')} lines={[]} note={t('shell.demoBanner')}>{#snippet trigger(attrs)}<span class="chip" {...attrs} tabindex="0"><StatusBadge tone="info">{t('shell.demoChip')}</StatusBadge></span>{/snippet}</HoverCard>{/if}
						{#if viewing}<HoverCard title={t('viewAs.banner', { role: viewing })} lines={[]} hint={t('viewAs.tip', { role: viewing })}>{#snippet trigger(attrs)}<button type="button" class="chip" aria-label={t('viewAs.banner', { role: viewing })} {...attrs} onclick={() => choose(() => onback?.())}><StatusBadge tone="warning">{viewing}</StatusBadge></button>{/snippet}</HoverCard>{/if}
						{@render status?.()}
					</div>
				{/if}
			{#if offered().length > 1}<LanguagePicker />{:else}<p class="row" role="none"><span>{t('shell.language')}</span><span>{t('shell.languageName')}</span></p>{/if}
			{#if !touch}<button type="button" role="menuitem" onclick={() => choose(() => (shortcutState.help = true))}>{t('shell.help')}</button>{/if}
			{#if session.role === 'owner'}
				<div role="group" aria-label={t('shell.viewAs')}>
					<p class="group" role="none">{t('shell.viewAs')}</p>
					{#each views as v (v.id)}
						<button type="button" role="menuitemradio" aria-checked={(session.viewingAs ?? '') === v.id} onclick={() => choose(() => void viewAs(v.id as Role | ''))}>{v.label}{#if (session.viewingAs ?? '') === v.id}<Icon name="check" />{/if}</button>
					{/each}
				</div>
			{/if}
			<div class="divider" role="none"></div>
			<button type="button" role="menuitem" onclick={() => choose(onsignout)}>{t('shell.signOut')}</button>
		</div>
	{/if}
</div>

<style>
	.account {
		position: relative;
	}
	.avatar {
		inline-size: var(--control-height);
		block-size: var(--control-height);
		display: grid;
		place-items: center;
		border: 0;
		border-radius: var(--radius-full);
		background: var(--color-action-wash);
		color: var(--color-action-ink);
		font: var(--font-label);
		cursor: pointer;
	}
	.avatar:focus-visible,
	button[role^='menuitem']:focus-visible {
		outline: var(--border-width-strong) solid var(--color-focus);
		outline-offset: calc(-1 * var(--border-width-strong));
	}
	.avatar {
		position: relative;
	}
	.dot {
		position: absolute;
		inset-block-start: 0;
		inset-inline-end: 0;
		inline-size: var(--space-3);
		block-size: var(--space-3);
		border-radius: var(--radius-full);
		background: var(--color-status-info-fg);
		border: var(--border-width-strong) solid var(--color-surface);
	}
	.chips {
		display: flex;
		flex-wrap: wrap;
		gap: var(--gap-related);
		padding: var(--space-2);
		border-block-end: var(--border-width) solid var(--color-divider);
	}
	.chip {
		border: 0;
		background: none;
		padding: 0;
		cursor: pointer;
	}
	.panel {
		position: absolute;
		inset-block-start: calc(100% + var(--space-1));
		inset-inline-end: 0;
		z-index: var(--layer-popover);
		min-inline-size: var(--field-min);
		inline-size: max-content;
		max-inline-size: calc(100vw - 2 * var(--space-4));
		display: flex;
		flex-direction: column;
		gap: var(--space-1);
		padding: var(--space-2);
		background: var(--color-surface);
		border: var(--border-width) solid var(--color-border);
		border-radius: var(--radius-lg);
		box-shadow: var(--shadow-float);
	}
	.who {
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: var(--gap-related);
		padding: var(--space-2) var(--space-3);
		font: var(--font-body-strong);
	}
	.row,
	.group {
		display: flex;
		justify-content: space-between;
		gap: var(--gap-related);
		margin: 0;
		padding: var(--space-2) var(--space-3);
		color: var(--color-text-subtle);
		font: var(--font-caption);
	}
	button[role^='menuitem'] {
		display: flex;
		align-items: center;
		justify-content: space-between;
		min-block-size: var(--control-height);
		padding-inline: var(--space-3);
		border: 0;
		border-radius: var(--radius-control);
		background: none;
		color: var(--color-text);
		font: var(--font-body);
		text-align: start;
		cursor: pointer;
		inline-size: 100%;
	}
	button[aria-checked='true'] {
		background: var(--color-action-wash);
		color: var(--color-action-ink);
	}
	@media (hover: hover) {
		button[role^='menuitem']:hover {
			background: var(--color-button-quiet-bg-hover);
		}
	}
	.divider {
		border-block-start: var(--border-width) solid var(--color-divider);
		margin-block: var(--space-1);
	}
</style>
