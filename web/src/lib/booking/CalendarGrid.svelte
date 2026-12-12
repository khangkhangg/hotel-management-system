<script lang="ts">
	import { status, t } from '#lib/i18n.ts';
	import { formatDay, overlapColumns, weekday, type Placement } from './dates.ts';
	import { cellsToSpan, resizeEdge, shift, type Span } from './drag.ts';
	import { formatMoney } from './money.ts';
	import HoverCard from '#lib/ui/HoverCard.svelte';
	import Icon from '#lib/ui/Icon.svelte';
	import { toasts } from '#lib/ui/toast.svelte.ts';
	import { salesRows } from './sales.ts';
	import type { Block, Hold, Room, Stay, StopSell } from './types.ts';

	type Props = {
		days: string[];
		rooms: Room[];
		stays: Stay[];
		today: string;
		unread: string[];
		/** Free rooms per night, from every stay, so a filter on the board does not change them. */
		free?: number[];
		/** Open maintenance blocks: the room cannot be sold on these nights. */
		blocks?: Block[];
		/** Rooms the desk cannot sell: held group rooms and closed room types. */
		holds?: Hold[];
		stopSells?: StopSell[];
		onpick: (stay: Stay) => void;
		onday: (date: string) => void;
		/** Free nights were dragged across (or one was clicked) in a room's row. */
		onbook: (roomId: string, span: Span) => void;
		/** A stay was dropped on new dates or another room, or moved with the keyboard. */
		onchange: (stay: Stay, span: Span, roomId: string) => void;
	};
	let { days, rooms, stays, today, unread, free, blocks = [], holds = [], stopSells = [], onpick, onday, onbook, onchange }: Props = $props();

	const tones = { pending: 'warning', confirmed: 'info', checked_in: 'success', checked_out: 'neutral', cancelled: 'neutral', no_show: 'danger' } as const;
	const statusWords = { pending: 'Pending', confirmed: 'Confirmed', checked_in: 'Checked in', checked_out: 'Checked out', cancelled: 'Cancelled', no_show: 'No-show' } as const;

	const sales = $derived(salesRows(days, rooms, stopSells, holds));
	const byRoom = $derived(
		Object.fromEntries(rooms.map((r) => [r.id, stays.filter((s) => s.roomId === r.id).map((s) => ({ s, p: overlapColumns(days, s.from, s.to) })).filter((x) => x.p)]))
	);

	const groups = $derived(
		rooms.reduce<{ name: string; rooms: Room[] }[]>((out, r) => {
			const g = out.find((x) => x.name === r.roomTypeName);
			if (g) g.rooms.push(r);
			else out.push({ name: r.roomTypeName, rooms: [r] });
			return out;
		}, [])
	);

	/** Rooms of a type with no live stay and no block tonight. */
	const freeTonight = (list: Room[]) =>
		list.filter((r) => !(byRoom[r.id] ?? []).some(({ s }) => live(s) && s.from <= today && s.to > today) && !blocks.some((b) => b.roomId === r.id && b.from <= today && b.to > today)).length;

	// Dragging. A stay that is booked or in the house can change; one that has left or been cancelled cannot.
	type Drag = { kind: 'create'; room: string; a: number; b: number } | { kind: 'move' | 'start' | 'end'; stay: Stay; origin: number; day: number; room: string; otherType?: boolean };
	let drag = $state<Drag | null>(null);
	let justDragged = false;
	let scroller: HTMLElement;

	const live = (s: Stay) => s.status === 'pending' || s.status === 'confirmed' || s.status === 'checked_in';
	const spanOf = (s: Stay): Span => ({ from: s.from, to: s.to });
	const nightsOf = (s: Span) => Math.round((Date.parse(s.to) - Date.parse(s.from)) / 86400000);

	function dayAt(x: number) {
		const r = scroller.querySelector('.head .day')!.getBoundingClientRect();
		return Math.max(0, Math.min(days.length - 1, Math.floor((x - r.left) / r.width)));
	}
	const roomAt = (x: number, y: number) => (document.elementsFromPoint(x, y).find((el) => el.matches('.row[data-room]')) as HTMLElement | undefined)?.dataset.room;
	const sameType = (a: string, stay: Stay) => rooms.find((r) => r.id === a)?.roomTypeId === stay.roomTypeId;

	const preview = $derived.by(() => {
		if (!drag) return null;
		if (drag.kind === 'create') return { room: drag.room, span: cellsToSpan(days, drag.a, drag.b), id: '' };
		const base = spanOf(drag.stay);
		const by = drag.day - drag.origin;
		return { room: drag.room, span: drag.kind === 'move' ? shift(base, by) : resizeEdge(base, drag.kind, by), id: drag.stay.id };
	});
	const clash = $derived(!!preview && stays.some((s) => live(s) && s.roomId === preview.room && s.id !== preview.id && s.from < preview.span.to && preview.span.from < s.to));

	// Nights before today cannot be booked or moved to. The end of a stay already in the house can still change.
	const past = $derived(!!preview && !!drag && drag.kind !== 'end' && preview.span.from < today);
	// A drop that cannot happen says why, so the bar never just springs back.
	const inHouse = $derived(!!drag && drag.kind !== 'create' && drag.kind !== 'end' && drag.stay.status === 'checked_in');
	const otherType = $derived(!!drag && drag.kind !== 'create' && !!drag.otherType);
	const refusal = $derived(inHouse ? t('calendar.dropInHouse') : otherType ? t('calendar.dropType') : past ? t('calendar.dropPast') : clash ? t('calendar.dropTaken') : '');

	function startCreate(e: PointerEvent, room: string, i: number) {
		if (e.button !== 0) return;
		drag = { kind: 'create', room, a: i, b: i };
	}
	function startBar(e: PointerEvent, s: Stay, p: Placement) {
		// Touch scrolls the grid, so a tap opens the booking and the panel changes the dates.
		if (e.button !== 0 || e.pointerType === 'touch' || !live(s) || !s.roomId) return;
		const edge = (e.target as HTMLElement).dataset?.edge;
		const kind = edge === 'start' && !p.cutLeft ? 'start' : edge === 'end' && !p.cutRight ? 'end' : 'move';
		const d = dayAt(e.clientX);
		drag = { kind, stay: s, origin: d, day: d, room: s.roomId };
		e.preventDefault();
	}
	function move(e: PointerEvent) {
		if (!drag) return;
		const d = dayAt(e.clientX);
		if (drag.kind === 'create') {
			if (d !== drag.b) drag = { ...drag, b: d };
			return;
		}
		const r = roomAt(e.clientX, e.clientY);
		const otherType = drag.kind === 'move' && !!r && !sameType(r, drag.stay);
		const room = drag.kind === 'move' && r && !otherType ? r : drag.room;
		if (d !== drag.day || room !== drag.room || otherType !== !!drag.otherType) drag = { ...drag, day: d, room, otherType };
	}
	function up() {
		const d = drag;
		const p = preview;
		const bad = refusal;
		drag = null;
		if (!d || !p) return;
		if (d.kind === 'create') {
			if (bad) toasts.show(bad);
			else onbook(p.room, p.span);
			return;
		}
		const s = d.stay;
		if (p.span.from === s.from && p.span.to === s.to && p.room === s.roomId && !d.otherType) return; // not moved: it was a click
		justDragged = true;
		setTimeout(() => (justDragged = false));
		if (bad) toasts.show(bad);
		else onchange(s, p.span, p.room);
	}
	function key(e: KeyboardEvent, s: Stay) {
		const dir = e.key === 'ArrowRight' ? 1 : e.key === 'ArrowLeft' ? -1 : 0;
		if (!dir || !live(s) || !s.roomId) return;
		if (e.altKey && s.status !== 'checked_in') {
			e.preventDefault();
			onchange(s, shift(spanOf(s), dir), s.roomId);
		} else if (e.shiftKey) {
			e.preventDefault();
			onchange(s, resizeEdge(spanOf(s), 'end', dir), s.roomId);
		}
	}
