<script lang="ts">
	import { allowed } from '#lib/nav.ts';
	import { session } from '#lib/session.svelte.ts';
	import NotificationBell from './NotificationBell.svelte';
	import GlobalSearch from './GlobalSearch.svelte';
	import OfflineChip from './OfflineChip.svelte';
	import ShortcutHost from './ShortcutHost.svelte';
	import UserMenu from './UserMenu.svelte';
	import { shortcutState } from './shortcuts.svelte.ts';
	import ReservationPanel from '#lib/booking/ReservationPanel.svelte';

	let { onsignout }: { onsignout: () => void } = $props();

	let stayId = $state<string | null>(null);
	let changed = false;

	// Pages load their own data, so a change made here shows after a reload.
	function closeStay() {
		stayId = null;
		if (changed) location.reload();
	}

	const canSearch = $derived(!!session.effectiveRole && allowed(session.effectiveRole, '/guests'));
</script>

<header class="topbar">
	<div class="where"><span class="name">{session.propertyName}</span></div>
	{#if canSearch}<div class="find"><GlobalSearch onpick={(id) => (stayId = id)} /></div>{/if}
	<div class="end">
		<OfflineChip />
		<NotificationBell />
		<UserMenu {onsignout} />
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
		flex: 1 1 0;
		min-inline-size: 0;
	}
	.name {
		display: block;
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
		font: var(--font-heading);
		color: var(--color-text);
	}
	.find {
		flex: 0 0 auto;
	}
	.end {
		display: flex;
		align-items: center;
		gap: var(--gap-tight);
	}
	@media (min-width: 640px) {
		.topbar {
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
