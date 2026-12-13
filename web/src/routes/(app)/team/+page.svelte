<script lang="ts">
	import { api, errorText } from '#lib/api.ts';
	import { waitingCount } from '#lib/today/roles.ts';
	import { formatDay } from '#lib/booking/dates.ts';
	import { formatMoney } from '#lib/booking/money.ts';
	import { t } from '#lib/i18n.ts';
	import { roleLabels, type Role } from '#lib/nav.ts';
	import { session } from '#lib/session.svelte.ts';
	import { collapseTasks, groupKey, sentence, reasonLine, waitText, type Group, type Item, type Member, type Now, type Room } from '#lib/team/team.ts';
	import Button from '#lib/ui/Button.svelte';
	import Choice from '#lib/ui/Choice.svelte';
	import DataTable from '#lib/ui/DataTable.svelte';
	import EmptyState from '#lib/ui/EmptyState.svelte';
	import LoadState from '#lib/ui/LoadState.svelte';
	import MoreMenu from '#lib/ui/MoreMenu.svelte';
	import PageHeader from '#lib/ui/PageHeader.svelte';
	import SearchBox from '#lib/ui/SearchBox.svelte';
	import Section from '#lib/ui/Section.svelte';
	import Segmented from '#lib/ui/Segmented.svelte';
	import SidePanel from '#lib/ui/SidePanel.svelte';
	import StatusBadge from '#lib/ui/StatusBadge.svelte';
	import { toasts } from '#lib/ui/toast.svelte.ts';

	const PAGE = 25;
	type Preview = { number: string; readyBy: string | null; movesBack: { number: string; minutes: number }[] };

	let data = $state<Now | null>(null);
	let loaded = $state(false);
	let message = $state('');
	let view = $state('all');
	let search = $state('');
	let limits = $state<Record<string, number>>({});
	let someone = $state<Item | null>(null);
	let pick = $state('');
	let order = $state<{ room: Room; preview: Preview } | null>(null);
	let busy = $state(false);

	const me = $derived(session.current?.user.id ?? '');
	const currency = $derived(session.currency);
	const canAssign = $derived(session.effectiveRole === 'owner' || session.effectiveRole === 'manager');
	const showMoney = $derived(canAssign);

	async function load() {
		try {
			data = await api.get<Now>('/api/team/now');
			loaded = true;
			message = '';
		} catch (e) {
			message = errorText(e);
		}
	}
	$effect(() => {
		void session.activeProperty;
		load();
	});

	async function run(f: () => Promise<void>) {
		busy = true;
		try {
			await f();
			await load();
		} catch (e) {
			message = '';
			toasts.show(errorText(e));
			await load();
		} finally {
			busy = false;
		}
	}

	const path = (i: Item, action: string) => `/api/team/items/${i.kind}/${i.id}/${action}`;
	// An alert's subject is its check name, such as likely_no_show; it is shown as words.
	const subject = (i: Item) => (i.kind === 'alert' ? i.subject.replace(/_/g, ' ').replace(/^./, (c) => c.toUpperCase()) : i.subject);
	const itemName = (i: Item) => (i.kind === 'alert' ? sentence(i) || subject(i) : `${t(`team.kind.${i.kind}`)}, ${subject(i)}`);

	const assign = (i: Item, who: { id: string; name: string }) =>
		run(async () => {
			const was = i.owner?.id;
			await api.post(path(i, 'assign'), { userId: who.id });
			toasts.show(t('team.assigned', { name: who.name }), {
				undo: { label: t('common.undo'), run: () => void run(async () => void (await api.post(path(i, was ? 'assign' : 'release'), was ? { userId: was } : {}))) }
			});
			someone = null;
		});
	// When one person is suggested for every unowned item of a group, one button gives them all out.
	const bulk = (g: Group) => {
		const open = g.items.filter((i) => !i.owner);
		const who = open[0]?.suggested;
		return who && open.length >= 3 && open.every((i) => i.suggested?.id === who.id) ? { open, who } : null;
	};
	const assignAll = (open: Item[], who: { id: string; name: string }) =>
		run(async () => {
			for (const i of open) await api.post(path(i, 'assign'), { userId: who.id });
			const vars = { n: open.length, name: who.name.split(' ')[0] };
			toasts.show(t('team.assignedMany', vars), { undo: { label: t('common.undo'), run: () => void run(async () => void (await Promise.all(open.map((i) => api.post(path(i, 'release'), {}))))) } });
		});
	const claimMine = (i: Item) => assign(i, { id: me, name: session.current?.user.name ?? '' });
	const release = (i: Item) => run(async () => { await api.post(path(i, 'release'), {}); toasts.show(t('team.released')); });
	const takeOver = (i: Item) => run(async () => { await api.post(path(i, 'take-over'), {}); toasts.show(t('team.takenOver')); });

	async function openOrder(room: Room) {
		try {
			const preview = await api.get<Preview>(`/api/team/rooms/${room.roomId}/order`);
			order = { room, preview };
		} catch (e) {
			toasts.show(errorText(e));
		}
	}
	const setOrder = (room: Room, first: boolean) =>
		run(async () => {
			await api.post(`/api/team/rooms/${room.roomId}/order`, { first });
			order = null;
			toasts.show(first ? t('team.order.done', { room: room.number }) : t('team.order.undone'), first ? { undo: { label: t('common.undo'), run: () => void setOrder(room, false) } } : {});
		});

	const matches = (i: Item) => (view === 'mine' ? i.owner?.id === me : true) && (!search.trim() || `${itemName(i)}`.toLowerCase().includes(search.trim().toLowerCase()));
	let each = $state<Record<string, boolean>>({});
	const listed = (g: Group) => (each[g.role] || search.trim() ? g.items.filter(matches) : collapseTasks(g.items.filter(matches)));
	const rows = (g: Group): (Item & { same?: Item[] })[] => listed(g).slice(0, limits[g.role] ?? PAGE);
	const total = (g: Group) => listed(g).length;
	const waitingIn = (g: Group) => g.items.filter((i) => !i.owner && matches(i)).length;

	const itemColumns = [
		{ id: 'item', label: t('team.col.item'), value: (i: Item) => itemName(i), priority: 'main' as const },
		{ id: 'waiting', label: t('team.col.waiting'), value: (i: Item) => waitText(i.waitingMinutes), priority: 'status' as const },
		{ id: 'suggested', label: t('team.col.suggested'), value: (i: Item) => i.suggested?.name ?? '', priority: 'detail' as const },
		{ id: 'money', label: t('team.col.money'), value: (i: Item) => (i.money ? formatMoney(i.money, currency) : ''), priority: 'detail' as const, align: 'end' as const },
		{ id: 'actions', label: t('team.col.action'), value: () => '', priority: 'detail' as const, hideLabel: true }
	];
	// a Money at stake column with nothing in it is only noise
	const columnsFor = (g: Group) => itemColumns.filter((c) => (c.id !== 'money' || (showMoney && g.items.some((i) => i.money))) && (c.id !== 'suggested' || g.items.some((i) => i.suggested)));

	const roomColumns = [
		{ id: 'room', label: t('team.rooms.col.room'), value: (r: Room) => r.number, priority: 'main' as const },
		{ id: 'arrival', label: t('team.rooms.col.arrival'), value: (r: Room) => r.arrival, priority: 'detail' as const },
		{ id: 'ready', label: t('team.rooms.col.ready'), value: (r: Room) => r.readyBy ?? '', priority: 'detail' as const },
		{ id: 'late', label: t('team.rooms.col.late'), value: (r: Room) => (r.lateMinutes ? t('team.late', { n: r.lateMinutes }) : ''), priority: 'status' as const },
		{ id: 'cleaner', label: t('team.rooms.col.cleaner'), value: (r: Room) => r.cleaner, priority: 'extra' as const },
		{ id: 'actions', label: t('team.rooms.col.action'), value: () => '', priority: 'detail' as const, hideLabel: true }
	];
	const teamColumns = [
		{ id: 'name', label: t('team.today.col.name'), value: (m: Member) => m.name, priority: 'main' as const },
		{ id: 'role', label: t('team.today.col.role'), value: (m: Member) => roleLabels[m.role as Role] ?? m.role, priority: 'detail' as const },
		{ id: 'status', label: t('team.today.col.status'), value: (m: Member) => (m.status === 'starts' ? t('team.status.starts', { time: clock(m.at) }) : t('team.status.on_shift')), priority: 'status' as const },
		{ id: 'since', label: t('team.today.col.since'), value: (m: Member) => (m.status === 'on_shift' ? since(m.at) : ''), priority: 'extra' as const, align: 'end' as const }
	];
	// A shift that began on an earlier day says which day.
	const since = (iso?: string) => (iso && new Date(iso).toDateString() !== new Date().toDateString() ? `${formatDay(new Date(iso).toLocaleDateString('en-CA'))} ${clock(iso)}` : clock(iso));
	const clock = (iso?: string) => (iso ? new Date(iso).toLocaleTimeString('en-GB', { hour: '2-digit', minute: '2-digit' }) : '');

	const onShift = $derived((data?.today ?? []).filter((m) => m.status === 'on_shift'));
	const counts = $derived(waitingCount(data?.groups.flatMap((g) => g.items) ?? []));
	const summary = $derived(data ? t('team.summary', { onShift: data.onShift, scheduled: data.scheduled, waiting: counts.waiting, past: counts.pastTarget }) : '');
