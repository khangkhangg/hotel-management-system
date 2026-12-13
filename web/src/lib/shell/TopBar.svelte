<script lang="ts">
	import { allowed } from '#lib/nav.ts';
	import { onMount } from 'svelte';
	import { formatClock } from '#lib/format.ts';
	import { session } from '#lib/session.svelte.ts';
	import NotificationBell from './NotificationBell.svelte';
	import HotelLogo from './HotelLogo.svelte';
	import GuestSiteLink from './GuestSiteLink.svelte';
	import GlobalSearch from './GlobalSearch.svelte';
	import OfflineChip from './OfflineChip.svelte';
	import ShiftChip from './ShiftChip.svelte';
	import { goto } from '$app/navigation';
	import ShortcutHost from './ShortcutHost.svelte';
	import UserMenu from './UserMenu.svelte';
	import HoverCard from '#lib/ui/HoverCard.svelte';
	import StatusBadge from '#lib/ui/StatusBadge.svelte';
	import { t } from '#lib/i18n.ts';
	import { below } from '#lib/guest/narrow.ts';
	import { shortcutState } from './shortcuts.svelte.ts';
	import ReservationPanel from '#lib/booking/ReservationPanel.svelte';

	let { onsignout, demo = false, viewing = '', onback, kiosk = false }: { onsignout: () => void; demo?: boolean; viewing?: string; onback?: () => void; kiosk?: boolean } = $props();

	// On a phone the chips leave the bar and live in the account menu, so the bar stays one row.
	const phone = below(640);
	let now = $state(new Date());
	onMount(() => {
		const timer = setInterval(() => (now = new Date()), 30_000);
		return () => clearInterval(timer);
	});

	let stayId = $state<string | null>(null);
	let changed = false;

	// Pages load their own data, so a change made here shows after a reload.
	function closeStay() {
		stayId = null;
		if (changed) location.reload();
	}

	const canSite = $derived(!!session.effectiveRole && allowed(session.effectiveRole, '/setup/booking-site'));
	const canSearch = $derived(!!session.effectiveRole && allowed(session.effectiveRole, '/guests'));
	const rooms = $derived(!!session.effectiveRole && allowed(session.effectiveRole, '/rooms'));
	// owners and revenue managers work no shifts
	const shifts = $derived(['manager', 'front_desk', 'housekeeping', 'kitchen'].includes(session.role ?? ''));
</script>

<header class="topbar">
	<div class="where">{#if canSite}<span class="mark"><HotelLogo /></span>{/if}<span class="name" title={session.propertyName}>{session.propertyName}</span></div>
	{#if canSearch && !kiosk}<div class="find"><GlobalSearch guests {rooms} onpick={(id) => (stayId = id)} onopen={(href) => goto(href)} /></div>{/if}
	<div class="end">
		{#if !phone.current}{#if demo}<HoverCard title={t('shell.demoChip')} lines={[]} note={t('shell.demoBanner')}>{#snippet trigger(attrs)}<span class="chip" {...attrs} tabindex="0"><StatusBadge tone="info">{t('shell.demoChip')}</StatusBadge></span>{/snippet}</HoverCard>{/if}
		{#if viewing}<HoverCard title={t('viewAs.banner', { role: viewing })} lines={[]} hint={t('viewAs.tip', { role: viewing })}>{#snippet trigger(attrs)}<button type="button" class="chip" aria-label={t('viewAs.banner', { role: viewing })} {...attrs} onclick={onback}><StatusBadge tone="warning">{viewing}</StatusBadge></button>{/snippet}</HoverCard>{/if}{/if}
		{#if session.timeZone}<span class="clock">{formatClock(now, session.timeZone)}</span>{/if}
		{#if shifts && !phone.current}<ShiftChip />{/if}
		<OfflineChip />
		{#if canSite}<GuestSiteLink />{/if}{#if !kiosk}<NotificationBell />{/if}
		<UserMenu {onsignout} demo={phone.current && demo} viewing={phone.current ? viewing : ''} {onback} status={phone.current && shifts ? shiftStatus : undefined} />
	{#snippet shiftStatus()}<ShiftChip />{/snippet}
	</div>
</header>

<ShortcutHost />
{#if stayId}<ReservationPanel id={stayId} onclose={closeStay} onchange={() => (changed = true)} />{/if}

<style>
	.topbar {
		position: sticky;
		inset-block-start: 0;
		z-index: var(--layer-header);
		display: flex;
		align-items: center;
		gap: var(--gap-group);
		min-block-size: var(--topbar-height);
		padding-inline: var(--space-4);
		background: var(--color-surface);
		border-block-end: var(--border-width) solid var(--color-border);
	}
	/* the hotel name is in the menu head from 640 px up, so the bar shows it on a phone only */
	.where {
		display: flex;
		align-items: center;
		gap: var(--gap-related);
		flex: 1 1 0;
		min-inline-size: 0;
	}
	/* on a phone the logo, search, site link, bell and avatar left the name 2 letters at 320 px, so the logo goes */
	@media (width < 640px) {
		.mark { display: none; }
	}
	.name {
		min-inline-size: 0;
		display: -webkit-box;
		-webkit-box-orient: vertical;
		-webkit-line-clamp: 3;
		line-clamp: 3;
		overflow: hidden;
		overflow-wrap: anywhere;
		text-wrap: balance; /* two lines of the same length, never a lone last word */
		font: var(--font-heading);
		color: var(--color-text);
	}
	.chip {
		display: inline-flex;
		padding: 0;
		border: 0;
		background: none;
		cursor: pointer;
	}
	.clock {
		display: none;
		font: var(--font-caption);
		color: var(--color-text-subtle);
		white-space: nowrap;
	}
	.find {
		flex: 0 0 auto;
	}
	.end {
		display: flex;
		align-items: center;
		gap: var(--gap-tight);
	}
	/* a phone bar is one 56 px row: name, search, bell, avatar */
	.topbar {
		min-block-size: var(--topbar-height-phone);
		padding-inline: var(--space-3);
	}
	.end {
		margin-inline-start: auto;
	}
	@media (min-width: 640px) {
	
		.clock {
			display: block;
		}
		.topbar {
			min-block-size: var(--topbar-height);
			padding-inline: var(--space-6);
		}
		.where {
			display: none;
		}
		.find {
			flex: 1 1 0;
		}
		.end {
			margin-inline-start: auto;
		}
	}
</style>
