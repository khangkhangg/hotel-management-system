<script lang="ts">
	import { dateFormat } from '#lib/format.ts';
	import { api, errorText } from '#lib/api.ts';
	import { formatDay } from '#lib/booking/dates.ts';
	import { currencySymbol, formatMoney, liveAmount, parseMoney } from '#lib/booking/money.ts';
	import { t } from '#lib/i18n.ts';
	import { session } from '#lib/session.svelte.ts';
	import Button from '#lib/ui/Button.svelte';
	import DataTable from '#lib/ui/DataTable.svelte';
	import Field from '#lib/ui/Field.svelte';
	import LoadState from '#lib/ui/LoadState.svelte';
	import PageHeader from '#lib/ui/PageHeader.svelte';
	import Section from '#lib/ui/Section.svelte';
	import SidePanel from '#lib/ui/SidePanel.svelte';
	import StatTile from '#lib/ui/StatTile.svelte';
	import StatusBadge from '#lib/ui/StatusBadge.svelte';
	import { toasts } from '#lib/ui/toast.svelte.ts';

	type Method = { method: string; taken: number; refunded: number; amount: number };
	type Person = { name: string; amount: number; count: number };
	type Day = {
		day: string;
		currency: string;
		total: number;
		expectedCash: number;
		paymentCount: number;
		pendingRefunds: number;
		depositsTaken: number;
		depositsReturned: number;
		byMethod: Method[];
		byPerson: Person[];
		close: { closedAt: string; closedBy: string; expected: number; counted: number; note: string } | null;
	};

	const methodWords: Record<string, string> = Object.fromEntries(['cash', 'card_terminal', 'bank_transfer', 'other'].map((m) => [m, t(`statements.method.${m}`)]));
	const canReopen = $derived(session.effectiveRole === 'owner' || session.effectiveRole === 'manager');
	let reopening = $state(false);
	let reason = $state('');

	async function reopen(e: SubmitEvent) {
		e.preventDefault();
		await send('/api/end-of-day/reopen', { day, reason: reason.trim() }, t('endOfDay.reopened'));
		if (!message) {
			reopening = false;
			reason = '';
		}
	}

	let day = $state(session.today);
	let data = $state<Day | null>(null);
	let message = $state('');
	let loaded = $state(false);
	let counted = $state('');
	let note = $state('');
	let busy = $state(false);

	// Counting no cash is a real answer, but parseMoney only reads amounts above zero.
	const countedAmount = $derived.by(() => {
		const text = counted.trim();
		if (!text) return null;
		return /^0+([.,]0+)?$/.test(text) ? 0 : parseMoney(text, data?.currency ?? session.currency);
	});
	const closedGap = $derived(data?.close ? data.close.counted - data.close.expected : 0);
	const difference = $derived(data && countedAmount !== null ? countedAmount - data.expectedCash : null);
	const cur = $derived(data?.currency ?? session.currency);
	const money = (n: number) => formatMoney(n, cur);
	// Why the Close day button is off, in words, so it is never disabled for an unstated reason.
	const closeWhy = $derived(
		day > session.today ? t('endOfDay.whyDayOpen') : countedAmount === null ? t('endOfDay.whyCounted') : difference !== 0 && !note.trim() ? t('endOfDay.whyNote') : ''
	);
	const canClose = $derived(!busy && closeWhy === '');

	async function load() {
		message = '';
		try {
			data = await api.get<Day>(`/api/end-of-day?day=${day}`);
			loaded = true;
		} catch (e) {
			data = null;
			message = errorText(e);
		}
	}
	$effect(() => {
		if (day) {
			counted = '';
			note = '';
			void load();
		}
	});

	async function send(path: string, body: object, done: string) {
		busy = true;
		message = '';
		try {
			await api.post(path, body);
			toasts.show(done);
			await load();
		} catch (e) {
			message = errorText(e);
		} finally {
			busy = false;
		}
	}

	type ShiftRow = { day: string; shift: string; opening: number; expected: number; counted: number; note: string; countedBy: string };
	let shifts = $state<ShiftRow[]>([]);
	let shift = $state('');
	let shiftCash = $state('');
	let shiftNote = $state('');
	let shiftMessage = $state('');
	const shiftAmount = $derived.by(() => {
		const text = shiftCash.trim();
		return /^\d[\d,]*$/.test(text) ? Number(text.replaceAll(',', '')) : null;
	});
	async function loadShifts() {
		try {
			shifts = await api.get<ShiftRow[]>('/api/end-of-day/shift-counts');
		} catch {
			shifts = [];
		}
	}
	async function saveShift(e: SubmitEvent) {
		e.preventDefault();
		shiftMessage = '';
		try {
			await api.post('/api/end-of-day/shift-count', { day, shift: shift.trim(), counted: shiftAmount, note: shiftNote.trim() });
			shift = shiftCash = shiftNote = '';
			toasts.show(t('endOfDay.shiftSaved'));
			await Promise.all([loadShifts(), load()]);
		} catch (err) {
			shiftMessage = errorText(err);
		}
	}
	$effect(() => void loadShifts());
	const personColumns = [
		{ id: 'name', label: t('endOfDay.person'), value: (p: Person) => `${p.name || '-'} · ${p.count === 1 ? t('endOfDay.takenNoteOne') : t('endOfDay.takenNote', { n: p.count })}`, priority: 'main' as const },
		{ id: 'amount', label: t('endOfDay.amount'), value: (p: Person) => money(p.amount), priority: 'status' as const, align: 'end' as const }
	];
	const time = (iso: string) => dateFormat({ timeStyle: 'short' }).format(new Date(iso));
