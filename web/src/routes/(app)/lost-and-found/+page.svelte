<script lang="ts">
	import { api, errorText } from '#lib/api.ts';
	import { formatDay } from '#lib/booking/dates.ts';
	import { t } from '#lib/i18n.ts';
	import { session } from '#lib/session.svelte.ts';
	import Button from '#lib/ui/Button.svelte';
	import { toasts } from '#lib/ui/toast.svelte.ts';
	import { changedText } from '#lib/housekeeping/changed.ts';
	import DataTable from '#lib/ui/DataTable.svelte';
	import ClampText from '#lib/ui/ClampText.svelte';
	import FileButton from '#lib/ui/FileButton.svelte';
	import Dialog from '#lib/ui/Dialog.svelte';
	import EmptyState from '#lib/ui/EmptyState.svelte';
	import Field from '#lib/ui/Field.svelte';
	import FormGrid from '#lib/ui/FormGrid.svelte';
	import LoadState from '#lib/ui/LoadState.svelte';
	import PageHeader from '#lib/ui/PageHeader.svelte';
	import SidePanel from '#lib/ui/SidePanel.svelte';
	import StatusBadge from '#lib/ui/StatusBadge.svelte';
	import TicketPhoto from '#lib/housekeeping/TicketPhoto.svelte';
	import SearchBox from '#lib/ui/SearchBox.svelte';
	import Checkbox from '#lib/ui/Checkbox.svelte';

	type Item = { id: string; description: string; location: string; foundOn: string; status: string; ownerName: string; ownerContact: string; note: string; valuable: boolean; keepUntil: string; policeRecord: string; receivedBy: string; foundIn: string; lastGuest: string; hasPhoto: boolean };

	// Housekeeping, managers and owners may log and close items. The front desk may only look.
	const canEdit = $derived(['owner', 'manager', 'front_desk', 'housekeeping'].includes(session.role ?? ''));

	let items = $state<Item[]>([]);
	let description = $state('');
	let location = $state('');
	let foundOn = $state('');
	let valuable = $state(false);
	let foundIn = $state('');
	let photo = $state<File | null>(null);
	const maxPhoto = 2 * 1024 * 1024;
	let query = $state('');
	let deciding = $state<Item | null>(null);
	let policing = $state<Item | null>(null);
	let policeRecord = $state('');
	let idChecked = $state(false);

	// A stored item whose keep date has gone by needs a decision.
	const passed = (i: Item) => i.status === 'stored' && i.keepUntil < session.today;
	const shown = $derived.by(() => {
		const q = query.trim().toLowerCase();
		return q ? items.filter((i) => [i.description, i.location, i.ownerName].some((v) => v.toLowerCase().includes(q))) : items;
	});
	let adding = $state(false);
	let closing = $state<Item | null>(null);
	let discarding = $state(false);
	let ownerName = $state('');
	let ownerContact = $state('');
	let marked = $state('');
	let message = $state('');
	let descError = $state('');
	let ownerError = $state('');
	let loaded = $state(false);
	let busy = $state(false);
	let notice = $state('');

	async function load() {
		message = '';
		try {
			items = await api.get<Item[]>('/api/lost-items');
			loaded = true;
		} catch (e) {
			message = errorText(e);
		}
	}

	$effect(() => {
		load();
	});

	async function run(f: () => Promise<void>, done: string) {
		message = '';
		busy = true;
		try {
			await f();
			await load();
			toasts.show(done);
		} catch (e) {
			const lost = changedText(e, ownerName.trim() !== '' || ownerContact.trim() !== '');
			if (!lost) message = errorText(e);
			else {
				notice = lost; // the hand over panel stays open with what was typed
				await load().catch(() => {});
			}
		} finally {
			busy = false;
		}
	}

	// the date starts on the hotel's own day, not the browser's
	$effect(() => {
		if (adding && !foundOn) foundOn = session.today;
	});
	const tooLong = (v: string, max: number) => (v.length > max ? t('form.tooLong', { max }) : undefined);
	const badAdd = $derived(!!tooLong(description, 300) || !!tooLong(location, 200) || !!tooLong(foundIn, 200));
	const short = (v: string) => (v.length > 40 ? v.slice(0, 40) + '…' : v);
	const reset = () => ((description = location = foundIn = foundOn = ''), (valuable = false), (photo = null));

	const add = (event: SubmitEvent) => {
		event.preventDefault();
		descError = description.trim() === '' ? t('lost.descriptionNeeded') : '';
		if (descError) return;
		return run(async () => {
			if (photo && photo.size > maxPhoto) throw new Error(t('lost.photoBig'));
			const made = await api.post<{ id: string }>('/api/lost-items', { description, location, foundIn, foundOn, valuable });
			if (photo) await api.post(`/api/lost-items/${made.id}/photo`, photo).catch((e) => toasts.show(t('lost.photoLost', { reason: errorText(e) })));
			adding = false;
			reset();
		}, t('lost.added'));
	};

	const close = (i: Item, status: 'returned' | 'discarded' | 'handed') => {
		ownerError = status === 'returned' && ownerName.trim() === '' ? t('lost.ownerNeeded') : '';
		if (ownerError) return;
		return run(async () => {
			await api.put(`/api/lost-items/${i.id}`, { ...i, status, ownerName, ownerContact, policeRecord: status === 'handed' ? policeRecord.trim() : i.policeRecord, idChecked });
			marked = i.id;
			closing = deciding = policing = null;
		}, t(`lost.done.${status}`));
	};

	// Who the guest is stays with the desk and the managers; housekeeping sees the item only.
	const columns = $derived([
		{ id: 'item', label: t('lost.col.item'), value: (i: Item) => i.description, priority: 'main' as const },
		{ id: 'place', label: t('lost.col.place'), value: (i: Item) => i.location, priority: 'detail' as const },
		{ id: 'foundIn', label: t('lost.col.foundIn'), value: (i: Item) => i.foundIn, priority: 'detail' as const },
		{ id: 'lastGuest', label: t('lost.col.lastGuest'), value: (i: Item) => i.lastGuest, priority: 'extra' as const },
		{ id: 'where', label: t('lost.col.where'), value: (i: Item) => formatDay(i.foundOn), priority: 'extra' as const },
		{ id: 'keep', label: t('lost.col.keep'), value: (i: Item) => formatDay(i.keepUntil), priority: 'extra' as const },
		{ id: 'owner', label: t('lost.col.owner'), value: (i: Item) => i.ownerName, priority: 'extra' as const },
		{ id: 'status', label: t('lost.col.status'), value: (i: Item) => (passed(i) ? t('lost.status.passed') : t(`lost.status.${i.status}`)), priority: 'status' as const },
		{ id: 'actions', label: t('lost.col.actions'), value: () => '', priority: 'detail' as const, align: 'end' as const, hideLabel: true }
	].filter((c) => !((c.id === 'owner' || c.id === 'lastGuest') && session.role === 'housekeeping')));
