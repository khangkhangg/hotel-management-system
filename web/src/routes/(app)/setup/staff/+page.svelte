<script lang="ts">
	import { onMount } from 'svelte';
	import { api, errorText } from '#lib/api.ts';
	import { currencySymbol, formatMoney, groupedAmount, liveAmount, parseMoney } from '#lib/booking/money.ts';
	import { drafts } from '#lib/draft.ts';
	import { formatWhen } from '#lib/format.ts';
	import { t } from '#lib/i18n.ts';
	import { roleLabels, type Role } from '#lib/nav.ts';
	import { session } from '#lib/session.svelte.ts';
	import Button from '#lib/ui/Button.svelte';
	import DataTable from '#lib/ui/DataTable.svelte';
	import MoreMenu from '#lib/ui/MoreMenu.svelte';
	import Dialog from '#lib/ui/Dialog.svelte';
	import SidePanel from '#lib/ui/SidePanel.svelte';
	import { toasts } from '#lib/ui/toast.svelte.ts';
	import Field from '#lib/ui/Field.svelte';
	import EmptyState from '#lib/ui/EmptyState.svelte';
	import LoadState from '#lib/ui/LoadState.svelte';
	import PageHeader from '#lib/ui/PageHeader.svelte';
	import Select from '#lib/ui/Select.svelte';
	import StatusBadge from '#lib/ui/StatusBadge.svelte';

	type Row = {
		id: string;
		name: string;
		email: string;
		role: Role;
		propertyId: string | null;
		propertyName: string;
		lastSignInAt: string | null;
		status: 'active' | 'deactivated' | 'invited';
	};

	const tones = { active: 'success', deactivated: 'neutral', invited: 'info' } as const;
	const statusLabels = { active: t('status.active'), deactivated: t('status.deactivated'), invited: t('status.invited') };

	let rows = $state<Row[]>([]);
	let loaded = $state(false);
	let message = $state('');
	let inviteOpen = $state(false);
	let inviteEmail = $state('');
	let inviteRole = $state<string>('front_desk');
	let inviteError = $state('');
	let sending = $state(false);
	let confirming = $state<Row | null>(null);
	let confirmOpen = $state(false);
	let roleRow = $state<Row | null>(null);
	let roleOpen = $state(false);
	let newRole = $state('');

	const isOwner = $derived(session.role === 'owner');
	const roleOptions = $derived((isOwner ? (['owner', 'manager', 'front_desk', 'revenue', 'housekeeping', 'kitchen'] as Role[]) : (['manager', 'front_desk', 'revenue', 'housekeeping', 'kitchen'] as Role[])).map((r) => ({ id: r, label: roleLabels[r] })));
	const you = $derived(session.current?.user.id);

	// Pay is the owner's only: the rate per hour at this property, the one Profit uses
	let rates = $state<Record<string, number>>({});
	let payRow = $state<Row | null>(null);
	let payOpen = $state(false);
	let payText = $state('');
	let payError = $state('');
	const payWords = (r: Row) => (r.status === 'invited' ? '' : rates[r.id] ? t('staff.pay.hourly', { amount: formatMoney(rates[r.id], session.currency) }) : t('staff.pay.none'));
	const payCents = $derived(payText.trim() ? parseMoney(payText, session.currency) : 0);

	const columns = $derived([
		{ id: 'person', label: t('staff.col.person'), value: (r: Row) => r.name || r.email, priority: 'main' as const },
		{ id: 'role', label: t('staff.col.role'), value: (r: Row) => roleLabels[r.role], priority: 'detail' as const },
		{ id: 'property', label: t('staff.col.property'), value: (r: Row) => (r.propertyId ? r.propertyName : t('staff.allProperties')), priority: 'extra' as const },
		{ id: 'last', label: t('staff.col.lastSignIn'), value: (r: Row) => (r.lastSignInAt ? formatWhen(r.lastSignInAt) : t('staff.neverSignedIn')), priority: 'extra' as const },
		{ id: 'status', label: t('staff.col.status'), value: (r: Row) => statusLabels[r.status], priority: 'status' as const },
		...(isOwner ? [{ id: 'pay', label: t('staff.col.pay'), value: payWords, priority: 'detail' as const }] : []),
		{ id: 'actions', label: t('staff.col.actions'), value: () => '', priority: 'detail' as const, align: 'end' as const, hideLabel: true }
	]);

	const load = async () => {
		rows = await api.get<Row[]>('/api/staff');
		if (isOwner) {
			const setup = await api.get<{ payRates: { userId: string; rate: number }[] }>('/api/profit/setup');
			rates = Object.fromEntries(setup.payRates.map((p) => [p.userId, p.rate]));
		}
		loaded = true;
	};

	onMount(() => {
		// If the session ran out while an invite was being typed, put it back.
		const saved = drafts.restore('/setup/staff')['staff-invite'] as { open: boolean; email: string; role: string } | undefined;
		if (saved) ({ open: inviteOpen, email: inviteEmail, role: inviteRole } = saved);
		const stop = drafts.register('staff-invite', () => ({ open: inviteOpen, email: inviteEmail, role: inviteRole }));
		load().catch((e) => (message = errorText(e)));
		return stop;
	});

	async function invite(event: SubmitEvent) {
		event.preventDefault();
		sending = true;
		inviteError = '';
		try {
			await api.post('/api/staff/invites', { email: inviteEmail, role: inviteRole, ...(inviteRole === 'owner' ? {} : { propertyId: session.activeProperty }) });
			toasts.show(t('staff.invited', { email: inviteEmail }));
			inviteOpen = false;
			inviteEmail = '';
			await load();
		} catch (e) {
			inviteError = errorText(e);
		} finally {
			sending = false;
		}
	}

	async function act(row: Row, action: 'deactivate' | 'reactivate' | 'reset-sign-in') {
		message = '';
		try {
			await api.post(`/api/staff/${row.id}/${action}`);
			toasts.show(t(`staff.done.${action}`, { name: row.name }));
			await load();
		} catch (e) {
			message = errorText(e);
		}
	}

	async function revoke(row: Row) {
		message = '';
		try {
			await api.delete(`/api/staff-invites/${row.id}`);
			toasts.show(t('staff.done.revoke', { email: row.email }));
			await load();
		} catch (e) {
			message = errorText(e);
		}
	}

	function askRole(row: Row) {
		roleRow = row;
		newRole = row.role;
		roleOpen = true;
	}

	async function saveRole(event: SubmitEvent) {
		event.preventDefault();
		if (!roleRow) return;
		message = '';
		try {
			await api.patch(`/api/staff/${roleRow.id}`, { role: newRole });
			toasts.show(t('staff.roleChanged', { name: roleRow.name, role: roleLabels[newRole as Role] }));
			roleOpen = false;
			await load();
		} catch (e) {
			message = errorText(e);
		}
	}

	function askPay(row: Row) {
		payRow = row;
		payText = rates[row.id] ? groupedAmount(rates[row.id], session.currency) : '';
		payError = '';
		payOpen = true;
	}

	async function savePay(event: SubmitEvent) {
		event.preventDefault();
		if (!payRow || payCents === null) return;
		try {
			await api.put(`/api/staff/${payRow.id}/pay`, { hourlyPay: payCents });
			toasts.show(t('staff.pay.saved', { name: payRow.name || payRow.email }));
			payOpen = false;
			await load();
		} catch (e) {
			payError = errorText(e);
		}
	}

	let signingOut = $state<Row | null>(null);
	let signOutOpen = $state(false);
	function askSignOut(row: Row) {
		signingOut = row;
		signOutOpen = true;
	}

	// Four plain buttons in a row made the phone card uneven, so the actions sit in one menu.
	function rowActions(row: Row) {
		const items: { label: string; onclick: () => void; danger?: boolean }[] = [];
		if (isOwner && row.status === 'active') items.push({ label: t('staff.pay.set'), onclick: () => askPay(row) });
		if (row.status === 'invited') items.push({ label: t('staff.revoke'), onclick: () => revoke(row) });
		else if (row.id !== you && (isOwner || row.role !== 'owner')) {
			if (row.status === 'active') {
				if (row.role !== 'owner') items.push({ label: t('staff.changeRole'), onclick: () => askRole(row) });
				items.push({ label: t('staff.resetSignIn'), onclick: () => askSignOut(row) }, { label: t('staff.deactivate'), onclick: () => askDeactivate(row), danger: true });
			} else items.push({ label: t('staff.reactivate'), onclick: () => act(row, 'reactivate') });
		}
		return items;
	}

	function askDeactivate(row: Row) {
		confirming = row;
		confirmOpen = true;
	}
