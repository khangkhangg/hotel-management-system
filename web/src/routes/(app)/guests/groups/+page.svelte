<script lang="ts">
	import { api, errorText } from '#lib/api.ts';
	import { formatDay } from '#lib/booking/dates.ts';
	import { formatMoney } from '#lib/booking/money.ts';
	import { t } from '#lib/i18n.ts';
	import { session } from '#lib/session.svelte.ts';
	import Button from '#lib/ui/Button.svelte';
	import DataTable from '#lib/ui/DataTable.svelte';
	import Dialog from '#lib/ui/Dialog.svelte';
	import EmptyState from '#lib/ui/EmptyState.svelte';
	import Field from '#lib/ui/Field.svelte';
	import LoadState from '#lib/ui/LoadState.svelte';
	import PageHeader from '#lib/ui/PageHeader.svelte';
	import PanelSection from '#lib/ui/PanelSection.svelte';
	import SidePanel from '#lib/ui/SidePanel.svelte';
	import StatusBadge from '#lib/ui/StatusBadge.svelte';
	import Select from '#lib/ui/Select.svelte';

	type Group = { id: string; name: string; arrival: string; departure: string; rooms: number; status: string; releaseOn: string; linked: number; roomsTaken: number; held: number };
	type Detail = {
		group: Group;
		stays: { code: string; guest: string; status: string; total: number; currency: string }[];
		revenue: { total: number; currency: string };
		contact?: { name: string; email: string };
	};

	let groups = $state<Group[]>([]);
	let loaded = $state(false);
	let message = $state('');
	let detail = $state<Detail | null>(null);
	let open = $state(false);
	let creating = $state(false);
	let releasing = $state(false);
	let code = $state('');
	let form = $state({ name: '', contactName: '', contactEmail: '', arrival: session.today, departure: '', rooms: '5', releaseOn: '', roomTypeId: '' });
	let types = $state<{ id: string; name: string }[]>([]);
	api.get<{ id: string; name: string }[]>('/api/room-types').then((r) => (types = r), () => {});
	let error = $state('');

	async function load() {
		message = '';
		try {
			groups = await api.get<Group[]>('/api/group-bookings');
			loaded = true;
		} catch (e) {
			message = errorText(e);
		}
	}

	async function show(id: string) {
		try {
			detail = await api.get<Detail>(`/api/group-bookings/${id}`);
			open = true;
		} catch (e) {
			message = errorText(e);
		}
	}

	async function create() {
		error = '';
		try {
			const made = await api.post<{ id: string }>('/api/group-bookings', { ...form, rooms: Number(form.rooms) });
			creating = false;
			await load();
			await show(made.id);
		} catch (e) {
			error = errorText(e);
		}
	}

	async function link() {
		if (!detail) return;
		error = '';
		try {
			await api.post(`/api/group-bookings/${detail.group.id}/link`, { code });
			code = '';
			await show(detail.group.id);
			await load();
		} catch (e) {
			error = errorText(e);
		}
	}

	let rooming = $state<{ linked: number; errors: { line: number; code: string; reason: string }[] } | null>(null);

	async function upload(e: Event) {
		const input = e.currentTarget as HTMLInputElement;
		const file = input.files?.[0];
		if (!detail || !file) return;
		error = '';
		try {
			rooming = await api.post(`/api/group-bookings/${detail.group.id}/rooming-list`, new Blob([await file.text()], { type: 'text/csv' }));
			await show(detail.group.id);
			await load();
		} catch (e) {
			error = errorText(e);
		}
		input.value = '';
	}

	async function release() {
		if (!detail) return;
		try {
			await api.post(`/api/group-bookings/${detail.group.id}/release`, {});
			releasing = false;
			await show(detail.group.id);
			await load();
		} catch (e) {
			message = errorText(e);
		}
	}

	$effect(() => {
		load();
	});

	const canEdit = $derived(['front_desk', 'manager', 'owner'].includes(session.effectiveRole ?? ''));
	const columns = [
		{ id: 'name', label: t('groups.name'), value: (g: Group) => g.name, priority: 'main' as const },
		{ id: 'dates', label: t('groups.dates'), value: (g: Group) => `${formatDay(g.arrival)} to ${formatDay(g.departure)}`, priority: 'detail' as const },
		{ id: 'rooms', label: t('groups.rooms'), value: (g: Group) => t('groups.roomsOf', { taken: g.roomsTaken, rooms: g.rooms }), priority: 'status' as const }
	];
</script>

<svelte:head><title>{t('groups.title')} · {t('app.name')}</title></svelte:head>

