<script lang="ts">
	import { afterNavigate, goto } from '$app/navigation';
	import { page } from '$app/state';
	import { onMount, type Snippet } from 'svelte';
	import { MediaQuery } from 'svelte/reactivity';
	import { api, ApiError, onUnauthorized, errorText } from '#lib/api.ts';
	import { drafts, returnTo } from '#lib/draft.ts';
	import { t } from '#lib/i18n.ts';
	import { accessName, allowed, homeFor, homeName, itemsFor, moreGrouped, moreLabel, roleLabels, rolesFor, deniedName, tabAt, tabsFor, groupsFor } from '#lib/nav.ts';
	import { session } from '#lib/session.svelte.ts';
	import { opensWizard, type Progress } from '#lib/welcome/steps.ts';
	import BottomBar from '#lib/shell/BottomBar.svelte';
	import TabBar from '#lib/ui/TabBar.svelte';
	import Toaster from '#lib/ui/Toaster.svelte';
	import Sidebar from '#lib/shell/Sidebar.svelte';
	import ConnectionBanner from '#lib/shell/ConnectionBanner.svelte';
	import { connection } from '#lib/shell/connection.svelte.ts';
	import Dialog from '#lib/ui/Dialog.svelte';
	import TopBar from '#lib/shell/TopBar.svelte';
	import Button from '#lib/ui/Button.svelte';
	import SkeletonRows from '#lib/ui/SkeletonRows.svelte';
	import { menuCounts, type Count } from '#lib/shell/counts.ts';
	import PageHeader from '#lib/ui/PageHeader.svelte';

	let { children }: { children: Snippet } = $props();

	let ready = $state(false);
	// the public demo hotel says so on every screen; the address is missing when demo mode is off
	let demo = $state(false);
	let loadError = $state('');
	let counts = $state<Record<string, Count>>({});
	// read again on each screen, so a count drops once the work is done
	let changed = $state(0);
	$effect(() => {
		const bump = () => changed++;
		window.addEventListener('app:changed', bump);
		return () => window.removeEventListener('app:changed', bump);
	});
	$effect(() => {
		changed;
		if (ready && role && !session.current?.kiosk && page.url.pathname) void menuCounts(role).then((c) => (counts = c));
	});
	let collapsed = $state(false);
	let overlayOpen = $state(false);
	const desktop = new MediaQuery('(min-width: 1280px)');

	const role = $derived(session.effectiveRole);
	const items = $derived(role ? itemsFor(role) : []);
	const expanded = $derived(desktop.current ? !collapsed : overlayOpen);
	const path = $derived(page.url.pathname);
	// The open menu ends on navigation, so its scrim never stays over the next screen.
	$effect(() => {
		path;
		overlayOpen = false;
	});
	// The desk kiosk is for the next person to clock in, so the staff menu and search stay out of it.
	const kiosk = $derived(path === '/kiosk');
	// The server holds a desk session in the kiosk, so a typed address comes back here.
	const held = $derived(!!session.current?.kiosk && !kiosk);
	$effect(() => {
		if (ready && held) void goto('/kiosk', { replaceState: true });
	});
	const viewingLabel = $derived(session.viewingAs ? t('shell.viewingAs', { role: roleLabels[session.viewingAs] }) : roleLabels[session.effectiveRole ?? 'manager']);
	const noAccess = $derived({ screen: (path.startsWith('/setup') ? deniedName(path) : role ? accessName(role, path) : deniedName(path)) ?? t('access.thisPage'), roles: rolesFor(path).map((r) => roleLabels[r].toLocaleLowerCase()) });
	const rolesText = $derived(noAccess.roles.length > 1 ? `${noAccess.roles.slice(0, -1).join(', ')} ${t('access.and')} ${noAccess.roles.at(-1)}` : (noAccess.roles[0] ?? ''));
	const tabset = $derived(role ? tabsFor(role, path, session.longStay) : []);
	const groups = $derived(role ? groupsFor(role, path) : []);
	const denied = $derived(ready && role !== null && !allowed(role, path) && path !== '/' && page.route.id !== '/(app)/[...rest]');

	let loadCode = $state('');
	let stopConnection = () => {};
	onMount(() => {
		// A request that finds the session gone keeps where the person was and what they typed, then asks them to sign in again.
		onUnauthorized(() => {
			returnTo.set(location.pathname + location.search);
			drafts.save(location.pathname);
			const to = session.signInPath;
			session.clear();
			goto(to);
		});
		session
			.load()
			.then(() => {
				collapsed = readSidebar() === 'collapsed';
			api.get<{ demo: boolean }>('/api/demo/status').then((r) => (demo = r.demo), () => {});
			stopConnection = connection.start(session.current!.user.id);
				ready = true;
				// A new hotel's owner lands in the first-run wizard until it is finished or left. Older hotels have no wizard row.
				if (page.url.pathname === '/' && session.role === 'owner') {
					api.get<Progress>('/api/onboarding').then((o) => {
						if (opensWizard(o)) goto('/welcome', { replaceState: true });
					}).catch(() => {});
				}
			})
			.catch((e) => {
				if (!(e instanceof ApiError && e.status === 401)) {
					loadError = errorText(e);
					loadCode = e instanceof ApiError ? e.code : '';
				} // a 401 was handled above
			});
		return () => {
			onUnauthorized(null);
			stopConnection();
		};
	});

	// Signing in lands on the role's home. The overview at / is still a screen of its own for owners and managers,
	// reached from the menu; everyone else who opens / goes to the first item of their menu.
	let signedInJustNow = false;
	afterNavigate(({ from }) => {
		signedInJustNow = !!from?.url.pathname.startsWith('/sign-in');
	});
	$effect(() => {
		if (!ready || !role || path !== '/') return;
		if (!allowed(role, '/') || (signedInJustNow && homeFor(role) !== '/')) {
			signedInJustNow = false;
			goto(homeFor(role), { replaceState: true });
		}
	});

	let confirmSignOut = $state(false);
	// A shared computer must not keep the next person's view of what was waiting: try to send first, ask if some is left
	async function requestSignOut() {
		connection.refresh();
		if (connection.kept.length && connection.online) await connection.send().catch(() => {});
		if (connection.kept.length) confirmSignOut = true;
		else await signOut();
	}
	async function signOutAnyway() {
		connection.clear();
		confirmSignOut = false;
		await signOut();
	}
	async function signOut() {
		onUnauthorized(null); // a poll that answers 401 during sign-out is not an expired session
		await api.post('/api/sign-out').catch(() => {});
		session.leave();
		await goto('/sign-in');
	}

	const sidebarKey = () => `sidebar:${session.current?.user.id}`;
	function readSidebar() {
		try {
			return localStorage.getItem(sidebarKey());
		} catch {
			return null;
		}
	}
	function toggle() {
		if (!desktop.current) {
			overlayOpen = !overlayOpen;
			return;
		}
		collapsed = !collapsed;
		try {
			localStorage.setItem(sidebarKey(), collapsed ? 'collapsed' : 'expanded');
		} catch {
			/* storage blocked: the choice lasts until the page closes */
		}
	}
