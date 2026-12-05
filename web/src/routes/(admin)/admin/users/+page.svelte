<script lang="ts">
	import { onMount } from 'svelte';
	import { api, errorText } from '#lib/api.ts';
	import { t } from '#lib/i18n.ts';
	import DataTable from '#lib/ui/DataTable.svelte';
	import StatusBadge from '#lib/ui/StatusBadge.svelte';
	import PageHeader from '#lib/ui/PageHeader.svelte';
	import SearchBox from '#lib/ui/SearchBox.svelte';

	type User = { id: string; email: string; name: string; status: string; lastSignInAt: string | null; organizations: number };
	let users = $state<User[]>([]);
	let error = $state('');
	const columns = [
		{ id: 'email', label: t('admin.email'), value: (u: User) => u.email, priority: 'main' as const },
		{ id: 'name', label: t('admin.name'), value: (u: User) => u.name },
		{ id: 'status', label: t('admin.status'), value: (u: User) => t(u.status === 'active' ? 'admin.active' : 'admin.inactive'), priority: 'status' as const },
		{ id: 'organizations', label: t('admin.organizations'), value: (u: User) => String(u.organizations), align: 'end' as const },
		{ id: 'last', label: t('admin.lastSignIn'), value: (u: User) => (u.lastSignInAt ? u.lastSignInAt.slice(0, 10) : t('admin.never')), priority: 'detail' as const }
	];
	async function load(q = '') {
		try {
			users = await api.get<User[]>(q ? `/api/admin/users?q=${encodeURIComponent(q)}` : '/api/admin/users');
			error = '';
		} catch (e) {
			error = errorText(e);
		}
	}
	onMount(() => load());
</script>

<PageHeader title={t('admin.navUsers')} note={t('admin.usersNote')} />
{#if error}<p class="notice danger" role="alert">{error}</p>{/if}
<SearchBox landmark={t('admin.navUsers')} label={t('admin.search')} onsearch={(v) => load(v.trim())} />
<DataTable labelled label={t('admin.navUsers')} rows={users} {columns} rowKey={(u) => u.id}>
	{#snippet cell(u, c)}
		{#if c.id === 'status'}
			<StatusBadge tone={u.status === 'active' ? 'success' : 'neutral'}>{c.value(u)}</StatusBadge>
		{:else}
			{c.value(u)}
		{/if}
	{/snippet}
</DataTable>
