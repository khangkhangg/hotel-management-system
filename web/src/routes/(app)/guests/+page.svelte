<script lang="ts">
	import { untrack } from 'svelte';
	import { goto } from '$app/navigation';
	import { api, errorText } from '#lib/api.ts';
	import { addDays, formatDay } from '#lib/booking/dates.ts';
	import { formatMoney } from '#lib/booking/money.ts';
	import { formatWhen } from '#lib/format.ts';
	import Switch from '#lib/ui/Switch.svelte';
	import Segmented from '#lib/ui/Segmented.svelte';
	import Field from '#lib/ui/Field.svelte';
	import type { Guest } from '#lib/booking/types.ts';
	import { t, status } from '#lib/i18n.ts';
	import { session } from '#lib/session.svelte.ts';
	import { page } from '$app/state';
	import Button from '#lib/ui/Button.svelte';
	import Dialog from '#lib/ui/Dialog.svelte';
	import Select from '#lib/ui/Select.svelte';
	import DataTable from '#lib/ui/DataTable.svelte';
	import EmptyState from '#lib/ui/EmptyState.svelte';
	import LoadState from '#lib/ui/LoadState.svelte';
	import PageHeader from '#lib/ui/PageHeader.svelte';
	import SearchBox from '#lib/ui/SearchBox.svelte';
	import PanelSection from '#lib/ui/PanelSection.svelte';
	import SidePanel from '#lib/ui/SidePanel.svelte';
	import StatusBadge from '#lib/ui/StatusBadge.svelte';
	import Icon from '#lib/ui/Icon.svelte';
	import { toasts } from '#lib/ui/toast.svelte.ts';
	import { returning } from '#lib/booking/returning.ts';

	type Stay = { id: string; code: string; status: string; from: string; to: string; total: number; currency: string };

	let q = $state('');
	let searched = $state('');
	let guests = $state<Guest[]>([]);
	let loaded = $state(false);
	let message = $state('');
	let open = $state(false);
	type Note = { id: string; body: string; author: string; createdAt: string };
	let profile = $state<{
		guest: Guest;
		stays: Stay[];
		notes: Note[];
		possibleSame: { id: string; name: string; reason: string }[];
		lastMerge: { name: string; mergedAt: string } | null;
	} | null>(null);
	let filter = $state('all');
	let noteText = $state('');
	let forgetting = $state(false);
	let merging = $state(false);
	let mergeFrom = $state('');
	let others = $state<Guest[]>([]);

	async function startMerge(from = '', name = '') {
		merging = true;
		mergeFrom = from;
		try {
			others = await api.get<Guest[]>(`/api/guests?q=${encodeURIComponent(name)}`);
		} catch (e) {
			message = errorText(e);
		}
	}

	async function forget() {
		if (!profile) return;
		try {
			await api.post(`/api/guests/${profile.guest.id}/forget`, {});
			forgetting = open = false;
			await search(searched);
		} catch (e) {
			message = errorText(e);
		}
	}

	async function merge() {
		if (!profile || !mergeFrom) return;
		try {
			await api.post(`/api/guests/${profile.guest.id}/merge`, { from: mergeFrom });
			merging = open = false;
			mergeFrom = '';
			await search(searched);
		} catch (e) {
			message = errorText(e);
		}
	}

	// the header search links here with ?guest=
	$effect(() => {
		const id = page.url.searchParams.get('guest');
		if (id) untrack(() => show(id));
	});

	// The API pages by 50, so a full batch means there may be more.
	const PAGE = 50;
	let hasMore = $state(false);
	async function loadMore() {
		try {
			const more = await api.get<Guest[]>(`/api/guests?q=${encodeURIComponent(searched)}&filter=${filter}&offset=${guests.length}`);
			guests = [...guests, ...more];
			hasMore = more.length === PAGE;
		} catch (e) {
			message = errorText(e);
		}
	}

	// The merge picker asks the server too, so a guest past the first 50 can still be found.
	async function searchOthers(term: string) {
		try {
			others = await api.get<Guest[]>(`/api/guests?q=${encodeURIComponent(term)}`);
			if (!others.some((g) => g.id === mergeFrom)) mergeFrom = '';
		} catch (e) {
			message = errorText(e);
		}
	}

	async function search(term: string) {
		message = '';
		try {
			searched = term;
			guests = await api.get<Guest[]>(`/api/guests?q=${encodeURIComponent(term)}&filter=${filter}`);
			loaded = true;
			hasMore = guests.length === PAGE;
		} catch (e) {
			message = errorText(e);
		}
	}

	$effect(() => {
		untrack(() => search(''));
	});

	// Whether the hotel group lets the desk forget a guest; only the owner can change it.
	let forgetOn = $state(true);
	let privacyOpen = $state(false);
	let photoDays = $state('');
	let daysError = $state('');
	$effect(() => {
		if (session.effectiveRole === 'owner') api.get<{ photoDays: number }>('/api/registration/settings').then((s) => (photoDays = String(s.photoDays)), () => {});
	});
	async function savePhotoDays(event: SubmitEvent) {
		event.preventDefault();
		daysError = '';
		try {
			// An empty field must be refused, not read as 0 days.
			await api.put('/api/registration/settings', { photoDays: photoDays.trim() === '' ? null : Number(photoDays) });
			toasts.show(t('registration.photoDaysSaved'));
		} catch (e) {
			daysError = errorText(e);
		}
	}
	$effect(() => {
		if (canManage) api.get<{ forgetEnabled: boolean }>('/api/guests/settings').then((s) => (forgetOn = s.forgetEnabled), () => {});
	});
	async function setForget(v: boolean) {
		message = '';
		try {
			await api.put('/api/guests/settings', { forgetEnabled: v });
			forgetOn = v;
		} catch (e) {
			message = errorText(e);
		}
	}
	const back = $derived(profile ? returning(profile.stays) : null);
	let careNeeds = $state('');
	let consent = $state(false);
	$effect(() => {
		careNeeds = profile?.guest.careNeeds ?? '';
		consent = profile?.guest.marketingConsent ?? false;
	});
	async function saveCare() {
		if (!profile) return;
		try {
			await api.patch(`/api/guests/${profile.guest.id}`, { careNeeds, marketingConsent: consent });
			await show(profile.guest.id);
		} catch (e) {
			message = errorText(e);
		}
	}

	let careMessage = $state('');
	// The desk chooses to pass the saved care needs on; housekeeping then sees them on the room.
	async function tellHousekeeping() {
		if (!profile) return;
		careMessage = '';
		try {
			const r = await api.post<{ roomNumber: string }>(`/api/guests/${profile.guest.id}/care-task`, {});
			toasts.show(t('guests.careTaskDone', { room: r.roomNumber }));
		} catch (e) {
			careMessage = errorText(e);
		}
	}

	async function addNote() {
		if (!profile || !noteText.trim()) return;
		try {
			await api.post(`/api/guests/${profile.guest.id}/notes`, { body: noteText });
			noteText = '';
			toasts.show(t('guests.noteSaved'));
			await show(profile.guest.id);
		} catch (e) {
			message = errorText(e);
		}
	}

	async function undoMerge() {
		if (!profile) return;
		try {
			await api.post(`/api/guests/${profile.guest.id}/merge/undo`, {});
			await show(profile.guest.id);
			await search(searched);
		} catch (e) {
			message = errorText(e);
		}
	}

	async function show(id: string) {
		try {
			profile = await api.get(`/api/guests/${id}`);
			open = true;
		} catch (e) {
			message = errorText(e);
		}
	}

	// The arrivals of the last 30 days as the file for the local registration of foreign guests.
	async function exportRegistrations() {
		message = '';
		const from = addDays(session.today, -30);
		try {
			const csv = await api.get<string>(`/api/registrations/export?from=${from}&to=${session.today}`);
			const link = document.createElement('a');
			link.href = URL.createObjectURL(new Blob([csv], { type: 'text/csv;charset=utf-8' }));
			link.download = `registrations-${from}-to-${session.today}.csv`;
			link.click();
			URL.revokeObjectURL(link.href);
		} catch (e) {
			message = errorText(e);
		}
	}

	const word = status;

	// Revenue sees names only, so the API sends no contact details and the columns stay out.
	const canManage = $derived(['manager', 'owner'].includes(session.effectiveRole ?? ''));
	const canBook = $derived(['front_desk', 'manager', 'owner'].includes(session.effectiveRole ?? ''));
	const canContact = $derived(session.effectiveRole !== 'revenue');
	const columns = $derived([
		{ id: 'name', label: t('guests.name'), value: (g: Guest) => g.name, priority: 'main' as const },
		{ id: 'stays', label: t('guests.stays'), value: (g: Guest) => `${t('guests.stays')}: ${g.stays ?? 0}`, priority: 'status' as const },
		{ id: 'lastStay', label: t('guests.col.lastStay'), value: (g: Guest) => (g.lastStay ? formatDay(g.lastStay) : ''), priority: 'extra' as const },
		...(canContact
			? [
					{ id: 'email', label: t('guests.col.email'), value: (g: Guest) => g.email ?? '', priority: 'detail' as const },
					{ id: 'phone', label: t('guests.col.phone'), value: (g: Guest) => g.phone ?? '', priority: 'extra' as const },
					{ id: 'registrations', label: t('guests.col.registrations'), value: (g: Guest) => String(g.registrations ?? 0), priority: 'extra' as const }
				]
			: [])
	]);
