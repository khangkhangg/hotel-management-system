<script lang="ts">
	import { api, errorText } from '#lib/api.ts';
	import { addDays, formatDay } from '#lib/booking/dates.ts';
	import { hotelDay } from '#lib/format.ts';
	import { formatMoney } from '#lib/booking/money.ts';
	import { t } from '#lib/i18n.ts';
	import { allergenLabel } from '#lib/meals/dishes.ts';
	import { session } from '#lib/session.svelte.ts';
	import GuestRequest from '#lib/meals/GuestRequest.svelte';
	import Button from '#lib/ui/Button.svelte';
	import DataTable from '#lib/ui/DataTable.svelte';
	import Dialog from '#lib/ui/Dialog.svelte';
	import EmptyState from '#lib/ui/EmptyState.svelte';
	import Field from '#lib/ui/Field.svelte';
	import LoadState from '#lib/ui/LoadState.svelte';
	import PageHeader from '#lib/ui/PageHeader.svelte';
	import SearchBox from '#lib/ui/SearchBox.svelte';
	import Section from '#lib/ui/Section.svelte';
	import Segmented from '#lib/ui/Segmented.svelte';
	import Select from '#lib/ui/Select.svelte';
	import SidePanel from '#lib/ui/SidePanel.svelte';
	import StatusBadge from '#lib/ui/StatusBadge.svelte';

	type Dish = { name: string; portions: number; orderId?: string; canCancel: boolean; choices?: { id: string; name: string }[] };
	type Status = 'booked' | 'ordered' | 'waiting' | 'not_asked' | 'conflict' | 'served' | 'no_show';
	type Row = {
		date: string; slot: string; reservationId: string; room: string; guest: string; status: Status; notAsked: number; dishes: Dish[];
		included: string[]; ordered: boolean; amount: number; enteredBy: string; enteredAt: string | null; late: boolean;
	};
	type Need = {
		kind: 'allergy' | 'not_asked' | 'occasion' | 'late' | 'outside' | 'no_plan' | 'room' | 'rejected' | 'lapsed' | 'request'; approvalId?: string; orderId?: string; amount?: number; soldOut?: boolean; canAnswer?: boolean; reservationId: string; room: string; guest: string; date: string; slot: string;
		dish?: string; person?: number; allergens?: string[]; unrecorded?: boolean; count?: number; reason?: string;
	};
	type List = {
		slots: { slot: string; from: string; to: string }[]; needsYou: Need[]; rows: Row[]; totals: { date: string; slot: string; portions: number }[];
		total: number; pageSize: number;
	};
	const tones = { booked: 'success', ordered: 'info', waiting: 'neutral', not_asked: 'warning', conflict: 'danger', served: 'success', no_show: 'neutral' } as const;

	let range = $state('today');
	let q = $state('');
	let slot = $state('');
	let status = $state('');
	let source = $state('');
	let page = $state(1);
	let list = $state<List | null>(null);
	let message = $state('');
	let latest = 0;

	const from = $derived(range === 'tomorrow' ? addDays(session.today, 1) : session.today);
	const to = $derived(range === 'week' ? addDays(session.today, 6) : from);
	const query = $derived(
		new URLSearchParams({ from, to, ...(q && { q }), ...(slot && { slot }), ...(status && { status }), ...(source && { source }), page: String(page) }).toString()
	);

	async function load() {
		const mine = ++latest;
		const asked = query;
		message = '';
		try {
			const next = await api.get<List>(`/api/meals/orders?${asked}`);
			if (mine === latest) list = next;
		} catch (e) {
			if (mine === latest) message = errorText(e);
		}
	}
	$effect(() => {
		void load();
	});
	const first = () => (page = 1);

	const room = (x: { room: string }) => x.room || t('meals.orders.noRoom');
	const slotName = (s: string) => t(`meals.slot.${s}`);
	const stayLink = (id: string) => `/calendar?reservation=${id}`;
	const count = (key: string, n: number) => t(n === 1 ? `${key}1` : key, { n });
	const dishes = (r: Row) => r.dishes.map((d) => `${d.name} ${d.portions}`).join(', ');
	const sourceText = (r: Row) =>
		[...(r.ordered ? [r.amount ? t('meals.orders.paid', { amount: formatMoney(r.amount, session.currency) }) : t('meals.orders.ordered')] : []), ...r.included].join(', ');
	// shortcut: the entry date is the UTC day, until the list sends hotel-local dates
	const entered = (r: Row) => (r.enteredAt ? `${r.enteredBy || t('meals.orders.system')}, ${formatDay(hotelDay(r.enteredAt))}` : t('meals.orders.booking'));
	const statusText = (r: Row) => (r.status === 'not_asked' ? t('meals.orders.status.not_askedCount', { n: r.notAsked }) : t(`meals.orders.status.${r.status}`));

	type Col = { id: string; label: string; value: (r: Row) => string; priority: 'main' | 'status' | 'detail' | 'extra' };
	const columns: Col[] = [
		{ id: 'room', label: t('meals.orders.room'), value: room, priority: 'main' },
		{ id: 'guest', label: t('meals.orders.guest'), value: (r) => r.guest, priority: 'detail' },
		{ id: 'dishes', label: t('meals.orders.dishes'), value: dishes, priority: 'detail' },
		{ id: 'source', label: t('meals.orders.source'), value: sourceText, priority: 'extra' },
		{ id: 'status', label: t('meals.orders.status'), value: statusText, priority: 'status' },
		{ id: 'entered', label: t('meals.orders.entered'), value: entered, priority: 'extra' }
	];

	const groups = $derived.by(() => {
		const found: Record<string, { date: string; slot: string; rows: Row[] }> = {};
		for (const r of list?.rows ?? []) (found[`${r.date} ${r.slot}`] ??= { date: r.date, slot: r.slot, rows: [] }).rows.push(r);
		return Object.values(found);
	});
	function heading(g: { date: string; slot: string }) {
		const times = list?.slots.find((s) => s.slot === g.slot);
		return [...(range === 'week' ? [formatDay(g.date)] : []), slotName(g.slot), ...(times ? [t('meals.orders.times', times)] : [])].join(', ');
	}
	const portions = (g: { date: string; slot: string }) =>
		count('meals.orders.portions', list?.totals.find((x) => x.date === g.date && x.slot === g.slot)?.portions ?? 0);

	const unasked = $derived(list?.needsYou.filter((n) => n.kind === 'not_asked') ?? []);
	const others = $derived(list?.needsYou.filter((n) => n.kind !== 'not_asked') ?? []);
	const unaskedGuests = $derived(unasked.reduce((sum, n) => sum + (n.count ?? 0), 0));
	const needTitle = (n: Need) =>
		t(`meals.orders.need.${n.kind === 'allergy' && n.unrecorded ? 'unrecorded' : n.kind}`, {
			room: room(n), guest: n.guest, dish: n.dish ?? '', n: n.person ?? 0, list: (n.allergens ?? []).map(allergenLabel).join(', ')
		});
	const needText = (n: Need) => [n.guest, ...(n.date ? [formatDay(n.date)] : []), ...(n.slot ? [slotName(n.slot)] : []), ...(n.reason ? [n.reason] : []), ...(n.amount ? [`${n.count} × ${formatMoney(n.amount / (n.count || 1), session.currency)}`] : []), ...(n.soldOut ? [t('meals.orders.limitReached')] : [])].join(', ');

	async function told(n: Need) {
		try {
			await api.post(`/api/meals/approvals/${n.approvalId}/told`);
			await load();
		} catch (e) {
			message = errorText(e);
		}
	}

	let open = $state(false);
	let row = $state<Row | null>(null);
	let cancelling = $state<Dish | null>(null);
	let confirming = $state(false);
	let failed = $state('');
	// Set once the server says ordering has closed, because a late cancel needs a reason.
	let late = $state(false);
	let reason = $state('');
	let saving = $state(false);

	function show(r: Row) {
		row = r;
		failed = '';
		open = true;
	}
	function ask(d: Dish) {
		cancelling = d;
		late = false;
		reason = failed = '';
		confirming = true;
	}
	const mark = (path: string) => act(() => api.post(`/api/meals/${path}`, { date: row!.date, slot: row!.slot, stay: row!.reservationId }));
	async function act(request: () => Promise<unknown>) {
		saving = true;
		failed = '';
		try {
			await request();
			open = false;
		} catch (e) {
			failed = errorText(e);
		} finally {
			saving = false;
			confirming = false;
			await load();
		}
	}

	async function cancel() {
		saving = true;
		failed = '';
		const url = `/api/meals/orders/${cancelling?.orderId}/cancel`;
		try {
			await (late ? api.post(url, { reason }) : api.post(url));
			open = confirming = false;
			await load();
		} catch (e) {
			late ||= (e as { code?: string }).code === 'late';
			failed = errorText(e);
		} finally {
			saving = false;
		}
	}