</script>

<svelte:head><title>{t('staff.title')} · {t('app.name')}</title></svelte:head>

<PageHeader title={t('staff.title')} note={t('staff.note', { where: session.propertyName })}>
	{#snippet primary()}
		<Button icon="plus" onclick={() => (inviteOpen = true)}>{t('staff.invite')}</Button>
	{/snippet}
</PageHeader>

<LoadState {loaded} {message} what={t('staff.title')} onretry={() => { message = ''; load().catch((e) => (message = errorText(e))); }} />

{#if loaded}
	<div id="staff-list">
	<DataTable label={t('staff.title')} rows={rows} {columns} rowKey={(r) => r.id + r.status}>
		{#snippet cell(row, column)}
			{#if column.id === 'person'}
				<strong>{row.name || row.email}</strong>
				{#if row.name}<span class="email">{row.email}</span>{/if}
			{:else if column.id === 'status'}
				<StatusBadge tone={tones[row.status]}>{statusLabels[row.status]}</StatusBadge>
			{:else if column.id === 'actions'}
					<MoreMenu label={t('staff.col.actions')} items={rowActions(row)} />
				{:else}
					{#if column.id === 'pay'}<span class="pay" class:unset={!rates[row.id]}>{column.value(row)}</span>{:else}{column.value(row)}{/if}
			{/if}
		{/snippet}
		{#snippet empty()}
			<EmptyState title={t('staff.emptyTitle')} text={t('staff.empty')}>
				{#snippet action()}<Button onclick={() => (inviteOpen = true)}>{t('staff.invite')}</Button>{/snippet}
			</EmptyState>
		{/snippet}
	</DataTable>
	</div>
{/if}

<SidePanel title={t('staff.invite')} bind:open={inviteOpen}>
	<form id="invite-form" class="stack" onsubmit={invite}>
		{#if inviteError}<p class="notice danger" role="alert">{inviteError}</p>{/if}
		<Field label={t('signIn.email')} type="email" autocomplete="off" bind:value={inviteEmail} />
		<Select label={t('staff.col.role')} options={roleOptions} bind:value={inviteRole} />
		{#if inviteRole !== 'owner'}<p class="muted">{t('staff.inviteWhere', { where: session.propertyName })}</p>{/if}
	</form>
	{#snippet actions()}
		<Button variant="quiet" onclick={() => (inviteOpen = false)}>{t('common.cancel')}</Button>
		<Button type="submit" disabled={sending} form="invite-form">{t('staff.sendInvite')}</Button>
	{/snippet}
</SidePanel>

<SidePanel title={t('staff.changeRole')} bind:open={roleOpen}>
	<form id="role-form" class="stack" onsubmit={saveRole}>
		<Select label={t('staff.col.role')} options={roleOptions} bind:value={newRole} />
	</form>
	{#snippet actions()}
		<Button variant="quiet" onclick={() => (roleOpen = false)}>{t('common.cancel')}</Button>
		<Button type="submit" form="role-form">{t('staff.saveRole')}</Button>
	{/snippet}
</SidePanel>

<SidePanel title={t('staff.pay.title', { name: payRow?.name || payRow?.email || '' })} bind:open={payOpen}>
	<form id="pay-form" class="stack" onsubmit={savePay}>
		{#if payError}<p class="notice danger" role="alert">{payError}</p>{/if}
		<Field label={t('staff.pay.field')} inputmode="decimal" unit={currencySymbol(session.currency)} format={(v) => liveAmount(v, session.currency)} bind:value={payText} error={payCents === null ? t('staff.pay.bad') : ''} />
		<p class="muted">{t('staff.pay.note')}</p>
	</form>
	{#snippet actions()}
		<Button variant="quiet" onclick={() => (payOpen = false)}>{t('common.cancel')}</Button>
		<Button type="submit" form="pay-form" disabled={payCents === null}>{t('staff.pay.save')}</Button>
	{/snippet}
</SidePanel>

<Dialog title={t('staff.signOut.title', { name: signingOut?.name || signingOut?.email || '' })} bind:open={signOutOpen}>
	<p class="muted">{t('staff.signOut.help')}</p>
	{#snippet actions()}
		<Button variant="quiet" onclick={() => (signOutOpen = false)}>{t('staff.signOut.keep')}</Button>
		<Button
			onclick={() => {
				signOutOpen = false;
				if (signingOut) act(signingOut, 'reset-sign-in');
			}}>{t('staff.signOut.confirm', { name: signingOut?.name || signingOut?.email || '' })}</Button
		>
	{/snippet}
</Dialog>

<Dialog title={t('staff.deactivate.title', { name: confirming?.name ?? '' })} bind:open={confirmOpen}>
	<p class="muted">{t('staff.deactivate.help')}</p>
	{#snippet actions()}
		<Button variant="quiet" onclick={() => (confirmOpen = false)}>{t('common.cancel')}</Button>
		<Button
			onclick={() => {
				confirmOpen = false;
				if (confirming) act(confirming, 'deactivate');
			}}>{t('staff.deactivate')}</Button
		>
	{/snippet}
</Dialog>

<style>
	.email {
		display: block;
		font: var(--font-caption);
		color: var(--color-text-muted);
	}
	.muted {
		margin: 0;
		color: var(--color-text-muted);
	}
	/* a phone card is two lines: name and status, then role and pay, with the menu at the end */
	@media (width < 640px) {
		#staff-list :global(tbody tr) {
			grid-template-columns: auto minmax(0, 1fr) auto auto;
			column-gap: var(--gap-related);
		}
		#staff-list :global(td[data-priority='main']) {
			grid-area: 1 / 1 / 2 / 3;
		}
		#staff-list :global(td[data-priority='status']) {
			grid-area: 1 / 3;
		}
		#staff-list :global(td[data-action]) {
			grid-area: 1 / 4 / 3 / 5;
			padding: 0;
		}
		#staff-list :global(td:nth-child(2)) {
			grid-area: 2 / 1;
		}
		#staff-list :global(td:has(.pay)) {
			grid-area: 2 / 2 / 3 / 4;
		}
		#staff-list :global(td:has(.unset)),
		#staff-list .email {
			display: none;
		}
	}
</style>
