<script lang="ts">
	import { onMount } from 'svelte';
	import { goto } from '$app/navigation';
	import { api, errorText } from '#lib/api.ts';
	import { t } from '#lib/i18n.ts';
	import { allowed, tabsFor } from '#lib/nav.ts';
	import { session } from '#lib/session.svelte.ts';
	import Button from '#lib/ui/Button.svelte';
	import LoadState from '#lib/ui/LoadState.svelte';
	import PageHeader from '#lib/ui/PageHeader.svelte';
	import StatusBadge from '#lib/ui/StatusBadge.svelte';
	import SidePanel from '#lib/ui/SidePanel.svelte';

	type Row = { id: string; href: string; done: boolean; set: string };
	// Ruling: the first booking needs rooms, prices and staff; the booking site needs payments and content; automations are optional.
	const steps = [{ id: 'first', rows: ['rooms', 'prices', 'staff'] }, { id: 'online', rows: ['payments', 'site'] }, { id: 'optional', rows: ['automations'] }];
	let shown = $state<Row | null>(null);
	let panelOpen = $state(false);

	const role = $derived(session.effectiveRole);
	let checked = $state<Row[] | null>(null);
	let message = $state('');

	const count = (path: string) => api.get<unknown[]>(path).then((r) => r.length);
	const anyOn = (path: string) => api.get<{ enabled: boolean }[]>(path).then((r) => r.some((x) => x.enabled));

	// shortcut: a check that fails counts as not done, because the row only says what to do next; replace if a wrong "not done" starts to mislead.
	let misses = 0;
	let roomCount = 0;
	let lastError: unknown;
	const ask = (p: Promise<boolean>) => p.catch((e) => (misses++, (lastError = e), false));

	async function load() {
		message = '';
		misses = 0;
		const [rooms, types, plans, staff, payments, automations, site] = await Promise.all([
			ask(count('/api/rooms').then((n) => ((roomCount = n), n > 0))),
			ask(count('/api/room-types').then((n) => n > 0)),
			ask(count('/api/rate-plans').then((n) => n > 0)),
			ask(count('/api/staff').then((n) => n > 1)),
			ask(anyOn('/api/payment-types')),
			ask(anyOn('/api/automations')),
			ask(api.get<{ photos: unknown[]; amenities: unknown[] }>('/api/site').then((s) => s.photos.length + s.amenities.length > 0))
		]);
		if (misses === 7) return void (message = errorText(lastError)); // every check failed, so "not done" would mislead
		const what = (done: boolean, text = t('setup.set.yes')) => (done ? text : t('setup.set.none'));
		checked = [
			{ id: 'rooms', href: '/rooms', done: rooms, set: what(rooms, t('setup.set.rooms', { n: roomCount })) },
			{ id: 'prices', href: '/prices/plans', done: types && plans, set: what(types && plans) },
			{ id: 'staff', href: '/setup/staff', done: staff, set: what(staff) },
			{ id: 'payments', href: '/setup/booking-site', done: payments, set: what(payments) },
			{ id: 'automations', href: '/setup/automations', done: automations, set: what(automations) },
			{ id: 'site', href: '/setup/site-content', done: site, set: what(site) }
		];
	}

	onMount(() => {
		// A role without the checklist (revenue) lands on its first tab.
		const first = role ? tabsFor(role, '/setup')[0] : undefined;
		if (first && first.href !== '/setup') goto(first.href, { replaceState: true });
		else load();
	});

	// A row shows only when the role can open where it leads.
	const rows = $derived((checked ?? []).filter((r) => role && allowed(role, r.href)));
	const done = $derived(rows.filter((r) => r.done).length);
</script>

<svelte:head><title>{t('setup.title')} · {t('app.name')}</title></svelte:head>

<PageHeader title={t('setup.title')} note={t('setup.note')} />
<LoadState loaded={!!checked} {message} what={t('setup.title')} onretry={load} />

{#if checked}
	<p class="progress" id="setup-progress">{t('setup.progress', { done, total: rows.length })}</p>
	<div class="bar" role="progressbar" aria-labelledby="setup-progress" aria-valuemin={0} aria-valuemax={rows.length} aria-valuenow={done}>
		<span style="--share: {rows.length ? done / rows.length : 0}"></span>
	</div>
	{#if done === rows.length}<p role="status" class="muted">{t('setup.allDone')}</p>{/if}
	{#each steps as step (step.id)}
		{@const list = rows.filter((r) => step.rows.includes(r.id))}
		{#if list.length}
			<section class="step">
				<h2>{t(`setup.step.${step.id}`)}</h2>
				<p class="muted">{t('setup.step.progress', { done: list.filter((r) => r.done).length, total: list.length })}</p>
				<ul class="rows">
					{#each list as row (row.id)}
						<li>
							<div class="what">
								<button type="button" class="name" onclick={() => ((shown = row), (panelOpen = true))}>{t(`setup.row.${row.id}`)}</button>
								<span class="muted">{t(`setup.row.${row.id}.note`)}</span>
							</div>
							<span class="muted">{row.set}</span>
							<StatusBadge tone={row.done ? 'success' : 'warning'}>{row.done ? t('setup.done') : t('setup.todo')}</StatusBadge>
							<Button variant={row.done ? 'quiet' : 'secondary'} href={row.href}>{row.done ? t('setup.open') : t('setup.start')}</Button>
						</li>
					{/each}
				</ul>
			</section>
		{/if}
	{/each}
	{#if shown}
		<SidePanel title={t(`setup.row.${shown.id}`)} bind:open={panelOpen}>
			<p>{t(`setup.row.${shown.id}.note`)}</p>
			<p class="muted">{t('setup.set.label')}: {shown.set}</p>
			{#snippet actions()}<Button href={shown!.href}>{shown!.done ? t('setup.open') : t('setup.start')}</Button>{/snippet}
		</SidePanel>
	{/if}
{/if}

<style>
	.progress {
		margin: 0;
		font: var(--font-label);
	}
	h2 {
		margin: 0;
		font: var(--font-heading);
	}
	.step {
		display: flex;
		flex-direction: column;
		gap: var(--gap-related);
	}
	.name {
		all: unset;
		cursor: pointer;
		font: var(--font-body-strong);
		min-block-size: var(--control-height);
	}
	.bar {
		block-size: var(--space-2);
		border-radius: var(--radius-full);
		background: var(--color-surface-muted);
		overflow: hidden;
	}
	.bar span {
		display: block;
		block-size: 100%;
		inline-size: calc(var(--share) * 100%);
		background: var(--color-status-success-dot);
	}
	.rows {
		display: flex;
		flex-direction: column;
		gap: var(--gap-related);
		margin: 0;
		padding: 0;
		list-style: none;
	}
	li {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: var(--gap-related);
		padding: var(--space-4);
		border: var(--border-width) solid var(--color-border);
		border-radius: var(--radius-card);
		background: var(--color-surface);
	}
	.what {
		flex: 1 1 var(--hovercard-width);
		display: flex;
		flex-direction: column;
		min-inline-size: 0;
	}
	.muted {
		color: var(--color-text-muted);
		font: var(--font-body);
	}
</style>
