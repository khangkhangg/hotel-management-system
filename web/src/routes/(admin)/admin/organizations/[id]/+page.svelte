<script lang="ts">
	import { onMount } from 'svelte';
	import { page } from '$app/state';
	import { api, errorText } from '#lib/api.ts';
	import { t } from '#lib/i18n.ts';
	import { roleName } from '#lib/nav.ts';
	import Button from '#lib/ui/Button.svelte';
	import Checkbox from '#lib/ui/Checkbox.svelte';
	import Dialog from '#lib/ui/Dialog.svelte';
	import StatusBadge from '#lib/ui/StatusBadge.svelte';
	import DataTable from '#lib/ui/DataTable.svelte';
	import Field from '#lib/ui/Field.svelte';
	import PageHeader from '#lib/ui/PageHeader.svelte';
	import Section from '#lib/ui/Section.svelte';

	type Property = { id: string; name: string; slug: string; timeZone: string; currency: string };
	type Member = { userId: string; email: string; name: string; role: string; status: string; propertyId: string | null };
	type Org = { id: string; name: string; plan: string; active: boolean; properties: Property[]; members: Member[] };
	const path = `/api/admin/organizations/${page.params.id}`;
	let org = $state<Org | null>(null);
	let name = $state('');
	let plan = $state('');
	let active = $state(true);
	let ownerEmail = $state('');
	let removing = $state<Member | null>(null);
	let error = $state('');
	let saved = $state(false);

	function show(o: Org) {
		org = o;
		({ name, plan, active } = o);
	}
	onMount(async () => {
		try {
			show(await api.get<Org>(path));
		} catch (e) {
			error = errorText(e);
		}
	});
	// Each change answers with the organization as it is now, or says why it was refused.
	async function change(call: () => Promise<Org>, done = false) {
		error = '';
		saved = false;
		try {
			show(await call());
			saved = done;
		} catch (e) {
			error = errorText(e);
		}
	}
	const isOwner = (m: Member) => m.role === 'owner' && m.status === 'active' && m.propertyId === null;
	const propertyColumns = [
		{ id: 'name', label: t('admin.name'), value: (p: Property) => p.name, priority: 'main' as const },
		{ id: 'tz', label: t('admin.timeZone'), value: (p: Property) => p.timeZone, priority: 'detail' as const },
		{ id: 'currency', label: t('admin.currency'), value: (p: Property) => p.currency }
	];
	const memberColumns = [
		{ id: 'email', label: t('admin.email'), value: (m: Member) => m.email, priority: 'main' as const },
		{ id: 'role', label: t('admin.role'), value: (m: Member) => roleName(m.role) },
		{ id: 'status', label: t('admin.status'), value: (m: Member) => t(m.status === 'active' ? 'admin.active' : 'admin.inactive'), priority: 'status' as const },
		{ id: 'actions', label: t('admin.actions'), value: () => '', hideLabel: true, align: 'end' as const }
	];
</script>

{#if org}
	<PageHeader title={org.name} />
	<p class="banner" role="status">{t('admin.banner', { name: org.name })}</p>
	{#if error}<p class="notice danger" role="alert">{error}</p>{/if}

	<Section title={t('admin.orgSettings')} note={t('admin.orgSettingsNote')}>
		<form class="stack" onsubmit={(e) => { e.preventDefault(); void change(() => api.patch<Org>(path, { name, plan, active }), true); }}>
			<Field label={t('admin.name')} bind:value={name} />
			<Field label={t('admin.plan')} bind:value={plan} />
			<Checkbox label={t('admin.isActive')} bind:checked={active} />
			<div class="row"><Button type="submit">{t('admin.saveOrg')}</Button>{#if saved}<span role="status">{t('admin.saved')}</span>{/if}</div>
		</form>
	</Section>

	<Section title={t('admin.properties')} note={t('admin.propertiesNote')}>
		<DataTable labelled label={t('admin.properties')} rows={org.properties} columns={propertyColumns} rowKey={(p) => p.id} />
	</Section>

	<Section title={t('admin.owners')} note={t('admin.ownersNote')}>
		<DataTable labelled label={t('admin.owners')} rows={org.members} columns={memberColumns} rowKey={(m) => m.userId + m.propertyId}>
			{#snippet cell(m, c)}
				{#if c.id === 'actions'}
					{#if isOwner(m)}
						<Button variant="quiet" icon="minus" iconOnly onclick={() => (removing = m)}>{t('admin.removeOwner', { email: m.email })}</Button>
					{/if}
				{:else if c.id === 'status'}
					<StatusBadge tone={m.status === 'active' ? 'success' : 'neutral'}>{c.value(m)}</StatusBadge>
				{:else}
					{c.value(m)}
				{/if}
			{/snippet}
		</DataTable>
		<form class="row" onsubmit={(e) => { e.preventDefault(); void change(() => api.post<Org>(`${path}/owners`, { email: ownerEmail })).then(() => (ownerEmail = '')); }}>
			<Field label={t('admin.ownerEmail')} type="email" bind:value={ownerEmail} />
			<Button type="submit" variant="secondary">{t('admin.addOwner')}</Button>
		</form>
	</Section>
{:else if error}
	<p class="notice danger" role="alert">{error}</p>
{/if}

<Dialog title={t('admin.removeAsk', { email: removing?.email ?? '' })} open={!!removing} onclose={() => (removing = null)} closeLabel={t('common.close')}>
	<p>{removing?.email}</p>
	{#snippet actions()}
		<Button variant="quiet" onclick={() => (removing = null)}>{t('admin.keep')}</Button>
		<Button onclick={() => { const m = removing!; removing = null; void change(() => api.delete<Org>(`${path}/owners/${m.userId}`)); }}>{t('admin.removeNow')}</Button>
	{/snippet}
</Dialog>

<style>
	.banner {
		margin: 0;
		padding: var(--gap-related) var(--gap-group);
		border: var(--border-width) solid var(--color-border);
		border-radius: var(--radius-control);
		background: var(--color-surface-sunken);
		font: var(--font-body-strong);
		color: var(--color-text);
	}
	.row {
		display: flex;
		flex-wrap: wrap;
		align-items: end;
		gap: var(--gap-group);
	}
</style>