<PageHeader title={t('groups.title')} note={t('groups.note')}>
	{#snippet secondary()}<Button variant="secondary" href="/guests">{t('guests.title')}</Button>{/snippet}
	{#snippet primary()}{#if canEdit}<Button onclick={() => { error = ''; creating = true; }}>{t('groups.new')}</Button>{/if}{/snippet}
</PageHeader>
<LoadState {loaded} {message} what={t('groups.title')} onretry={load} />
{#if loaded}
	<DataTable label={t('groups.title')} rows={groups} {columns} rowKey={(g) => g.id} onopen={(g) => show(g.id)}>
		{#snippet empty()}
			<EmptyState title={t('groups.empty')} text={t('groups.emptyText')}>
				{#snippet action()}{#if canEdit}<Button onclick={() => (creating = true)}>{t('groups.new')}</Button>{/if}{/snippet}
			</EmptyState>
		{/snippet}
	</DataTable>
{/if}

<SidePanel title={detail?.group.name ?? t('groups.title')} bind:open>
	{#if detail}
		<PanelSection title={t('groups.details')}>
			<p>{formatDay(detail.group.arrival)} to {formatDay(detail.group.departure)}</p>
			<p>{t('groups.roomsOf', { taken: detail.group.roomsTaken, rooms: detail.group.rooms })}</p>
			{#if detail.group.held}<p>{t('groups.held', { n: detail.group.held })}</p>{/if}
			<StatusBadge tone={detail.group.status === 'open' ? 'info' : 'neutral'}>{t(`groups.status.${detail.group.status}`)}</StatusBadge>
			{#if detail.group.releaseOn}<p class="muted">{t('groups.releaseOn', { date: formatDay(detail.group.releaseOn) })}</p>{/if}
			{#if detail.contact}<p class="muted">{detail.contact.name} {detail.contact.email}</p>{/if}
		</PanelSection>
		<PanelSection title={t('groups.revenue')}>
			<p>{formatMoney(detail.revenue.total, detail.revenue.currency)}</p>
		</PanelSection>
		<PanelSection title={t('groups.stays')}>
			{#if detail.stays.length === 0}
				<p class="muted">{t('groups.noStays')}</p>
			{:else}
				<ul class="stays">
					{#each detail.stays as s (s.code)}
						<li><a href="/calendar?reservation={s.code}">{s.code}</a> <span>{s.guest}</span> <span class="muted">{formatMoney(s.total, s.currency)}</span></li>
					{/each}
				</ul>
			{/if}
			{#if canEdit && detail.group.status === 'open'}
				<Field label={t('groups.linkCode')} bind:value={code} error={error || undefined} />
				<Button variant="secondary" disabled={!code.trim()} onclick={link}>{t('groups.link')}</Button>
				<label class="upload">{t('groups.rooming')}<input type="file" accept=".csv,.txt,text/csv,text/plain" onchange={upload} /></label>
				<p class="muted">{t('groups.roomingNote')}</p>
				{#if rooming}
					<p>{t('groups.roomingDone', { count: rooming.linked })}</p>
					<ul class="stays">
						{#each rooming.errors as r (r.line)}<li>{t('groups.roomingLine', { line: r.line, code: r.code, reason: t(`groups.roomingReason.${r.reason}`) })}</li>{/each}
					</ul>
				{/if}
			{/if}
		</PanelSection>
	{/if}
	{#snippet actions()}
		{#if canEdit && detail?.group.status === 'open'}<Button variant="secondary" onclick={() => (releasing = true)}>{t('groups.release')}</Button>{/if}
	{/snippet}
</SidePanel>

<SidePanel title={t('groups.new')} bind:open={creating}>
	<Field label={t('groups.name')} bind:value={form.name} />
	<Field label={t('groups.contactName')} bind:value={form.contactName} />
	<Field label={t('groups.contactEmail')} type="email" bind:value={form.contactEmail} />
	<Field label={t('groups.arrival')} type="date" bind:value={form.arrival} />
	<Field label={t('groups.departure')} type="date" bind:value={form.departure} />
	<Field label={t('groups.roomsBlocked')} type="number" bind:value={form.rooms} />
		<Select label={t('groups.holdType')} options={[{ id: '', label: t('groups.holdNone') }, ...types.map((x) => ({ id: x.id, label: x.name }))]} bind:value={form.roomTypeId} />
	<Field label={t('groups.releaseDate')} type="date" bind:value={form.releaseOn} error={error || undefined} />
	{#snippet actions()}
		<Button disabled={!form.name.trim() || !form.departure} onclick={create}>{t('groups.save')}</Button>
	{/snippet}
</SidePanel>

<Dialog title={t('groups.releaseTitle', { name: detail?.group.name ?? '' })} bind:open={releasing}>
	<p>{t('groups.releaseBody')}</p>
	{#snippet actions()}
		<Button variant="secondary" onclick={() => (releasing = false)}>{t('groups.keep')}</Button>
		<Button onclick={release}>{t('groups.release')}</Button>
	{/snippet}
</Dialog>

<style>
	p {
		margin: 0;
	}
	.stays {
		list-style: none;
		margin: 0;
		padding: 0;
		display: flex;
		flex-direction: column;
		gap: var(--space-2);
	}
	.stays li {
		display: flex;
		flex-wrap: wrap;
		gap: var(--gap-related);
		font: var(--font-body);
	}
	.stays a {
		color: var(--color-action-ink);
		font: var(--font-body-strong);
	}
	.upload {
		display: flex;
		flex-direction: column;
		gap: var(--space-2);
		font: var(--font-body);
	}
	.muted {
		color: var(--color-text-muted);
	}
</style>