</script>

<svelte:window onpointermove={move} onpointerup={up} onpointercancel={() => (drag = null)} onkeydown={(e) => e.key === 'Escape' && (drag = null)} />

<!-- svelte-ignore a11y_no_noninteractive_tabindex -- a scrolling grid must be reachable by keyboard -->
<div class="scroll" class:busy={!!drag} role="region" aria-label={t('calendar.title')} tabindex="0" bind:this={scroller}>
	<div class="grid" style="--days: {days.length}">
		<div class="row head">
			<div class="label"></div>
			{#each days as d (d)}
				<button type="button" class="day" class:today={d === today} onclick={() => onday(d)} aria-label="{weekday(d)} {formatDay(d)}, new booking">
					<span>{weekday(d)}</span>
					<strong>{formatDay(d)}</strong>
				</button>
			{/each}
		</div>
		{#if free}
			<div class="row free" role="group" aria-label={t('calendar.freePerNight')}>
				<div class="label" title={t('calendar.freeNote')}><small>{t('calendar.freeShort')}</small></div>
				{#each free as n, i (i)}
					<div class="free-n" class:none={n === 0}>
						<HoverCard title={`${weekday(days[i])} ${formatDay(days[i])}`} badge={n === 0 ? t('calendar.full') : undefined} tone="danger" note={n === 0 ? t('calendar.noRoom') : undefined}
							lines={[{ label: t('calendar.freeShort'), value: String(n) }, { label: t('calendar.roomsTotal'), value: String(rooms.length) }]}>
							{#snippet trigger(attrs)}<button type="button" class="count" aria-label={t('calendar.freeCount', { date: formatDay(days[i]), n })} {...attrs}>{n}</button>{/snippet}
						</HoverCard>
					</div>
				{/each}
			</div>
		{/if}
		{#each sales as s (s.key)}
				<div class="row" role="group" aria-label={s.kind === 'hold' ? t('calendar.held', { name: s.name, n: s.unlinked }) : t('calendar.stopSell', { type: s.name })}>
					<div class="label"><small>{t(s.kind === 'hold' ? 'calendar.heldShort' : 'calendar.stopSellShort')}</small></div>
					<div class="slot" style="grid-column: {s.start + 2} / span {s.span}"><div class="block" class:hold={s.kind === 'hold'}>{s.kind === 'hold' ? t('calendar.held', { name: s.name, n: s.unlinked }) : t('calendar.stopSell', { type: s.name })}</div></div>
				</div>
			{/each}
			{#each groups as g (g.name)}
			<div class="group">
				<HoverCard title={g.name} lines={[{ label: t('calendar.typeRooms'), value: String(g.rooms.length) }, { label: t('calendar.typeFree'), value: String(freeTonight(g.rooms)) }]}>
					{#snippet trigger(attrs)}<button type="button" class="count" aria-label={t('calendar.typeLabel', { name: g.name, n: g.rooms.length })} {...attrs}>{g.name}</button>{/snippet}
				</HoverCard>
			</div>
			{#each g.rooms as room (room.id)}
				<div class="row" role="group" aria-label="Room {room.number}" data-room={room.id}>
					<div class="label"><strong>{room.number}</strong>{#if room.status !== 'clean'}<small class="dirty" title={status(room.status)}>{status(room.status)}</small>{/if}</div>
					{#each days as d, i (d)}
						<!-- svelte-ignore a11y_no_static_element_interactions -- booking by pointer is a shortcut; the day buttons and New booking do the same by keyboard -->
						<div class="cell" class:today={d === today} style="grid-column: {i + 2}" onpointerdown={(e) => startCreate(e, room.id, i)}></div>
					{/each}
					{#each blocks.filter((b) => b.roomId === room.id) as b (b.id)}
					{@const bp = overlapColumns(days, b.from, b.to)}
					{#if bp}<div class="slot" style="grid-column: {bp.start + 2} / span {bp.span}"><div class="block">{t('calendar.blocked', { reason: b.reason })}</div></div>{/if}
				{/each}
				{#each byRoom[room.id] ?? [] as { s, p } (s.id)}
						{#if p}
							<div class="slot" style="grid-column: {p.start + 2} / span {p.span}">
								<HoverCard
									title={s.guestName}
									badge={statusWords[s.status]}
									tone={tones[s.status]}
									lines={[
										{ label: t('panel.dates'), value: `${formatDay(s.from)} to ${formatDay(s.to)}` },
										{ label: t('panel.guests'), value: `${s.adults}${s.children ? ` + ${s.children}` : ''}` },
										{ label: t('panel.total'), value: formatMoney(s.total, s.currency) },
									...(s.balance ? [{ label: t('arrivals.balance'), value: formatMoney(s.balance, s.currency) }] : []),
										{ label: 'Code', value: s.code }
									]}
									note={unread.includes(s.reservationId) ? t('calendar.newNotes') : undefined}
								>
									{#snippet trigger(attrs)}
										<button
											type="button"
											class="bar {s.status}"
											class:cutLeft={p.cutLeft}
											class:cutRight={p.cutRight}
											class:editable={live(s)}
											class:dragging={drag && drag.kind !== 'create' && drag.stay.id === s.id}
											{...attrs}
											onclick={() => !justDragged && onpick(s)}
											onpointerdown={(e) => startBar(e, s, p)}
											onkeydown={(e) => key(e, s)}
										>
											{#if live(s) && !p.cutLeft && s.status !== 'checked_in'}<span class="grip start" data-edge="start" aria-hidden="true"></span>{/if}
											{#if p.cutLeft}<span class="more" role="img" aria-label={t('calendar.continuesBefore')}><Icon name="left" /></span>{/if}
											<span class="name">{s.guestName}</span>
											{#if unread.includes(s.reservationId)}<span class="dot" role="img" aria-label={t('calendar.newNotes')} title={t('calendar.newNotes')}></span>{/if}
											{#if p.cutRight}<span class="more" role="img" aria-label={t('calendar.continuesAfter')}><Icon name="right" /></span>{/if}
											{#if live(s) && !p.cutRight}<span class="grip end" data-edge="end" aria-hidden="true"></span>{/if}
										</button>
									{/snippet}
								</HoverCard>
							</div>
						{/if}
					{/each}
					{#if preview && preview.room === room.id}
						{@const gp = overlapColumns(days, preview.span.from, preview.span.to)}
						{#if gp}
							<div class="ghost" class:bad={!!refusal} style="grid-column: {gp.start + 2} / span {gp.span}" aria-hidden="true">{nightsOf(preview.span)} {nightsOf(preview.span) === 1 ? 'night' : 'nights'}</div>
						{/if}
					{/if}
				</div>
			{/each}
		{/each}
	</div>
</div>
{#if unread.length}<p class="legend"><span class="dot"></span>{t('calendar.dotLegend')}</p>{/if}

<style>
	.scroll {
		overflow-x: auto;
		max-block-size: 80dvh; /* the board scrolls inside, so the date row can stay on top */
		border: var(--border-width) solid var(--color-border);
		border-radius: var(--radius-lg);
		background: var(--color-surface);
	}
	.scroll.busy {
		cursor: grabbing;
		user-select: none;
	}
	.grid {
		min-inline-size: calc(var(--calendar-room-col) + var(--days) * var(--calendar-day-col));
	}
	.row {
		display: grid;
		grid-template-columns: var(--calendar-room-col) repeat(var(--days), minmax(var(--calendar-day-col), 1fr));
		min-block-size: var(--calendar-row-height);
		position: relative;
		border-block-end: var(--border-width) solid var(--color-divider);
	}
	.label {
		grid-column: 1;
		flex-wrap: wrap;
		position: sticky;
		inset-inline-start: 0;
		z-index: var(--layer-raised);
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: var(--gap-tight);
		padding-inline: var(--space-3);
		background: var(--color-surface);
		border-inline-end: var(--border-width) solid var(--color-divider);
		font: var(--font-control);
	}
	small {
		font: var(--font-caption);
		color: var(--color-text-muted);
	}
	small.dirty { white-space: nowrap; overflow: hidden; text-overflow: ellipsis; min-inline-size: 0; color: var(--color-status-warning-fg); /* a long status stays on one line, the full word is in the title */ }
	.head {
		position: sticky;
		inset-block-start: 0;
		z-index: calc(var(--layer-raised) + 1);
		background: var(--color-surface-muted);
	}
	.free { background: var(--color-surface-muted); }
	.free-n { display: flex; align-items: center; justify-content: center; font: var(--font-caption); color: var(--color-text-muted); }
	.count { border: 0; background: none; padding: 0; font: inherit; color: inherit; cursor: default; min-block-size: var(--control-height); min-inline-size: var(--control-height); }
	.count:focus-visible { outline: var(--border-width-strong) solid var(--color-focus); outline-offset: var(--border-width-strong); border-radius: var(--radius-sm, var(--radius-card)); }
	.free-n.none { color: var(--color-status-danger-fg); font-weight: var(--font-weight-semibold); }
	.day {
		display: flex;
		flex-direction: column;
		align-items: center;
		justify-content: center;
		border: 0;
		background: transparent;
		color: var(--color-text-subtle);
		font: var(--font-caption);
		cursor: pointer;
	}
	/* Longer languages (Vietnamese "12 thg 12") keep the date on one line; the column grows from its minimum. */
	.day {
		padding-inline: var(--space-1);
	}
	.day strong,
	.day span {
		white-space: nowrap;
	}
	.day strong {
		font: var(--font-caption);
		font-weight: var(--font-weight-semibold);
		color: var(--color-text);
	}
	.day:focus-visible {
		outline: var(--border-width-strong) solid var(--color-focus);
		outline-offset: calc(-1 * var(--border-width-strong));
	}
	.cell {
		grid-row: 1;
		border-inline-start: var(--border-width) solid var(--color-divider);
		cursor: cell;
	}
	.today {
		background: var(--color-action-wash);
	}
	.group {
		padding: var(--space-1) var(--space-3);
		background: var(--color-surface-muted);
		font: var(--font-label);
		color: var(--color-text-subtle);
	}
	.block {
		flex: 1;
		min-inline-size: 0;
		display: flex;
		align-items: center;
		padding-inline: var(--space-2);
		border-radius: var(--radius-sm);
		background: var(--color-status-neutral-bg);
		color: var(--color-status-neutral-fg);
		font: var(--font-caption);
		white-space: nowrap;
		overflow: hidden;
		text-overflow: ellipsis;
	}
	.block.hold { background: var(--color-status-info-bg); color: var(--color-status-info-fg); }
	.slot {
		grid-row: 1;
		min-inline-size: 0;
		padding: var(--space-1);
		display: flex;
	}
	/* The hover card wraps the bar in an inline box; the bar has to fill all the nights of the stay. */
	.slot :global(.anchor) {
		flex: 1;
		display: flex;
		min-inline-size: 0;
	}
	.bar {
		position: relative;
		flex: 1;
		min-inline-size: 0;
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: var(--gap-tight);
		padding-inline: var(--space-2);
		border: 0;
		border-radius: var(--radius-sm);
		font: var(--font-caption);
		text-align: start;
		cursor: pointer;
		background: var(--color-status-info-bg);
		color: var(--color-status-info-fg);
	}
	.bar.editable {
		cursor: grab;
	}
	.bar.dragging {
		opacity: 0.4;
	}
	.bar.checked_in {
		background: var(--color-status-success-bg);
		color: var(--color-status-success-fg);
	}
	.bar.pending {
		background: var(--color-status-warning-bg);
		color: var(--color-status-warning-fg);
	}
	.bar.checked_out,
	.bar.cancelled {
		background: var(--color-status-neutral-bg);
		color: var(--color-status-neutral-fg);
	}
	.bar.cutLeft {
		border-start-start-radius: 0;
		border-end-start-radius: 0;
	}
	.bar.cutRight {
		border-start-end-radius: 0;
		border-end-end-radius: 0;
	}
	.bar:focus-visible {
		outline: var(--border-width-strong) solid var(--color-focus);
		outline-offset: var(--border-width-strong);
	}
	.grip {
		position: absolute;
		inset-block: 0;
		inline-size: var(--space-4);
		cursor: ew-resize;
	}
	.grip.start {
		inset-inline-start: 0;
	}
	.grip.end {
		inset-inline-end: 0;
	}
	.grip::after {
		content: '';
		position: absolute;
		inset-block: var(--space-2);
		inset-inline-start: calc(50% - var(--border-width-strong) / 2);
		inline-size: var(--border-width-strong);
		background: currentColor;
		opacity: 0;
	}
	@media (hover: hover) {
		.bar:hover .grip::after {
			opacity: 0.5;
		}
	}
	.ghost {
		grid-row: 1;
		z-index: var(--layer-raised);
		margin: var(--space-1);
		display: flex;
		align-items: center;
		justify-content: center;
		border: var(--border-width-strong) dashed var(--color-action);
		border-radius: var(--radius-sm);
		background: var(--color-action-wash);
		color: var(--color-action-ink);
		font: var(--font-caption);
		pointer-events: none;
	}
	.ghost.bad {
		border-color: var(--color-status-danger-dot);
		background: var(--color-status-danger-bg);
		color: var(--color-status-danger-fg);
	}
	.more {
		display: inline-flex;
		flex: none;
	}
	.name {
		flex: 1;
		min-inline-size: 0;
		/* a one-night bar is 72 px wide: the name takes two lines before it is cut, so "Pia Novak" is not "Pia No..." */
		display: -webkit-box;
		-webkit-box-orient: vertical;
		-webkit-line-clamp: 2;
		line-clamp: 2;
		overflow: hidden;
		overflow-wrap: anywhere;
		line-height: 1.15;
	}
	.legend {
		display: flex;
		align-items: center;
		gap: var(--gap-related);
		margin: var(--gap-related) 0 0;
		font: var(--font-caption);
		color: var(--color-text-muted);
	}
	.dot {
		flex: none;
		inline-size: var(--dot-size);
		block-size: var(--dot-size);
		border-radius: var(--radius-full);
		background: var(--color-status-danger-dot);
	}
</style>