</script>

<svelte:head><meta name="robots" content="noindex,nofollow" />{#if denied}<title>{t('access.cannotOpen', { screen: noAccess.screen })} · {t('app.name')}</title>{/if}</svelte:head>

{#if loadError}
	<main class="failed">
		{#if loadCode === 'no_access'}<PageHeader title={loadError} />{:else}<PageHeader title={t('shell.errorTitle')} note={t('shell.errorHelp')} />{/if}
		<div class="actions">
			<Button variant="secondary" onclick={requestSignOut}>{t('topbar.signOut')}</Button>
			<Button onclick={() => location.reload()}>{t('common.retry')}</Button>
		</div>
	</main>
{:else if ready && role && !held}
	<div class="shell">
		{#if !kiosk}<Sidebar {items} {counts} more={role ? moreGrouped(role) : []} {expanded} overlay={!desktop.current} hotel={session.propertyName} ontoggle={toggle} moreLabel={role ? moreLabel(role) : ''} />{/if}
		<div class="main">
			<TopBar {kiosk} onsignout={requestSignOut} {demo} viewing={session.viewingAs ? roleLabels[session.viewingAs] : ''} onback={() => session.setViewAs('')} />
			<main id="main">
				{#key path}
					<div class="screen">
						{#if denied}
							<PageHeader title={t('access.cannotOpen', { screen: noAccess.screen })} note={t('access.openTo', { screen: noAccess.screen, roles: rolesText })} />
							<p><Button href={homeFor(role)}>{t('access.goHome', { screen: homeName(role) })}</Button></p>
						{:else}
							{#if tabset.length > 1}<TabBar tabs={tabset} {groups} value={tabAt(path)?.id ?? ''} label={t(`tabs.${path.split('/')[1]}`)} />{/if}
							{@render children()}
						{/if}
					</div>
				{/key}
			</main>
		</div>
		{#if !kiosk}<BottomBar {items} {counts} more={role ? moreGrouped(role) : []} user={session.current?.user.name ?? ''} role={viewingLabel} moreLabel={role ? moreLabel(role) : ''} onsignout={requestSignOut} />{/if}
		<Toaster />
		<ConnectionBanner wide={expanded && desktop.current} />
		<Dialog title={connection.kept.length === 1 ? t('signout.titleOne') : t('signout.title', { n: connection.kept.length })} bind:open={confirmSignOut}>
			<p>{t('signout.body')}</p>
			{#snippet actions()}
				<Button onclick={() => (confirmSignOut = false)}>{t('signout.stay')}</Button>
				<Button variant="secondary" onclick={signOutAnyway}>{t('signout.anyway')}</Button>
			{/snippet}
		</Dialog>
	</div>
{:else}
	<div class="shell" aria-busy="true" aria-label={t('shell.loading')}>
		<div class="blank"></div>
		<main><SkeletonRows /></main>
	</div>
{/if}

<style>
	.failed {
		display: flex;
		flex-direction: column;
		gap: var(--gap-group);
		max-inline-size: var(--form-width);
		margin: var(--space-8) auto;
		padding-inline: var(--space-4);
	}
	.actions {
		display: flex;
		flex-wrap: wrap;
		gap: var(--gap-related);
	}
	.shell {
		display: flex;
		min-block-size: 100dvh;
		background: var(--color-page);
	}
	.blank {
		display: none;
		inline-size: var(--rail-width);
		flex: none;
		background: var(--color-surface);
	}
	@media (min-width: 640px) {
		.blank {
			display: block;
		}
	}
	.main {
		flex: 1 1 0;
		min-inline-size: 0;
	}
	@media not all and (min-width: 640px) {
		.main {
			padding-block-end: calc(var(--bottom-bar-height) + env(safe-area-inset-bottom) + var(--gap-section));
		}
	}
	main {
		box-sizing: border-box;
		max-inline-size: var(--content-max-width);
		padding: var(--space-4);
	}
	@media (min-width: 640px) {
		main {
			padding: var(--space-6);
		}
	}
	.screen {
		display: flex;
		flex-direction: column;
		gap: var(--gap-section);
		animation: arrive var(--duration-screen) var(--ease-standard);
	}
	@media (prefers-reduced-motion: reduce) {
		.screen {
			animation: none;
		}
	}
	@keyframes arrive {
		from {
			transform: translateY(var(--space-2));
		}
		to {
			transform: none;
		}
	}
</style>