</script>

<svelte:head><title>{t('meals.orders.title')} · {t('app.name')}</title></svelte:head>

<PageHeader title={t('meals.orders.title')} note={range === 'week' ? t('meals.orders.times', { from: formatDay(from), to: formatDay(to) }) : formatDay(from)} />

<div class="bar">
	<Segmented options={['today', 'tomorrow', 'week'].map((id) => ({ id, label: t(`meals.orders.range.${id}`) }))} bind:value={range} onchange={first} />
	<SearchBox label={t('meals.orders.search')} bind:value={q} onsearch={first} />
	<Select hideLabel label={t('meals.orders.slot')} bind:value={slot} onchange={first}
		options={[{ id: '', label: t('meals.orders.allSlots') }, ...['breakfast', 'lunch', 'dinner'].map((id) => ({ id, label: slotName(id) }))]} />
	<Select hideLabel label={t('meals.orders.status')} bind:value={status} onchange={first}
		options={[{ id: '', label: t('meals.orders.allStatuses') }, ...Object.keys(tones).map((id) => ({ id, label: t(`meals.orders.status.${id}`) }))]} />
	<Select hideLabel label={t('meals.orders.source')} bind:value={source} onchange={first}
		options={[{ id: '', label: t('meals.orders.allSources') }, { id: 'included', label: t('meals.orders.included') }, { id: 'ordered', label: t('meals.orders.ordered') }]} />
