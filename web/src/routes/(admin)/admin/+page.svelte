<script lang="ts">
	import { onMount } from 'svelte';
	import { goto } from '$app/navigation';
	import { api, errorText } from '#lib/api.ts';
	import { t } from '#lib/i18n.ts';
	import DataTable from '#lib/ui/DataTable.svelte';
	import PageHeader from '#lib/ui/PageHeader.svelte';
	import SearchBox from '#lib/ui/SearchBox.svelte';
	import StatusBadge from '#lib/ui/StatusBadge.svelte';

	type Org = { id: string; name: string; plan: string; active: boolean; createdAt: string; properties: unknown[] };
	let orgs = $state<Org[]>([]);
	let q = $state('');
	let error = $state('');
	const shown = $derived(orgs.filter((o) => o.name.toLowerCase().includes(q.trim().toLowerCase())));
	const columns = [
		{ id: 'name', label: t('admin.name'), value: (o: Org) => o.name, priority: 'main' as const },
		{ id: 'status', label: t('admin.status'), value: (o: Org) => t(o.active ? 'admin.active' : 'admin.inactive'), priority: 'status' as const },
		{ id: 'plan', label: t('admin.plan'), value: (o: Org) => o.plan },
		{ id: 'properties', label: t('admin.properties'), value: (o: Org) => String(o.properties.length), align: 'end' as const },
		{ id: 'created', label: t('admin.created'), value: (o: Org) => o.createdAt.slice(0, 10), priority: 'detail' as const }
	];
	onMount(async () => {
		try {
			orgs = await api.get<Org[]>('/api/admin/organizations');
		} catch (e) {
			error = errorText(e);
		}
	});
</script>

<PageHeader title={t('admin.navOrganizations')} note={t('admin.orgsNote')} />
{#if error}<p class="notice danger" role="alert">{error}</p>{/if}
<SearchBox landmark={t('admin.navOrganizations')} label={t('admin.search')} onsearch={(v) => (q = v)} />
<DataTable labelled label={t('admin.navOrganizations')} rows={shown} {columns} rowKey={(o) => o.id} onopen={(o) => goto(`/admin/organizations/${o.id}`)}>
	{#snippet empty()}{t('admin.emptyOrgs')}{/snippet}
	{#snippet cell(o, c)}
		{#if c.id === 'status'}
			<StatusBadge tone={o.active ? 'success' : 'neutral'}>{c.value(o)}</StatusBadge>
		{:else}
			{c.value(o)}
		{/if}
	{/snippet}
</DataTable>