</script>

<svelte:head><title>{t('endOfDay.title')} · {t('app.name')}</title></svelte:head>

<PageHeader title={t('endOfDay.title')} note={t('endOfDay.note')} />

<div class="range"><Field label={t('endOfDay.day')} type="date" bind:value={day} /></div>

<LoadState {loaded} {message} what={t('endOfDay.title')} onretry={load} />

{#if data}
	<div class="tiles" data-four={data.byMethod.length === 3 ? 'true' : undefined}>
		<StatTile
			label={t('endOfDay.taken')}
			value={money(data.total)}
			note={data.paymentCount === 1 ? t('endOfDay.takenNoteOne') : t('endOfDay.takenNote', { n: data.paymentCount })} />
		{#each data.byMethod as m (m.method)}
			<StatTile
				label={methodWords[m.method] ?? m.method}
				value={money(m.amount)}
				note={m.refunded ? t('endOfDay.refunded', { amount: money(m.refunded) }) : undefined} />
		{/each}
	</div>

	<Section title={t('endOfDay.byPerson')}>
		<DataTable flush labelled label={t('endOfDay.byPerson')} rows={data.byPerson} columns={personColumns} rowKey={(p) => p.name}>
			{#snippet cell(p, column)}{column.value(p)}{/snippet}
			{#snippet empty()}<p class="muted">{t('endOfDay.none')}</p>{/snippet}
		</DataTable>
	</Section>

	<p class="muted">{t('endOfDay.figuresNote')}</p>

	{#if data.depositsTaken || data.depositsReturned}
		<Section title={t('endOfDay.deposits')} note={t('endOfDay.depositsNote')}>
			<div class="tiles">
				<StatTile label={t('endOfDay.depositsTaken')} value={money(data.depositsTaken)} />
				<StatTile label={t('endOfDay.depositsReturned')} value={money(data.depositsReturned)} />
			</div>
		</Section>
	{/if}

	<Section title={t('endOfDay.cashTitle')}>
		<div class="tiles">
			<StatTile label={t('endOfDay.expected')} value={money(data.expectedCash)} note={t('endOfDay.expectedNote')} />
			{#if data.close}
				<StatTile label={t('endOfDay.counted')} value={money(data.close.counted)} note={closedGap === 0 ? t('endOfDay.matches') : closedGap < 0 ? t('endOfDay.short', { amount: money(-closedGap) }) : t('endOfDay.over', { amount: money(closedGap) })} />
			{/if}
		</div>

		{#if data.close}
			<p><StatusBadge tone="success">{t('endOfDay.closedTitle')}</StatusBadge></p>
			<p class="muted">{t('endOfDay.closedBy', { name: data.close.closedBy || '-', time: time(data.close.closedAt) })} {t('endOfDay.closedLock')}</p>
			{#if data.close.note}<p>{data.close.note}</p>{/if}
			{#if canReopen}
				<div class="actions"><Button variant="secondary" disabled={busy} onclick={() => (reopening = true)}>{t('endOfDay.reopen')}</Button></div>
			{/if}
		{:else}
			{#if data.pendingRefunds}
				<p class="notice" role="status"><span>{data.pendingRefunds === 1 ? t('endOfDay.waitingOne') : t('endOfDay.waitingMany', { n: data.pendingRefunds })}</span> <Button variant="secondary" href="/money/payments">{t('endOfDay.waitingOpen')}</Button></p>
			{/if}
			<form
				class="count"
				onsubmit={(e) => {
					e.preventDefault();
					if (canClose && countedAmount !== null) void send('/api/end-of-day/close', { day, counted: countedAmount, note: note.trim() }, t('endOfDay.closedDone'));
				}}>
				<Field label={t('endOfDay.countedForDay')} inputmode="decimal" unit={currencySymbol(cur)} format={(v) => liveAmount(v, cur)} bind:value={counted} error={counted.trim() && countedAmount === null ? t('endOfDay.countedBad') : undefined} />
				{#if difference !== null}
					<p class:short={difference < 0} class:over={difference > 0} role="status">
						{difference === 0 ? t('endOfDay.matches') : difference < 0 ? t('endOfDay.short', { amount: money(-difference) }) : t('endOfDay.over', { amount: money(difference) })}
					</p>
					{#if difference !== 0}<Field label={t('endOfDay.differenceNote')} bind:value={note} maxlength={500} />{/if}
				{/if}
				<p class="muted">{data.paymentCount === 1 ? t('endOfDay.closeEffectOne', { day: formatDay(day) }) : t('endOfDay.closeEffect', { n: data.paymentCount, day: formatDay(day) })}</p>
				<div class="actions">
					<Button type="submit" block disabled={!canClose} reason={closeWhy}>{t('endOfDay.close')}</Button>
				</div>
			</form>
		{/if}
	</Section>
{/if}

	<Section title={t('endOfDay.shiftTitle')} note={t('endOfDay.shiftNote')}>
		<form class="count" onsubmit={saveShift}>
			<Field label={t('endOfDay.shiftStart')} placeholder="06:00" bind:value={shift} />
			<Field label={t('endOfDay.shiftCash')} inputmode="numeric" unit={currencySymbol(cur)} format={(v) => liveAmount(v, cur)} bind:value={shiftCash} />
			<Field label={t('endOfDay.shiftNoteLabel')} bind:value={shiftNote} maxlength={500} />
			{#if shiftMessage}<p class="short" role="alert">{shiftMessage}</p>{/if}
			<div class="actions"><Button type="submit" block disabled={shiftAmount === null || !/^\d\d:\d\d$/.test(shift.trim())} reason={t('endOfDay.shiftWhy')}>{t('endOfDay.shiftSave')}</Button></div>
		</form>
		{#if shifts.length}
			<ol class="shifts" aria-label={t('endOfDay.shiftTitle')}>
				{#each shifts as s, i (s.day + s.shift)}
					{@const gap = s.counted - s.expected}
					<li>
						<div class="head">
							<strong>{formatDay(s.day)}, {s.shift} · {s.countedBy || '-'}</strong>
							<StatusBadge tone={gap === 0 ? 'success' : gap < 0 ? 'danger' : 'warning'}>{gap === 0 ? t('endOfDay.matches') : gap < 0 ? t('endOfDay.short', { amount: money(-gap) }) : t('endOfDay.over', { amount: money(gap) })}</StatusBadge>
						</div>
						<dl class="facts">
							<div><dt>{t('endOfDay.opening')}</dt><dd>{money(s.opening)}</dd></div>
							<div><dt>{t('endOfDay.expected')}</dt><dd>{money(s.expected)}</dd></div>
							<div><dt>{t('endOfDay.counted')}</dt><dd>{money(s.counted)}</dd></div>
						</dl>
						{#if s.note}<p class="muted">{s.note}</p>{/if}
					</li>
					{#if shifts[i + 1]?.day === s.day}
						<li class="handover">{t('endOfDay.handover', { name: shifts[i + 1].countedBy || '-', amount: money(shifts[i + 1].counted), shift: s.shift })}</li>
					{/if}
				{/each}
			</ol>
		{:else}
			<p class="muted">{t('endOfDay.shiftNone')}</p>
		{/if}
	</Section>

<SidePanel title={t('endOfDay.reopenTitle', { day: formatDay(day) })} bind:open={reopening}>
	<form id="reopen-form" class="panel" onsubmit={reopen}>
		<Field label={t('endOfDay.reopenReason')} bind:value={reason} maxlength={500} />
		<p class="muted">{t('endOfDay.reopenEffect')}</p>
		{#if message}<p class="short" role="alert">{message}</p>{/if}
	</form>
	{#snippet actions()}
		{#if !reason.trim()}<small>{t('endOfDay.reopenWhy')}</small>{/if}
		<Button type="submit" form="reopen-form" disabled={busy || !reason.trim()}>{t('endOfDay.reopenSend')}</Button>
	{/snippet}
</SidePanel>

<style>
	/* The figures sit in a section that is already a card, so they are a flat row, not cards in a card. */
	.tiles :global(.tile) {
		padding: 0;
		border: 0;
		border-radius: 0;
		background: transparent;
	}
	.notice {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		justify-content: space-between;
		gap: var(--gap-related);
		margin: 0;
		padding: var(--pad-card);
		border-radius: var(--radius-control);
		background: var(--color-status-warning-bg);
		color: var(--color-status-warning-fg);
	}
	.tiles {
		display: grid;
		grid-template-columns: repeat(auto-fit, minmax(min(100%, var(--tile-min-width)), 1fr));
		gap: var(--gap-group);
	}
	/* four tiles split two and two when the row cannot hold all four, never three and one */
	@media (640px <= width < 1024px) {
		.tiles[data-four='true'] {
			grid-template-columns: repeat(2, minmax(0, 1fr));
		}
	}
	.range {
		max-inline-size: var(--field-min);
	}
	.panel {
		display: flex;
		flex-direction: column;
		gap: var(--gap-group);
	}

	.count {
		display: flex;
		flex-direction: column;
		gap: var(--gap-group);
		max-inline-size: calc(var(--field-min) * 2);
	}
	.actions {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: var(--gap-group);
	}
	.actions :global(.button) {
		flex-shrink: 0;
	}
	.shifts {
		list-style: none;
		margin: 0;
		padding: 0;
		display: flex;
		flex-direction: column;
		gap: var(--gap-related);
	}

	.shifts li:not(.handover) {
		display: flex;
		flex-direction: column;
		gap: var(--gap-related);
		padding: var(--space-3);
		border: var(--border-width) solid var(--color-border);
		border-radius: var(--radius-card);
	}

	.head {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		justify-content: space-between;
		gap: var(--gap-related);
	}

	.facts {
		display: grid;
		grid-template-columns: repeat(auto-fit, minmax(var(--field-min), 1fr));
		gap: var(--gap-related);
		margin: 0;
	}

	.facts dt {
		color: var(--color-text-muted);
	}

	.facts dd {
		margin: 0;
		font-variant-numeric: tabular-nums;
	}

	.handover {
		color: var(--color-text-muted);
		padding-inline: var(--space-3);
	}

	.muted {
		margin: 0;
		color: var(--color-text-muted);
	}

	.muted a {
		display: inline-flex;
		align-items: center;
		min-block-size: var(--control-height);
		color: var(--color-action-ink);
	}
	.short {
		color: var(--color-status-danger-fg);
	}
	p {
		margin: 0;
	}
	/* two tiles to a row on a tablet: an odd last tile takes the whole row, never sits alone */
	@media (640px <= width < 1024px) {
		.tiles > :global(:last-child:nth-child(odd)) {
			grid-column: 1 / -1;
		}
	}
</style>