</div>

<LoadState loaded={list !== null} {message} what={t('meals.orders.title')} onretry={load} />

{#if list}
	{#if list.needsYou.length}
		<Section title={t('meals.orders.needs', { n: others.length + (unasked.length ? 1 : 0) })}>
			<ul>
				{#each others as n, i (i)}
					<li>
						<span class="what"><b>{needTitle(n)}</b><span class="muted">{needText(n)}</span></span>
						<Button variant="secondary" href={stayLink(n.reservationId)}>{t('meals.orders.openStayFor', { room: n.room || n.guest })}</Button>
						{#if n.approvalId}<Button variant="secondary" onclick={() => told(n)}>{t('meals.orders.told')}<span class="visually-hidden">, {n.room || n.guest}</span></Button>{/if}
						{#if n.orderId && n.canAnswer}<GuestRequest orderId={n.orderId} who={n.room || n.guest} soldOut={!!n.soldOut} ondone={load} />{/if}
					</li>
				{/each}
				{#if unasked.length}
					<li>
						<span class="what">
							<b>{count('meals.orders.notAsked', unaskedGuests)}</b>
							<span class="muted">{unasked.map((n) => `${room(n)}, ${n.guest} (${count('meals.orders.guests', n.count ?? 0)})`).join('. ')}</span>
						</span>
						<span class="links">
							{#each unasked as n (n.reservationId)}
								<Button variant="secondary" href={stayLink(n.reservationId)}>{t('meals.orders.openStayFor', { room: n.room || n.guest })}</Button>
							{/each}
						</span>
					</li>
				{/if}
			</ul>
		</Section>
	{/if}

	{#each groups as g (`${g.date} ${g.slot}`)}
		<Section title={heading(g)} note={portions(g)}>
			<DataTable flush label={heading(g)} rows={g.rows} {columns} rowKey={(r) => r.reservationId} onopen={show}>
				{#snippet cell(r, column)}
					{#if column.id === 'status'}
						<StatusBadge tone={tones[r.status]}>{statusText(r)}</StatusBadge>
						{#if r.late}<StatusBadge tone="warning">{t('meals.order.late')}</StatusBadge>{/if}
					{:else}
						{column.value(r)}
					{/if}
				{/snippet}
			</DataTable>
		</Section>
	{:else}
		{#if q || slot || status || source}
			<EmptyState title={t('meals.orders.noMatch')} />
		{:else}
			<EmptyState title={t('meals.orders.empty')} text={t('meals.orders.emptyText')}>
				<!-- Meals are ordered from a stay, which is opened from the calendar. -->
				{#snippet action()}<Button variant="secondary" href="/calendar">{t('overview.openCalendar')}</Button>{/snippet}
			</EmptyState>
		{/if}
	{/each}

	{#if list.total > list.pageSize}
		<div class="bar">
			<Button variant="secondary" disabled={page === 1} onclick={() => page--}>{t('meals.orders.previous')}</Button>
			<span class="muted">{t('meals.orders.page', { page, pages: Math.ceil(list.total / list.pageSize) })}</span>
			<Button variant="secondary" disabled={page * list.pageSize >= list.total} onclick={() => page++}>{t('meals.orders.next')}</Button>
		</div>
	{/if}
{/if}

{#if row}
	<SidePanel title={`${room(row)}, ${row.guest}`} bind:open>
		<p class="muted">{formatDay(row.date)}, {slotName(row.slot)}</p>
		{#if failed}<p class="notice danger" role="alert">{failed}</p>{/if}
		<ul>
			{#each row.dishes as d, i (i)}
				<li class="dish">
					<b>{d.name} {d.portions}</b>
					{#if !d.orderId}
						<span class="muted">{t('meals.orders.inBooking')}</span>
					{:else}
						{#if d.choices?.length}
							<Select label={t('meals.orders.replace', { name: d.name })} value=""
								options={[{ id: '', label: t('meals.orders.choose') }, ...d.choices.map((c) => ({ id: c.id, label: c.name }))]}
								onchange={(dishId) => dishId && act(() => api.put(`/api/meals/orders/${d.orderId}/dish`, { dishId }))} />
						{/if}
						{#if d.canCancel}
							<Button variant="secondary" disabled={saving} onclick={() => ask(d)}>{t('meals.orders.cancel', { name: d.name })}</Button>
						{:else}
							<span class="muted">{t('meals.orders.billed')}</span>
						{/if}
					{/if}
				</li>
			{/each}
		</ul>
		{#snippet actions()}
			<Button href={stayLink(row!.reservationId)}>{t('meals.orders.openStay')}</Button>
			{#if row!.date <= session.today}
				{#if row!.status === 'served' || row!.status === 'no_show'}
					<Button variant="secondary" disabled={saving} onclick={() => mark('undo')}>{t('meals.orders.undo')}</Button>
				{:else if row!.status !== 'waiting'}
					<Button variant="secondary" disabled={saving} onclick={() => mark('serve')}>{t('meals.orders.serve')}</Button>
					<Button variant="quiet" disabled={saving} onclick={() => mark('no-show')}>{t('meals.orders.noShow')}</Button>
				{/if}
			{/if}
		{/snippet}
	</SidePanel>
{/if}

<Dialog title={t('meals.orders.cancel', { name: cancelling?.name ?? '' })} bind:open={confirming}>
	<p>{t('meals.orders.cancelText')}</p>
	{#if late}<Field label={t('meals.orders.lateReason')} bind:value={reason} />{/if}
	{#if failed}<p class="notice danger" role="alert">{failed}</p>{/if}
	{#snippet actions()}
		<Button variant="quiet" onclick={() => (confirming = false)}>{t('meals.orders.keep')}</Button>
		<Button disabled={saving} onclick={cancel}>{t('meals.orders.confirmCancel')}</Button>
	{/snippet}
</Dialog>

<style>
	/* the search gives way, so the filters stay on one row */
	.bar > :global(.search) {
		flex: 1 1 var(--field-min);
		inline-size: auto;
	}
	.bar,
	.links {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: var(--gap-related);
	}
	ul {
		margin: 0;
		padding: 0;
		list-style: none;
	}
	li {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		justify-content: space-between;
		gap: var(--gap-related);
		padding-block: var(--space-2);
		border-block-end: var(--border-width) solid var(--color-divider);
	}
	li:last-child {
		border-block-end: 0;
	}
	li.dish,
	.what {
		display: flex;
		flex-direction: column;
		align-items: flex-start;
		min-inline-size: 0;
		overflow-wrap: anywhere;
	}
	p {
		margin: 0;
	}
	.muted {
		color: var(--color-text-muted);
	}
</style>
