<script lang="ts">
	import { untrack } from 'svelte';
	import { page } from '$app/state';
	import { api, errorText } from '#lib/api.ts';
	import { addDays, formatDay } from '#lib/booking/dates.ts';
	import { formatMoney } from '#lib/booking/money.ts';
	import { t } from '#lib/i18n.ts';
	import { session } from '#lib/session.svelte.ts';
	import Button from '#lib/ui/Button.svelte';
	import DataTable from '#lib/ui/DataTable.svelte';
	import Dialog from '#lib/ui/Dialog.svelte';
	import EmptyState from '#lib/ui/EmptyState.svelte';
	import FileButton from '#lib/ui/FileButton.svelte';
	import Field from '#lib/ui/Field.svelte';
	import MoreMenu from '#lib/ui/MoreMenu.svelte';
	import LoadState from '#lib/ui/LoadState.svelte';
	import PageHeader from '#lib/ui/PageHeader.svelte';
	import PanelSection from '#lib/ui/PanelSection.svelte';
	import SidePanel from '#lib/ui/SidePanel.svelte';
	import StatusBadge from '#lib/ui/StatusBadge.svelte';
	import Select from '#lib/ui/Select.svelte';

	type Group = { id: string; name: string; arrival: string; departure: string; rooms: number; status: string; releaseOn: string; roomTypeId?: string; linked: number; roomsTaken: number; held: number };
	type Detail = {
		group: Group;
		stays: { code: string; guest: string; status: string; total: number; currency: string }[];
		revenue: { rooms: number; extras: number; total: number; currency: string };
		contact?: { name: string; email: string };
	};

	let groups = $state<Group[]>([]);
	let loaded = $state(false);
	let message = $state('');
	let detail = $state<Detail | null>(null);
	let open = $state(false);
	let creating = $state(false);
	let releasing = $state(false);
	let editing = $state(false);
	let deleting = $state(false);
	let edit = $state({ name: '', contactName: '', contactEmail: '' });
	let code = $state('');
	let form = $state({ name: '', contactName: '', contactEmail: '', arrival: session.today, departure: '', rooms: '5', releaseOn: '', roomTypeId: '' });
	let types = $state<{ id: string; name: string }[]>([]);
	api.get<{ id: string; name: string }[]>('/api/room-types').then((r) => (types = r), () => {});
	let error = $state('');
	let linkError = $state('');
	let actionError = $state('');
	let fieldErrors = $state<Record<string, string>>({});
	// Typing in the form clears the errors, so a fixed field does not keep its red line.
	$effect(() => {
		JSON.stringify(form);
		untrack(() => (fieldErrors = {}));
	});
	let removeCode = $state('');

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

	function openNew() {
		error = '';
		fieldErrors = {};
		form = { ...form, arrival: session.today, departure: addDays(session.today, 1) };
		creating = true;
	}

	async function create() {
		error = '';
		fieldErrors = {};
		const rooms = Number(form.rooms);
		if (!form.name.trim()) fieldErrors.name = t('groups.errName');
		if (form.contactEmail.trim() && !/^\S+@\S+\.\S+$/.test(form.contactEmail.trim())) fieldErrors.contactEmail = t('groups.errEmail');
		if (!form.arrival) fieldErrors.arrival = t('groups.errArrival');
		if (!form.departure || form.departure <= form.arrival) fieldErrors.departure = t('groups.errDates');
		if (form.releaseOn && form.releaseOn < session.today) fieldErrors.releaseOn = t('groups.errReleasePast');
		if (!Number.isInteger(rooms) || rooms < 1 || rooms > 500) fieldErrors.rooms = t('groups.errRooms');
		if (Object.keys(fieldErrors).length) return;
		try {
			const made = await api.post<{ id: string }>('/api/group-bookings', { ...form, rooms });
			creating = false;
			await load();
			await show(made.id);
		} catch (e) {
			error = errorText(e);
		}
	}

	async function link() {
		if (!detail) return;
		linkError = '';
		try {
			await api.post(`/api/group-bookings/${detail.group.id}/link`, { code });
			code = '';
			await show(detail.group.id);
			await load();
		} catch (e) {
			linkError = errorText(e);
		}
	}

	async function removeStay() {
		if (!detail) return;
		const id = detail.group.id;
		try {
			await api.delete(`/api/group-bookings/${id}/link/${encodeURIComponent(removeCode)}`);
			removeCode = '';
			await show(id);
			await load();
		} catch (e) {
			removeCode = '';
			linkError = errorText(e);
		}
	}

	let rooming = $state<{ linked: number; errors: { line: number; code: string; reason: string }[] } | null>(null);

	async function upload(file: File) {
		if (!detail) return;
		actionError = '';
		try {
			rooming = await api.post(`/api/group-bookings/${detail.group.id}/rooming-list`, new Blob([await file.text()], { type: 'text/csv' }));
			await show(detail.group.id);
			await load();
		} catch (e) {
			actionError = errorText(e);
		}
	}

	function openEdit() {
		if (!detail) return;
		edit = { name: detail.group.name, contactName: detail.contact?.name ?? '', contactEmail: detail.contact?.email ?? '' };
		editing = true;
	}
	async function saveEdit() {
		if (!detail) return;
		try {
			await api.put(`/api/group-bookings/${detail.group.id}`, edit);
			editing = false;
			await show(detail.group.id);
			await load();
		} catch (e) {
			actionError = errorText(e);
		}
	}
	async function removeGroup() {
		if (!detail) return;
		try {
			await api.delete(`/api/group-bookings/${detail.group.id}`);
			deleting = false;
			open = false;
			await load();
		} catch (e) {
			deleting = false;
			actionError = errorText(e);
		}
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

	// The calendar's Held groups opens a group with ?open=<id>.
	$effect(() => {
		load().then(() => {
			const id = page.url.searchParams.get('open');
			if (id) untrack(() => show(id));
		});
	});

	const canEdit = $derived(['front_desk', 'manager', 'owner'].includes(session.effectiveRole ?? ''));
	const columns = [
		{ id: 'name', label: t('groups.name'), value: (g: Group) => g.name, priority: 'main' as const },
		{ id: 'dates', label: t('groups.dates'), value: (g: Group) => t('common.dayRange', { from: formatDay(g.arrival), to: formatDay(g.departure) }), priority: 'detail' as const },
		{ id: 'rooms', label: t('groups.rooms'), value: (g: Group) => t('groups.roomsOf', { taken: g.roomsTaken, rooms: g.rooms }), priority: 'status' as const },
		{ id: 'state', label: t('groups.state'), value: (g: Group) => t(`groups.status.${g.status}`), priority: 'detail' as const }
	];
</script>

<svelte:head><title>{t('groups.title')} · {t('app.name')}</title></svelte:head>

<PageHeader title={t('groups.title')} note={t('groups.note')}>
	{#snippet secondary()}<Button variant="secondary" href="/guests">{t('guests.title')}</Button>{/snippet}
	{#snippet primary()}{#if canEdit && groups.length}<Button onclick={openNew}>{t('groups.new')}</Button>{/if}{/snippet}
</PageHeader>
<LoadState {loaded} {message} what={t('groups.title')} onretry={load} />
{#if loaded}
	<DataTable labelled label={t('groups.title')} rows={groups} {columns} rowKey={(g) => g.id} onopen={(g) => show(g.id)}>
		{#snippet empty()}
			<EmptyState title={t('groups.empty')} text={t('groups.emptyText')}>
				{#snippet action()}{#if canEdit}<Button onclick={openNew}>{t('groups.new')}</Button>{/if}{/snippet}
			</EmptyState>
		{/snippet}
	</DataTable>
{/if}

<SidePanel title={detail?.group.name ?? t('groups.title')} bind:open>
	{#if detail}
		<PanelSection title={t('groups.details')}>
			<p>{t('common.dayRange', { from: formatDay(detail.group.arrival), to: formatDay(detail.group.departure) })}</p>
			<p><span class="muted">{t('groups.rooms')}:</span> {t('groups.roomsOf', { taken: detail.group.roomsTaken, rooms: detail.group.rooms })}</p>
			{#if detail.group.held}<p>{t('groups.held', { n: detail.group.held })}</p>{/if}
			<span class="badge"><StatusBadge tone={detail.group.status === 'open' ? 'info' : 'neutral'}>{t(`groups.status.${detail.group.status}`)}</StatusBadge></span>
			{#if detail.group.releaseOn}<p class="muted">{t(detail.group.status === 'released' ? 'groups.releasedOn' : 'groups.releaseOn', { date: formatDay(detail.group.releaseOn) })}</p>{/if}
			{#if detail.contact}<p class="muted">{detail.contact.name} {detail.contact.email}</p>{/if}
		</PanelSection>
		<PanelSection title={t('groups.revenue')}>
			<dl class="revenue">
				<dt>{t('groups.revenue.rooms')}</dt><dd>{formatMoney(detail.revenue.rooms, detail.revenue.currency)}</dd>
				<dt>{t('groups.revenue.extras')}</dt><dd>{formatMoney(detail.revenue.extras, detail.revenue.currency)}</dd>
				<dt>{t('groups.revenue.total')}</dt><dd><strong>{formatMoney(detail.revenue.total, detail.revenue.currency)}</strong></dd>
			</dl>
		</PanelSection>
		<PanelSection title={t('groups.stays')}>
			{#if detail.stays.length === 0}
				<p class="muted">{t('groups.noStays')}</p>
			{:else}
				<ul class="stays">
					{#each detail.stays as s (s.code)}
						<li><a href="/calendar?reservation={s.code}">{s.code}</a> <span>{s.guest}</span> <span class="muted">{formatMoney(s.total, s.currency)}</span>{#if canEdit && detail.group.status === 'open'} <Button variant="quiet" onclick={() => (removeCode = s.code)}><span aria-hidden="true">{t('groups.remove')}</span><span class="visually-hidden">{t('groups.removeBooking', { code: s.code })}</span></Button>{/if}</li>
					{/each}
				</ul>
			{/if}
			{#if canEdit && detail.group.status === 'open'}
				<Field label={t('groups.linkCode')} bind:value={code} error={linkError || undefined} />
				<Button variant="secondary" disabled={!code.trim()} onclick={link}>{t('groups.link')}</Button>
				<div class="upload"><FileButton label={t('groups.rooming')} accept=".csv,.txt,text/csv,text/plain" onfile={upload} /></div>
				<p class="muted">{t('groups.roomingNote')}</p>
				{#if actionError}<p class="error" role="alert">{actionError}</p>{/if}
				{#if rooming}
					<p>{t('groups.roomingDone', { count: rooming.linked })}</p>
					<ul class="stays">
						{#each rooming.errors as r (r.line)}<li>{t('groups.roomingLine', { line: r.line, code: r.code, reason: t(`groups.roomingReason.${r.reason}`) })}</li>{/each}
					</ul>
				{/if}
			{/if}
		</PanelSection>
		{#if canEdit && detail}
			<div class="manage">
				<Button variant="secondary" onclick={openEdit}>{t('groups.edit')}</Button>
				{#if detail.stays.length === 0}<Button variant="danger" onclick={() => (deleting = true)}>{t('groups.delete')}</Button>{/if}
			</div>
		{/if}
		{/if}
	{#snippet actions()}
<<<<<<< HEAD
		{#if canEdit && detail?.group.status === 'open'}<Button href={`/bookings/new?from=${detail.group.arrival}&to=${detail.group.departure}&group=${detail.group.id}`}>{t('groups.bookRoom')}</Button>{/if}
		{#if canEdit && detail}<MoreMenu label={t('panel.more')} items={[{ label: t('groups.edit'), onclick: openEdit }, ...(detail.group.status === 'open' ? [{ label: t('groups.release'), onclick: () => (releasing = true) }] : [])]} />{/if}
		{#if canEdit && detail && detail.stays.length === 0}<Button variant="danger" onclick={() => (deleting = true)}>{t('groups.delete')}</Button>{/if}
=======
		{#if canEdit && detail?.group.status === 'open'}<Button variant="secondary" onclick={() => (releasing = true)}>{t('groups.release')}</Button>{/if}
		{#if canEdit && detail?.group.status === 'open'}<Button href={`/bookings/new?from=${detail.group.arrival}&to=${detail.group.departure}&group=${detail.group.id}${detail.group.roomTypeId ? `&roomType=${detail.group.roomTypeId}` : ''}`}>{t('groups.bookRoom')}</Button>{/if}
>>>>>>> integrate-wave8
	{/snippet}
</SidePanel>

<SidePanel title={t('groups.new')} bind:open={creating}>
	<Field label={t('groups.name')} bind:value={form.name} maxlength={200} error={fieldErrors.name} />
	<Field label={t('groups.contactName')} bind:value={form.contactName} maxlength={200} />
	<Field label={t('groups.contactEmail')} type="email" bind:value={form.contactEmail} maxlength={200} error={fieldErrors.contactEmail} />
	<Field label={t('groups.arrival')} type="date" bind:value={form.arrival} error={fieldErrors.arrival} />
	<Field label={t('groups.departure')} type="date" bind:value={form.departure} error={fieldErrors.departure} />
	<Field label={t('groups.roomsBlocked')} inputmode="numeric" format={(v) => v.replace(/\D/g, '')} bind:value={form.rooms} error={fieldErrors.rooms} />
		<Select label={t('groups.holdType')} options={[{ id: '', label: t('groups.holdNone') }, ...types.map((x) => ({ id: x.id, label: x.name }))]} bind:value={form.roomTypeId} />
	<Field label={t('groups.releaseDate')} type="date" bind:value={form.releaseOn} error={fieldErrors.releaseOn} />
	{#if error}<p class="error" role="alert">{error}</p>{/if}
	{#snippet actions()}
		<Button onclick={create}>{t('groups.save')}</Button>
	{/snippet}
</SidePanel>

<Dialog title={t('groups.removeTitle', { code: removeCode })} open={!!removeCode} onclose={() => (removeCode = '')}>
	<p>{t('groups.removeBody')}</p>
	{#snippet actions()}
		<Button variant="secondary" onclick={() => (removeCode = '')}>{t('common.cancel')}</Button>
		<Button onclick={removeStay}>{t('groups.removeConfirm')}</Button>
	{/snippet}
</Dialog>

<Dialog title={t('groups.edit')} bind:open={editing}>
	<Field label={t('groups.name')} bind:value={edit.name} maxlength={200} />
	<Field label={t('groups.contactName')} bind:value={edit.contactName} maxlength={200} />
	<Field label={t('groups.contactEmail')} type="email" bind:value={edit.contactEmail} maxlength={200} />
	{#snippet actions()}
		<Button variant="secondary" onclick={() => (editing = false)}>{t('common.cancel')}</Button>
		<Button disabled={!edit.name.trim()} onclick={saveEdit}>{t('groups.saveChanges')}</Button>
	{/snippet}
</Dialog>

<Dialog title={t('groups.deleteTitle', { name: detail?.group.name ?? '' })} bind:open={deleting}>
	<p>{t('groups.deleteBody')}</p>
	{#snippet actions()}
		<Button variant="secondary" onclick={() => (deleting = false)}>{t('common.cancel')}</Button>
		<Button onclick={removeGroup}>{t('groups.deleteConfirm')}</Button>
	{/snippet}
</Dialog>

<Dialog title={t('groups.releaseTitle', { name: detail?.group.name ?? '' })} bind:open={releasing}>
	<p>{t('groups.releaseBody')}</p>
	{#snippet actions()}
		<Button variant="secondary" onclick={() => (releasing = false)}>{t('groups.keep')}</Button>
		<Button onclick={release}>{t('groups.release')}</Button>
	{/snippet}
</Dialog>

<style>
	.revenue {
		display: grid;
		grid-template-columns: 1fr auto;
		gap: var(--gap-related) var(--gap-group);
		margin: 0;
	}
	.revenue dd {
		margin: 0;
		text-align: end;
	}
	p {
		margin: 0;
	}
	.badge {
		display: flex;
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
		align-items: center;
		gap: var(--gap-related);
		font: var(--font-body);
	}
	.stays li :global(.button) {
		margin-inline-start: auto;
	}
	.stays a {
		display: inline-flex;
		align-items: center;
		min-block-size: var(--control-height);
		color: var(--color-action-ink);
		font: var(--font-body-strong);
	}
	.manage {
		display: flex;
		justify-content: space-between;
		gap: var(--gap-group);
		padding-block-start: var(--gap-group);
		border-block-start: var(--border-width) solid var(--color-border);
	}
	.upload {
		display: flex;
		flex-direction: column;
		gap: var(--space-2);
		font: var(--font-body);
	}
	.error {
		color: var(--color-status-danger-fg);
		font: var(--font-caption);
	}
	.muted {
		color: var(--color-text-muted);
	}
</style>
