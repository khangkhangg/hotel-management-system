<script lang="ts">
	import { onMount } from 'svelte';
	import { goto } from '$app/navigation';
	import { api, errorText } from '#lib/api.ts';
	import { addDays } from '#lib/booking/dates.ts';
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
	// What a guest reads before booking is in the second step: the rules and the policies they accept, the look of the site, and each room's words and photos.
	const steps = [{ id: 'first', rows: ['rules', 'rooms', 'prices', 'staff'] }, { id: 'online', rows: ['contact', 'payments', 'site', 'policies', 'branding', 'content'] }, { id: 'optional', rows: ['automations'] }];
	const policyFields = ['checkIn', 'checkOut', 'children', 'pets', 'smoking', 'houseRules', 'paymentDeposit', 'policies'];
	type SiteLite = { photos: unknown[]; amenities: unknown[]; texts?: Record<string, Record<string, string>>; logo?: string };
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
		const siteNow = api.get<SiteLite>('/api/site'); // read once for the booking site, the policies and the branding
		const [contact, rooms, types, plans, staff, payments, automations, site, rules, policies, branding, content, priced] = await Promise.all([
			ask(api.get<{ address: string; phone: string }>('/api/public-contact').then((c) => !!(c.address?.trim() || c.phone?.trim()))),
			ask(count('/api/rooms').then((n) => ((roomCount = n), n > 0))),
			ask(count('/api/room-types').then((n) => n > 0)),
			ask(count('/api/rate-plans').then((n) => n > 0)),
			ask(count('/api/staff').then((n) => n > 1)),
			ask(anyOn('/api/payment-types')),
			ask(anyOn('/api/automations')),
			ask(siteNow.then((s) => s.photos.length + s.amenities.length > 0)),
			ask(api.get<{ country: string }>('/api/rules').then((r) => !!r.country)),
			ask(siteNow.then((s) => Object.values(s.texts ?? {}).some((l) => policyFields.some((f) => l[f]?.trim())))),
			ask(siteNow.then((s) => !!s.logo)),
			ask(api.get<{ photos: unknown[]; descriptions: Record<string, string> }[]>('/api/site/rooms').then((l) => l.length > 0 && l.every((r) => r.photos.length > 0 && Object.values(r.descriptions ?? {}).some((d) => d.trim())))),
			// a plan with no price on any of the next 30 nights is not ready to sell
			ask(api.get<{ days: { price: number | null }[] }[]>(`/api/price-grid?from=${session.today}&to=${addDays(session.today, 30)}`).then((g) => g.length > 0 && g.every((r) => r.days.some((d) => d.price !== null))))
		]);
		if (misses === 13) return void (message = errorText(lastError)); // every check failed, so "not done" would mislead
		const what = (done: boolean, text = t('setup.set.yes')) => (done ? text : t('setup.set.none'));
		checked = [
			{ id: 'rooms', href: '/rooms', done: rooms, set: what(rooms, t('setup.set.rooms', { n: roomCount })) },
			{ id: 'prices', href: '/prices/plans', done: types && plans && priced, set: what(types && plans && priced) },
			{ id: 'rules', href: '/setup/rules', done: rules, set: what(rules) },
			{ id: 'policies', href: '/setup/site-content#policies', done: policies, set: what(policies) },
			{ id: 'contact', href: '/setup/guest-details', done: contact, set: what(contact) },
		{ id: 'branding', href: '/setup/branding', done: branding, set: what(branding) },
			{ id: 'content', href: '/setup/site-content#rooms', done: content, set: what(content) },
			{ id: 'staff', href: '/setup/staff', done: staff, set: what(staff) },
			{ id: 'payments', href: '/setup/booking-site', done: payments, set: what(payments) },
			{ id: 'automations', href: '/setup/automations', done: automations, set: what(automations) },
			{ id: 'site', href: '/setup/site-content#photos', done: site, set: what(site) }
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
	// The optional step is not part of the count, so 100% means the hotel can sell.
	const counted = $derived(rows.filter((r) => !steps.find((x) => x.id === 'optional')!.rows.includes(r.id)));
	const done = $derived(counted.filter((r) => r.done).length);
</script>

<svelte:head><title>{t('setup.title')} · {t('app.name')}</title></svelte:head>

<PageHeader title={t('setup.title')} note={t('setup.note')} />
<LoadState loaded={!!checked} {message} what={t('setup.title')} onretry={load} />

{#if checked}
	<p class="progress" id="setup-progress">{t('setup.progress', { done, total: counted.length })}</p>
	<div class="bar" role="progressbar" aria-labelledby="setup-progress" aria-valuemin={0} aria-valuemax={counted.length} aria-valuenow={done}>
		<span style="--share: {counted.length ? done / counted.length : 0}"></span>
	</div>
	{#if done === counted.length}<p role="status" class="muted">{t('setup.allDone')}</p>{/if}
	{#each steps as step (step.id)}
		{@const list = rows.filter((r) => step.rows.includes(r.id))}
		{#if list.length}
			<section class="step">
				<h2>{t(`setup.step.${step.id}`)}</h2>
				<p class="muted">{t('setup.step.progress', { done: list.filter((r) => r.done).length, total: list.length })}</p>
				<ul class="rows">
					{#each list as row (row.id)}
						<li class:done={row.done}>
							<div class="what">
								<button type="button" class="name" onclick={() => ((shown = row), (panelOpen = true))}>{t(`setup.row.${row.id}`)}</button>
								{#if !row.done}<span class="muted">{t(`setup.row.${row.id}.note`)}</span>{/if}
								{#if row.set && (!row.done || row.set !== t('setup.set.yes'))}<span class="muted">{row.set}</span>{/if}
							</div>
							<StatusBadge tone={row.done ? 'success' : 'warning'}>{row.done ? t('setup.done') : t('setup.todo')}</StatusBadge>
							<Button variant={row.done ? 'secondary' : 'primary'} href={row.href}>{row.done ? t('setup.open') : t('setup.start')}</Button>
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
		display: grid;
		grid-template-columns: minmax(0, 1fr) auto auto;
		align-items: center;
		gap: var(--gap-related);
		padding: var(--space-4);
		border: var(--border-width) solid var(--color-border);
		border-radius: var(--radius-card);
		background: var(--color-surface);
	}
	/* a finished row is one compact line: name, badge, Open */
	li.done { padding-block: var(--space-2); }
	.what {
		flex: 1 1 100%;
		display: flex;
		flex-direction: column;
		min-inline-size: 0;
	}
	.muted {
		color: var(--color-text-muted);
		font: var(--font-body);
	}
	@media (width < 640px) {
		/* title and badge, then the words, then the button, each on the full width */
		li:not(.done) {
			grid-template-columns: minmax(0, 1fr) auto;
		}
		li:not(.done) .what {
			display: contents;
		}
		li:not(.done) .name {
			grid-area: 1 / 1;
		}
		li:not(.done) > :global(.badge) {
			grid-area: 1 / 2;
		}
		li:not(.done) .muted,
		li:not(.done) > :global(.button) {
			grid-column: 1 / -1;
		}
	}
</style>
