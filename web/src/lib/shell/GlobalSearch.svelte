<script lang="ts">
	import { tick } from 'svelte';
	import { api } from '#lib/api.ts';
	import { t } from '#lib/i18n.ts';
	import { shortcutState } from './shortcuts.svelte.ts';
	import SearchBox from '#lib/ui/SearchBox.svelte';
	import Button from '#lib/ui/Button.svelte';
	import { formatDay } from '#lib/booking/dates.ts';

	type Hit = { id: string; guestName: string; code: string; status: string; from: string; to: string };
	type Props = { onpick: (id: string) => void; onopen?: (href: string) => void; guests?: boolean; rooms?: boolean; delay?: number };
	let { onpick, onopen, guests = false, rooms = false, delay }: Props = $props();
	let hits = $state<Hit[]>([]);
	let people = $state<{ id: string; name: string }[]>([]);
	let found = $state<{ id: string; number: string }[]>([]);
	let asked = $state(false);
	let query = $state('');
	// On a narrow header the search is a button; opening it shows the box over the header.
	let open = $state(false);
	const words: Record<string, string> = { pending: 'Pending', confirmed: 'Confirmed', checked_in: 'Checked in', checked_out: 'Checked out', cancelled: 'Cancelled', no_show: 'No-show' };
	let wrap: HTMLDivElement;
	$effect(() => {
		if (shortcutState.search) {
			shortcutState.search = false;
			void reveal();
		}
	});

	async function search(q: string) {
		query = q.trim();
		asked = query !== '';
		const term = query;
		[hits, people, found] = await Promise.all([
			asked ? api.get<Hit[]>(`/api/reservations?q=${encodeURIComponent(term)}&limit=8`).catch(() => []) : [],
			asked && guests ? api.get<{ id: string; name: string }[]>(`/api/guests?q=${encodeURIComponent(term)}`).catch(() => []) : [],
			asked && rooms ? api.get<{ id: string; number: string }[]>('/api/rooms').then((l) => l.filter((r) => r.number.toLowerCase().includes(term.toLowerCase())), () => []) : []
		]);
	}
	function close() {
		hits = [];
		people = [];
		found = [];
		asked = false;
		open = false;
	}
	type Row = { key: string; who: string; meta?: string; state?: string; run: () => void };
	const groups = $derived.by(() => {
		const group = (id: 'guests' | 'bookings' | 'rooms', rows: Row[]) => ({ id, rows: rows.slice(0, 5) });
		const g = group('guests', people.map((p) => ({ key: p.id, who: p.name, run: () => onopen?.(`/guests?guest=${p.id}`) })));
		const b = group('bookings', hits.map((h) => ({ key: h.id, who: h.guestName, meta: `${h.code} · ${formatDay(h.from)} to ${formatDay(h.to)}`, state: words[h.status] ?? h.status, run: () => onpick(h.id) })));
		const r = group('rooms', found.map((x) => ({ key: x.id, who: t('search.room', { number: x.number }), run: () => onopen?.(`/rooms?room=${x.number}`) })));
		// digits are a room, a code or a phone number, letters are a name
		return (/^[\d\s+]+$/.test(query) ? [r, b, g] : [g, b, r]).filter((x) => x.rows.length);
	});
	const total = $derived(groups.reduce((n, g) => n + g.rows.length, 0));
	function pick(row: Row) {
		close();
		row.run();
	}
	// Slash jumps to the box, unless the person is already typing somewhere.
	async function reveal() {
		open = true;
		await tick();
		wrap.querySelector('input')?.focus();
	}
	function slash(e: KeyboardEvent) {
		const el = e.target as HTMLElement;
		if (e.key !== '/' || /^(input|textarea|select)$/i.test(el.tagName) || el.isContentEditable) return;
		e.preventDefault();
		reveal();
	}
	function enter(e: KeyboardEvent) {
		// The panel takes focus at once, so a default Enter would press its first button.
		if (e.key === 'Enter' && groups[0]) {
			e.preventDefault();
			pick(groups[0].rows[0]);
		}
		if (e.key === 'Escape') {
			close();
			// A hidden box must not keep the focus, or the slash key would be taken for typing in it.
			(e.target as HTMLElement).blur();
		}
	}
</script>

<svelte:window onkeydown={slash} />

<div class="global" data-open={open ? '' : undefined} bind:this={wrap} onkeydown={enter} role="presentation">
	<span class="trigger"><Button variant="quiet" icon="search" iconOnly onclick={reveal}>{t('search.open')}</Button></span>
	<div class="box">
	<SearchBox landmark={t('search.find')} label={t('search.global')} placeholder={t('search.hint')} onsearch={search} {delay} />
	</div>
	{#if asked}
		<div class="results">
			{#each groups as g (g.id)}
				{#if guests || rooms}<h2>{t(`search.${g.id}`, { n: g.rows.length })}</h2>{/if}
				<ul>
					{#each g.rows as row (row.key)}
						<li><button type="button" onclick={() => pick(row)}><span class="who">{row.who}</span>{#if row.meta}<span class="meta">{row.meta}</span><span class="state">{row.state}</span>{/if}</button></li>
					{/each}
				</ul>
			{:else}
				<p class="none">{t('search.noneFor', { q: query })}</p>
			{/each}
			{#if (guests || rooms) && total}<p class="none" role="status">{total === 1 ? t('search.oneResult') : t('search.results', { n: total })}</p>{/if}
		</div>
	{/if}
</div>

<style>
	.global { position: relative; flex: 1; max-inline-size: var(--form-width); }
	.trigger { display: none; }
	/* Design system, Screen sizes: below the desktop width the header search is an icon. */
	@media not all and (min-width: 1280px) {
		.global { flex: 0 0 auto; }
		.trigger { display: block; }
		.box { display: none; }
		.global[data-open] { position: fixed; inset-inline-start: var(--space-4); inset-inline-end: var(--space-4); inset-block-start: var(--space-2); max-inline-size: none; z-index: var(--layer-header); }
		.global[data-open] .trigger { display: none; }
		.global[data-open] .box { display: block; }
	}
	.results { position: absolute; inset-inline-start: 0; inline-size: max(100%, var(--form-width)); inset-block-start: 100%; margin: var(--space-1) 0 0; padding: var(--space-1); list-style: none; background: var(--color-surface); border: var(--border-width) solid var(--color-border); border-radius: var(--radius-control); z-index: var(--layer-header); }
	button { display: flex; flex-direction: column; inline-size: 100%; padding: var(--space-2) var(--space-3); border: 0; background: none; text-align: start; font: var(--font-body); color: var(--color-text); border-radius: var(--radius-control); cursor: pointer; }
	button:focus-visible { background: var(--color-action-wash); }
	@media (hover: hover) {
		button:hover { background: var(--color-action-wash); }
	}
	.who { font: var(--font-control); }
	.meta, .none, .state { color: var(--color-text-muted); font: var(--font-label); }
	.none { padding: var(--space-2) var(--space-3); }
	ul {
		margin: 0;
		padding: 0;
		list-style: none;
	}
	h2 {
		margin: 0;
		padding: var(--space-2) var(--space-3) 0;
		font: var(--font-label);
		color: var(--color-text-muted);
	}
	p.none {
		margin: 0;
	}
	/* under 360 px the search is a row in the More sheet */
	@media (max-width: 359px) {
		.global:not([data-open]) {
			display: contents;
		}
		.trigger {
			display: none;
		}
	}
</style>
