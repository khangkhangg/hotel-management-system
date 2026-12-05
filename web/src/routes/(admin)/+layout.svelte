<script lang="ts">
	import type { Snippet } from 'svelte';
	import { onMount } from 'svelte';
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import { api, ApiError, onUnauthorized } from '#lib/api.ts';
	import { t } from '#lib/i18n.ts';
	import { session } from '#lib/session.svelte.ts';
	import Button from '#lib/ui/Button.svelte';
	import PageHeader from '#lib/ui/PageHeader.svelte';

	let { children }: { children: Snippet } = $props();
	let access = $state<'checking' | 'yes' | 'no'>('checking');
	const links = [
		{ href: '/admin', label: 'admin.navOrganizations' },
		{ href: '/admin/users', label: 'admin.navUsers' },
		{ href: '/admin/system', label: 'admin.navSystem' }
	];
	const here = (href: string) => (href === '/admin' ? page.url.pathname === href || page.url.pathname.startsWith('/admin/organizations') : page.url.pathname.startsWith(href));

	onMount(async () => {
		onUnauthorized(() => void goto(access === 'yes' ? '/sign-in?expired=1' : session.signInPath));
		try {
			await api.get('/api/admin/me'); // the server decides; this page only shows or hides
			access = 'yes';
		} catch (e) {
			access = e instanceof ApiError && e.status === 401 ? 'checking' : 'no';
		}
	});
</script>

<svelte:head>
	<title>{t('admin.title')} · {t('app.name')}</title>
	<meta name="robots" content="noindex,nofollow" />
</svelte:head>

<div class="admin">
	<header class="bar">
		<p class="brand">{t('admin.title')}</p>
		<nav aria-label={t('admin.nav')}>
			{#each links as l (l.href)}
				<a href={l.href} aria-current={here(l.href) ? 'page' : undefined}>{t(l.label)}</a>
			{/each}
		</nav>
		<Button variant="quiet" href="/" icon="left">{t('admin.back')}</Button>
	</header>
	<main>
		{#if access === 'yes'}
			{@render children()}
		{:else if access === 'no'}
			<PageHeader title={t('admin.noAccess')} note={t('admin.noAccessNote')} />
		{/if}
	</main>
</div>

<style>
	.admin {
		min-block-size: 100dvh;
		background: var(--color-page);
		color: var(--color-text);
	}
	.bar {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: var(--gap-group);
		padding: var(--space-3) var(--pad-page-compact);
		border-block-end: var(--border-width) solid var(--color-border);
		background: var(--color-surface);
	}
	.brand {
		margin: 0;
		font: var(--font-title);
	}
	nav {
		display: flex;
		flex: 1;
		flex-wrap: wrap;
		gap: var(--gap-related);
	}
	nav a {
		display: inline-flex;
		align-items: center;
		min-block-size: var(--control-height);
		padding-inline: var(--pad-control-x);
		border-radius: var(--radius-control);
		color: var(--color-text-muted);
		font: var(--font-body-strong);
		text-decoration: none;
	}
	nav a[aria-current='page'] {
		background: var(--color-surface-sunken);
		color: var(--color-text);
	}
	main {
		display: flex;
		flex-direction: column;
		gap: var(--gap-section);
		padding: var(--pad-page-compact);
	}
	/* a phone: name and back link share the first row, the tabs get their own row and scroll if they must */
	.brand {
		flex: 1 1 0;
	}
	nav {
		order: 3;
		flex: 1 0 100%;
		flex-wrap: nowrap;
		overflow-x: auto;
	}
	@media (min-width: 640px) {
		.bar,
		main {
			padding-inline: var(--pad-page);
		}
		.brand {
			flex: none;
		}
		nav {
			order: 0;
			flex: 1;
			overflow-x: visible;
		}
	}
</style>