</script>

<svelte:head><title>{t('guests.title')} · {t('app.name')}</title></svelte:head>

<PageHeader title={t('guests.title')} note={t('guests.note')}>
	{#snippet secondary()}<Button variant="secondary" href="/guests/groups">{t('guests.groups')}</Button>
		{#if session.effectiveRole === 'owner'}<Button variant="secondary" icon="shield" onclick={() => (privacyOpen = true)}>{t('guests.privacy')}</Button>{/if}
		{#if canBook}<Button variant="secondary" icon="file" onclick={exportRegistrations}>{t('registrations.export')}</Button>{/if}
	{/snippet}
</PageHeader>
{#if canBook}<p class="muted">{t('registrations.exportNote')}</p>{/if}
<SearchBox focus label={t('guests.search')} placeholder={t('guests.searchHint')} bind:value={q} onsearch={search} />
<Segmented
	options={[
		{ id: 'all', label: t('guests.filter.all') },
		{ id: 'here', label: t('guests.filter.here') },
		{ id: 'next30', label: t('guests.filter.next30') }
	]}
	bind:value={filter}
	onchange={() => search(searched)}
/>
<LoadState {loaded} {message} what={t('guests.title')} onretry={() => search(searched)} />

{#if loaded}
	<DataTable label={t('guests.title')} rows={guests} {columns} rowKey={(g) => g.id} onopen={(g) => show(g.id)}>
		{#snippet empty()}
			{#if searched}
				<EmptyState title={t('guests.noMatchTitle')} text={t('guests.noMatch', { q: searched })}>
					{#snippet action()}<Button variant="secondary" onclick={() => { q = ''; search(''); }}>{t('search.clear')}</Button>{/snippet}
				</EmptyState>
			{:else}
				<EmptyState title={t('guests.empty')} text={t('guests.emptyText')}>
					{#snippet action()}<Button href="/calendar">{t('booking.new')}</Button>{/snippet}
				</EmptyState>
			{/if}
		{/snippet}
	</DataTable>
		{#if loaded && guests.length}<p class="muted">{t(guests[0]?.total && guests[0].total > guests.length ? 'guests.countOf' : hasMore ? 'guests.countMore' : guests.length === 1 ? 'guests.countOne' : 'guests.countMany', { n: String(guests.length), total: String(guests[0]?.total ?? guests.length) })}</p>{/if}
		{#if hasMore}<p><Button variant="secondary" onclick={loadMore}>{t('guests.loadMore')}</Button></p>{/if}
{/if}

<SidePanel title={profile?.guest.name ?? t('guests.title')} bind:open>
	{#if profile}
		{#if back}
			<p class="returning"><Icon name="bed" />{t(back.count === 1 ? 'guests.returning.one' : 'guests.returning.many', { n: back.count, date: formatDay(back.last) })}</p>
		{/if}
		{#if canManage && !forgetOn}<p class="muted">{t('guests.forgetOffHint')}</p>{/if}
		{#if profile.guest.email || profile.guest.phone}
			<PanelSection title={t('guests.contact')}>
				<ul class="contact">
					{#if profile.guest.email}<li><a href="mailto:{profile.guest.email}">{profile.guest.email}</a></li>{/if}
					{#if profile.guest.phone}<li><a href="tel:{profile.guest.phone.replace(/[^+\d]/g, '')}">{profile.guest.phone}</a></li>{/if}
				</ul>
			</PanelSection>
		{/if}
		{#if canManage && profile.lastMerge}
			<PanelSection title={t('guests.merged')}>
				<p class="muted">{t('guests.mergedNote', { name: profile.lastMerge.name })}</p>
				<Button variant="secondary" onclick={undoMerge}>{t('guests.undoMerge')}</Button>
			</PanelSection>
		{/if}
		{#if canManage && profile.possibleSame.length}
			<PanelSection title={t('guests.possibleSame')}>
				<ul class="sub">
					{#each profile.possibleSame as g (g.id)}
						<li>{g.name} <span class="muted">{t(g.reason === 'email' ? 'guests.sameEmail' : 'guests.sameName')}</span> <Button variant="secondary" onclick={() => startMerge(g.id, g.name)}>{t('guests.merge')}</Button></li>
					{/each}
				</ul>
			</PanelSection>
		{/if}
		{#if canContact}
			<PanelSection title={t('guests.care')}>
				<Field label={t('guests.careNeeds')} bind:value={careNeeds} maxlength={500} />
				<Switch label={t('guests.consent')} checked={consent} on={t('guests.consentOn')} off={t('guests.consentOff')} onchange={(v) => (consent = v)} />
				{#if canBook}<Button variant="secondary" onclick={saveCare}>{t('guests.careSave')}</Button>{/if}
				{#if canBook && profile.guest.careNeeds}<Button variant="secondary" onclick={tellHousekeeping}>{t('guests.careTask')}</Button>{/if}
				{#if careMessage}<p class="error" role="alert">{careMessage}</p>{/if}
				<p class="muted">{t(`guests.reg.${profile.guest.registration ?? 'none'}`)}{#if profile.guest.keptUntil}. {t('guests.keptUntil', { date: profile.guest.keptUntil })}{/if}</p>
			</PanelSection>
			<PanelSection title={t('guests.notes')}>
				{#if profile.guest.notes}<p class="muted">{profile.guest.notes}</p>{/if}
				<ul class="sub">
					{#each profile.notes as n (n.id)}
						<li><span>{n.body}</span> <span class="muted">{n.author}, <time datetime={n.createdAt}>{formatWhen(n.createdAt)}</time></span></li>
					{/each}
				</ul>
				{#if canBook}
					<Field label={t('guests.noteAdd')} bind:value={noteText} rows={3} maxlength={2000} />
					<Button variant="secondary" disabled={!noteText.trim()} onclick={addNote}>{t('guests.noteSave')}</Button>
				{/if}
			</PanelSection>
		{/if}
		<PanelSection title={t('guests.stays')}>
			{#if profile.stays.length === 0}
				<p class="muted">{t('guests.noStays')}</p>
			{:else}
				<ul class="stays">
					{#each profile.stays as s (s.id)}
						<li>
							<a href="/calendar?reservation={s.id}">{s.code}</a>
							<span>{t('common.dayRange', { from: formatDay(s.from), to: formatDay(s.to) })}</span>
							<StatusBadge tone={s.status === 'checked_out' ? 'neutral' : 'info'}>{word(s.status)}</StatusBadge>
							<span class="muted">{formatMoney(s.total, s.currency)}</span>
						</li>
					{/each}
				</ul>
			{/if}
		</PanelSection>
	{/if}
	{#if canManage && profile}
		<PanelSection title={t('guests.otherActions')}>
			<div class="other">
				<Button variant="secondary" onclick={() => startMerge()}>{t('guests.merge')}</Button>
				<Button variant="secondary" disabled={!forgetOn} onclick={() => (forgetting = true)}>{t('guests.forget')}</Button>
			</div>
		</PanelSection>
	{/if}
	{#snippet actions()}
		{#if canBook && profile}<Button onclick={() => goto(`/calendar?guest=${profile!.guest.id}`)}>{t('guests.bookAgain')}</Button>{/if}
	{/snippet}
</SidePanel>

<Dialog title={t('guests.forgetTitle', { name: profile?.guest.name ?? '' })} bind:open={forgetting}>
	<p>{t('guests.forgetBody')}</p>
	{#if profile?.guest.keptUntil}<p>{t('guests.keptUntil', { date: profile.guest.keptUntil })}</p>{/if}
	{#snippet actions()}
		<Button onclick={() => (forgetting = false)}>{t('guests.keep')}</Button>
		<Button variant="secondary" onclick={forget}>{t('guests.forget')}</Button>
	{/snippet}
</Dialog>

<Dialog title={t('guests.privacyTitle')} bind:open={privacyOpen}>
	<Switch label={t('guests.forgetSwitch')} checked={forgetOn} on={t('guests.consentOn')} off={t('guests.consentOff')} onchange={setForget} />
	<p class="muted">{forgetOn ? t('guests.forgetOnNote') : t('guests.forgetOffNote')}</p>
	<form onsubmit={savePhotoDays}>
		<Field label={t('registration.photoDays')} inputmode="numeric" bind:value={photoDays} />
		<p class="muted">{t('registration.photoDaysNote')}</p>
		{#if daysError}<p role="alert">{daysError}</p>{/if}
		<Button type="submit" variant="secondary">{t('registration.photoDaysSave')}</Button>
	</form>
	{#snippet actions()}<Button variant="secondary" onclick={() => (privacyOpen = false)}>{t('common.close')}</Button>{/snippet}
</Dialog>

<Dialog title={t('guests.mergeTitle', { name: profile?.guest.name ?? '' })} bind:open={merging}>
	<SearchBox label={t('guests.mergeSearch')} onsearch={searchOthers} />
	<Select label={t('guests.mergeFrom')} options={others.filter((g) => g.id !== profile?.guest.id).map((g) => ({ id: g.id, label: g.name }))} bind:value={mergeFrom} />
	<p class="muted">{t('guests.mergeNote', { name: profile?.guest.name ?? '' })}</p>
	{#snippet actions()}
		<Button variant="secondary" onclick={() => (merging = false)}>{t('common.cancel')}</Button>
		<Button onclick={merge} disabled={!mergeFrom}>{t('guests.merge')}</Button>
	{/snippet}
</Dialog>

<style>
	p {
		margin: 0;
	}
	.error {
		margin: 0;
		color: var(--color-status-danger-fg);
		font: var(--font-caption);
	}
	.returning {
		display: flex;
		align-items: center;
		gap: var(--gap-related);
		color: var(--color-text-subtle);
	}
	.contact {
		list-style: none;
		margin: 0;
		padding: 0;
		display: flex;
		flex-wrap: wrap;
		column-gap: var(--gap-group);
	}
	.contact a {
		display: inline-flex;
		align-items: center;
		min-block-size: var(--control-height-compact);
		color: var(--color-action-ink);
	}
	@media not all and (min-width: 1024px) {
		.contact a {
			min-block-size: var(--control-height); /* a fingertip, not a pointer */
		}
	}
	.stays,
	.sub {
		list-style: none;
		margin: 0;
		padding: 0;
		display: flex;
		flex-direction: column;
		gap: var(--gap-related);
	}
	.stays li,
	.sub li {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: var(--gap-related);
		font: var(--font-body);
	}
	.stays a {
		display: inline-flex;
		align-items: center;
		min-block-size: var(--control-height);
		color: var(--color-action-ink);
		font: var(--font-body-strong);
	}
	.muted {
		color: var(--color-text-muted);
	}
	.muted,
	.sub li {
		overflow-wrap: anywhere;
	}
	.other {
		display: flex;
		flex-wrap: wrap;
		gap: var(--gap-related);
	}
</style>