</script>

<svelte:head><title>{t('lost.title')} · {t('app.name')}</title></svelte:head>

<PageHeader title={t('lost.title')} note={t('lost.note')}>
	{#snippet primary()}{#if canEdit && items.length}<Button icon="plus" onclick={() => (adding = true)}>{t('lost.new')}</Button>{/if}{/snippet}
</PageHeader>
<LoadState {loaded} {message} what={t('lost.title')} onretry={load} />

{#if loaded}
	{#if items.length}<SearchBox label={t('lost.search')} bind:value={query} />{/if}
<div id="lost"><DataTable label={t('lost.items')} rows={shown} {columns} rowKey={(i) => i.id} {marked}>
	{#snippet cell(i, column)}
		{#if column.id === 'status'}
			<StatusBadge tone={passed(i) ? 'danger' : i.status === 'stored' ? 'warning' : i.status === 'returned' ? 'success' : 'neutral'}>{column.value(i)}</StatusBadge>
		{:else if column.id === 'actions'}
			{#if i.status === 'stored' && canEdit && passed(i)}
				<Button variant="secondary" disabled={busy} onclick={() => (deciding = i)}>{t('lost.decide')}</Button>
			{:else if i.status === 'stored' && canEdit}
				<Button variant="secondary" disabled={busy} onclick={() => ((closing = i), (notice = ''), (ownerError = ''), (ownerName = ''), (ownerContact = ''), (idChecked = false))}>{t('lost.handOver')}</Button>
			{/if}
		{:else if column.id === 'item'}
			<strong><ClampText text={i.description} /></strong>
				{#if i.hasPhoto}<TicketPhoto id={i.id} path="lost-items" label={t('lost.photoOf', { item: i.description })} />{/if}
		{:else if column.id === 'place'}
			{#if column.value(i)}<ClampText text={column.value(i)} />{:else}<span class="no-value">—</span>{/if}
			{:else if column.id === 'where'}
			<span class="date">{column.value(i)}</span>{#if i.receivedBy}<br /><span class="muted">{t('lost.col.receivedBy')} {i.receivedBy}</span>{/if}
		{:else if column.value(i)}
			<span class:date={column.id === 'keep'}>{column.value(i)}</span>
		{:else}
			<span class="no-value">—</span>
		{/if}
	{/snippet}
	{#snippet empty()}
		<EmptyState title={query.trim() ? t('lost.searchNone') : t('lost.emptyTitle')} text={query.trim() ? t('lost.searchNoneBody', { q: query.trim() }) : t('lost.none')}>
			{#snippet action()}{#if canEdit}<Button icon="plus" onclick={() => (adding = true)}>{t('lost.new')}</Button>{/if}{/snippet}
		</EmptyState>
	{/snippet}
</DataTable></div>
{/if}

<SidePanel title={t('lost.new')} bind:open={adding} dirty={description !== '' || location !== ''} onclose={reset}>
	<form id="lost-form" onsubmit={add}>
		{#if message}<p class="notice danger" role="alert">{message}</p>{/if}
		<FormGrid>
			<div class="wide"><Field label={t('lost.description')} bind:value={description} maxlength={300} rows={3} error={descError} /></div>
			<Field label={t('lost.location')} bind:value={location} maxlength={200} />
			<Field label={t('lost.foundIn')} bind:value={foundIn} maxlength={200} />
			<div class="wide"><Field label={t('lost.foundOn')} type="date" bind:value={foundOn} /></div>
			<div class="file wide">
					<FileButton label={t('lost.photoAdd')} accept="image/*" capture="environment" onfile={(f) => (photo = f)} />
					<span id="lost-photo-help" class="hint">{photo ? photo.name : t('lost.photoHelp')}</span>
				</div>
			<div class="wide"><Checkbox label={t('lost.valuable')} bind:checked={valuable} />
			<p class="hint">{t('lost.valuableHint')}</p>
			{#if valuable && location.trim() === ''}<p class="hint">{t('lost.safeHint')}</p>{/if}</div>
		</FormGrid>
	</form>
	{#snippet actions()}
		<Button type="submit" form="lost-form" disabled={busy || badAdd || (valuable && location.trim() === '')}>{t('lost.add')}</Button>
	{/snippet}
</SidePanel>

{#if closing}
	{@const item = closing}
	<SidePanel title={t('lost.handOverTitle', { item: short(item.description) })} open={true} dirty={ownerName !== '' || ownerContact !== ''} onclose={() => (closing = null)}>
		{#if notice}<p class="notice danger" role="alert">{notice}</p>{/if}
		<FormGrid>
			<Field label={t('lost.ownerName')} bind:value={ownerName} maxlength={200} error={ownerError} />
			<Field label={t('lost.ownerContact')} bind:value={ownerContact} maxlength={200} />
			{#if closing.valuable}
				<Checkbox label={t('lost.idChecked')} bind:checked={idChecked} />
				<p class="hint">{t('lost.idRequired')}</p>
			{/if}
		</FormGrid>
		{#snippet actions()}
			<Button variant="quiet" disabled={busy} onclick={() => (discarding = true)}>{t('lost.markDiscarded')}</Button>
			<Button disabled={busy || (item.valuable && !idChecked)} onclick={() => close(item, 'returned')}>{t('lost.markReturned')}</Button>
		{/snippet}
	</SidePanel>
	{#if discarding}
		<Dialog title={t('lost.discardTitle', { item: short(item.description) })} open={true} onclose={() => (discarding = false)}>
			<p>{t('lost.discardBody')}</p>
			{#snippet actions()}
				<Button variant="secondary" disabled={busy} onclick={() => { discarding = false; close(item, 'discarded'); }}>{t('lost.discardConfirm')}</Button>
				<Button onclick={() => (discarding = false)}>{t('lost.keep')}</Button>
			{/snippet}
		</Dialog>
	{/if}
{/if}

{#if deciding}
	{@const item = deciding}
	<Dialog title={t('lost.decideTitle', { item: short(item.description) })} open={true} onclose={() => (deciding = null)}>
		<p>{t('lost.decideBody')}</p>
		{#snippet actions()}
			<Button variant="quiet" onclick={() => (deciding = null)}>{t('lost.notNow')}</Button>
			<Button variant="secondary" onclick={() => ((discarding = true), (closing = item), (deciding = null))}>{t('lost.giveAway')}</Button>
			<Button onclick={() => ((policing = item), (policeRecord = ''), (deciding = null))}>{t('lost.toPolice')}</Button>
		{/snippet}
	</Dialog>
{/if}

{#if policing}
	{@const item = policing}
	<SidePanel title={t('lost.policeTitle', { item: short(item.description) })} open={true} dirty={policeRecord !== ''} onclose={() => (policing = null)}>
		{#if notice}<p class="notice danger" role="alert">{notice}</p>{/if}
		<Field label={t('lost.policeRecord')} bind:value={policeRecord} maxlength={100} />
		<p class="hint">{t('lost.policeHint')}</p>
		{#snippet actions()}
			<Button disabled={busy || !policeRecord.trim()} onclick={() => close(item, 'handed')}>{t('lost.policeSave')}</Button>
		{/snippet}
	</SidePanel>
{/if}

<style>
	.file {
		display: flex;
		flex-direction: column;
		gap: var(--space-1);
		font: var(--font-label);
	}
	.date {
		white-space: nowrap;
	}
	.hint {
		color: var(--color-text-muted);
	}
	@media (width < 640px) {
		#lost :global(tbody tr) {
			grid-template-columns: minmax(0, 1fr) auto;
		}
		#lost :global(td[data-priority='main']) {
			grid-area: 1 / 1;
		}
		#lost :global(td[data-priority='status']) {
			grid-area: 1 / 2;
		}
		#lost :global(td[data-action] .button) {
			inline-size: 100%;
		}
	}
</style>