</script>

<svelte:head><title>{t('team.title')} · {t('app.name')}</title></svelte:head>

<PageHeader title={t('team.title')} note={summary}>
	{#snippet secondary()}
		{#if canAssign}<Segmented options={[{ id: 'all', label: t('team.all') }, { id: 'mine', label: t('team.mine') }]} bind:value={view} onchange={(v) => (view = v)} />{/if}
	{/snippet}
</PageHeader>

<LoadState {loaded} {message} what={t('team.title')} onretry={load} />

{#if loaded && data}
		{#if data.onShift === 0}
			<EmptyState title={t('team.noShift.title')} text={t('team.noShift.text')}>
				{#snippet action()}
					{#if canAssign}<Button href="/team/schedule?day=today" icon="calendar">{t('team.noShift.set')}</Button>{:else if session.effectiveRole === 'front_desk'}<Button icon="clock" disabled={busy} onclick={() => run(() => api.post('/api/duty/start', {}))}>{t('team.noShift.start')}</Button>{/if}
				{/snippet}
			</EmptyState>
		{/if}
		{#if canAssign}
			<Section title={t('team.rooms.title', { n: data.rooms.length })} note={!data.rooms.length ? undefined : data.housekeepers.length ? t('team.rooms.note', { names: data.housekeepers.join(', '), room: data.rooms[0].number }) : t('team.rooms.nobody')}>
				{#if data.rooms.length}
					<DataTable label={t('team.rooms.title', { n: data.rooms.length })} rows={data.rooms} columns={roomColumns} rowKey={(r) => r.roomId}>
						{#snippet cell(r, column)}
							{#if column.id === 'late'}
								{#if r.lateMinutes}<StatusBadge tone="danger">{column.value(r)}</StatusBadge>{/if}
							{:else if column.id === 'actions'}
								<Button variant="secondary" onclick={() => openOrder(r)}>{t('team.cleanNext', { room: r.number })}</Button>
							{:else}
								{#if column.id === 'arrival'}<span class="phone-label">{t('team.arrives', { time: r.arrival })}</span>{:else if column.id === 'ready' && r.readyBy}<span class="phone-label">{t('team.ready', { time: r.readyBy })}</span>{/if}
								{column.value(r)}
							{/if}
						{/snippet}
					</DataTable>
				{:else}
					<p class="line">{t('team.rooms.empty')}</p>
				{/if}
			</Section>
		{/if}

		{#if data.groups.length}
			<SearchBox landmark="search" label={t('team.search')} placeholder={t('team.search')} onsearch={(v) => (search = v)} />
		{/if}
		{#each data.groups as g (g.role)}
			<div class="queue">
				<Section title={`${t(groupKey(g.role))} (${waitingIn(g)})`} note={g.nobodyOnDuty && data.onShift > 0 ? t('team.noSuggestion') : ''}>
					{#snippet actions()}
					{@const all = canAssign && view === 'all' && !search.trim() ? bulk(g) : null}
					{#if all}<Button variant="secondary" disabled={busy} onclick={() => assignAll(all.open, all.who)}>{t('team.assignAll', { n: all.open.length, name: all.who.name.split(' ')[0] })}</Button>{/if}
				{/snippet}
				<DataTable flush label={t(groupKey(g.role))} rows={rows(g)} columns={columnsFor(g)} rowKey={(i) => i.kind + i.id}>
						{#snippet cell(i, column)}
							{#if column.id === 'waiting'}
								<span class="nowrap">{column.value(i)}</span>
								{#if i.pastTarget}<StatusBadge tone="danger">{t('team.pastTarget')}</StatusBadge>{/if}
							{:else if column.id === 'suggested'}
								{#if i.owner}
									{t('team.hasIt', { name: i.owner.name })}
								{:else if i.suggested}
									<span class="who">{i.suggested.name}</span>
									<span class="reason">{reasonLine(i.suggested.reasons)}</span>
								{/if}
							{:else if column.id === 'item' && i.same}
								{t('team.sameTasks', { item: t(`team.kind.${i.kind}`), n: i.same.length, rooms: i.same.map((x) => x.subject).join(', ') })}
							{:else if column.id === 'actions' && i.same}
								<Button variant="secondary" onclick={() => (each[g.role] = true)}>{t('team.showEach', { n: i.same.length })}</Button>
							{:else if column.id === 'actions'}
								<span class="row-actions">
									{#if i.owner}
										{#if i.owner.id === me || canAssign}<Button variant="secondary" disabled={busy} onclick={() => release(i)}>{t('team.release')}</Button>{/if}
									{:else if i.suggested && canAssign}
										<Button variant="secondary" disabled={busy} onclick={() => assign(i, i.suggested!)}>{t('team.assignTo', { name: i.suggested.name.split(' ')[0] })}</Button>
									{:else}
										<Button variant="secondary" disabled={busy} onclick={() => claimMine(i)}>{t('team.takeOver')}</Button>
									{/if}
									{#if canAssign}
										<MoreMenu label={t('team.moreFor', { item: itemName(i) })} items={[
											{ label: t('team.someoneElse'), onclick: () => { someone = i; pick = ''; } },
											...(i.owner && i.owner.id !== me ? [{ label: t('team.takeOver'), onclick: () => void takeOver(i) }] : [])
										]} />
									{/if}
								</span>
							{:else}
								{#if column.id === 'money' && i.money}<span class="phone-label">{column.label}</span>{/if}
								{column.value(i)}
							{/if}
						{/snippet}
					</DataTable>
					{#if total(g) > rows(g).length}
						<Button variant="quiet" onclick={() => (limits[g.role] = (limits[g.role] ?? PAGE) + PAGE)}>{t('team.view')} {total(g) - rows(g).length}</Button>
					{/if}
				</Section>
			</div>
		{:else}
			<EmptyState title={t('team.empty.title')} text={t('team.empty.text', { n: data.onShift })} />
		{/each}

		<Section title={t('team.today.title', { n: data.today.length })}>
			<DataTable flush label={t('team.today.title', { n: data.today.length })} rows={data.today} columns={teamColumns} rowKey={(m) => m.id}>
				{#snippet empty()}<p class="muted">{t('team.today.none')}</p>{/snippet}
			</DataTable>
			{#if data.off.length}<p class="line">{t('team.off', { names: data.off.join(', ') })}</p>{/if}
			{#if data.office.length}<p class="line">{t('team.office', { names: data.office.join(', ') })}</p>{/if}
		</Section>
{/if}

<SidePanel title={t('team.panel.title')} open={!!someone} onclose={() => (someone = null)}>
	{#if someone}
		{@const words = someone.kind === 'alert' && sentence(someone)}
		{@const key = `team.panel.${words ? 'alert' + (someone.pastTarget ? 'Past' : 'Waiting') : someone.pastTarget ? 'past' : 'waiting'}`}
		<p>{t(key, { item: itemName(someone), wait: waitText(someone.waitingMinutes) })}</p>
		{#if onShift.length}
			<Choice label={t('team.panel.on', { n: onShift.length })} options={onShift.filter((m) => m.role !== 'kitchen').map((m) => ({ id: m.id, label: `${m.name} (${roleLabels[m.role as Role] ?? m.role})` }))} value={pick} onchange={(v) => (pick = v)} />
		{:else}
			<EmptyState title={t('team.panel.none')} />
		{/if}
	{/if}
	{#snippet actions()}
		<Button variant="quiet" onclick={() => (someone = null)}>{t('common.cancel')}</Button>
		<Button disabled={!pick || busy} onclick={() => someone && assign(someone, { id: pick, name: onShift.find((m) => m.id === pick)?.name ?? '' })}>{t('team.panel.assign')}</Button>
	{/snippet}
</SidePanel>

<SidePanel title={order ? t('team.order.title', { room: order.room.number }) : ''} open={!!order} onclose={() => (order = null)}>
	{#if order}
		<p>{t('team.order.effect', { room: order.room.number, time: order.preview.readyBy ?? '' })}</p>
		{#each order.preview.movesBack as m (m.number)}<p>{t('team.order.back', { room: m.number, n: m.minutes })}</p>{/each}
	{/if}
	{#snippet actions()}
		<Button variant="quiet" onclick={() => (order = null)}>{t('common.cancel')}</Button>
		<Button disabled={busy} onclick={() => order && setOrder(order.room, true)}>{order ? t('team.order.confirm', { room: order.room.number }) : ''}</Button>
	{/snippet}
</SidePanel>

<style>
	.nowrap {
		white-space: nowrap;
	}
	.who {
		display: block;
		font: var(--font-body-strong);
	}
	.reason {
		display: block;
		color: var(--color-text-subtle);
		font: var(--font-label);
	}
	.row-actions {
		display: inline-flex;
		flex-wrap: nowrap;
		gap: var(--gap-tight);
		align-items: center;
		justify-content: flex-end;
	}
	.line {
		color: var(--color-text-subtle);
		margin-block: var(--space-2) 0;
	}
	.phone-label {
		display: none;
	}
	@media (width < 640px) {
		.phone-label {
			display: block;
			color: var(--color-text-subtle);
			font: var(--font-label);
		}
		/* Assign all gets its own line, so the group heading stays on one. */
		.queue :global(header .actions) {
			flex-basis: 100%;
			margin-inline-start: 0;
		}
		.queue :global(header .actions .button) {
			flex: 1;
		}
		/* A row reads as title, one meta line, then its buttons. */
		.queue :global(tbody tr) {
			display: flex;
			flex-wrap: wrap;
			align-items: center;
			column-gap: var(--gap-related);
		}
		.queue :global(tbody td[data-priority='main']),
		.queue :global(tbody td[data-priority][data-action]) {
			flex: 0 0 100%;
		}
		.queue :global(tbody td[data-action]) {
			order: 1;
		}
		.queue .who {
			display: inline;
		}
		.queue .reason {
			display: none;
		}
		.queue :global(tbody td[data-action] .row-actions:has(.button:not(.icon-only))) {
			display: flex;
		}
		.queue :global(.row-actions > .button:not(.icon-only)),
		.queue :global(td[data-action] > .button) {
			flex: 1;
			inline-size: 100%;
		}
	}
</style>
