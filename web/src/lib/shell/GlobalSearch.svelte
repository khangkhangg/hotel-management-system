<script lang="ts">
	import { tick } from 'svelte';
	import { api } from '#lib/api.ts';
	import { t } from '#lib/i18n.ts';
	import SearchBox from '#lib/ui/SearchBox.svelte';
	import Button from '#lib/ui/Button.svelte';
	import { formatDay } from '#lib/booking/dates.ts';

	type Hit = { id: string; guestName: string; code: string; status: string; from: string; to: string };
	let { onpick, delay }: { onpick: (id: string) => void; delay?: number } = $props();
	let hits = $state<Hit[]>([]);
	let asked = $state(false);
	let query = $state('');
	// On a narrow header the search is a button; opening it shows the box over the header.
	let open = $state(false);
	const words: Record<string, string> = { pending: 'Pending', confirmed: 'Confirmed', checked_in: 'Checked in', checked_out: 'Checked out', cancelled: 'Cancelled', no_show: 'No-show' };
	let wrap: HTMLDivElement;

	async function search(q: string) {
		query = q.trim();
		asked = query !== '';
		hits = asked ? await api.get<Hit[]>(`/api/reservations?q=${encodeURIComponent(q.trim())}&limit=8`).catch(() => []) : [];
	}
	function pick(id: string) {
		hits = [];
		asked = false;
		open = false;
		onpick(id);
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
		if (e.key === 'Enter' && hits[0]) {
			e.preventDefault();
			pick(hits[0].id);
		}
		if (e.key === 'Escape') {
			hits = [];
			open = false;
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
		<ul class="results">
			{#each hits as h (h.id)}
				<li><button type="button" onclick={() => pick(h.id)}><span class="who">{h.guestName}</span><span class="meta">{h.code} · {formatDay(h.from)} to {formatDay(h.to)}</span><span class="state">{words[h.status] ?? h.status}</span></button></li>
			{:else}
				<li class="none">{t('search.noneFor', { q: query })}</li>
			{/each}
		</ul>
	{/if}
</div>

<style>
	.global { position: relative; flex: 1; max-inline-size: var(--form-width); }
	.trigger { display: none; }
	/* Design system, Screen sizes: below the desktop width the header search is an icon. */
	@media not all and (min-width: 1024px) {
		.global { flex: 0 0 auto; }
		.trigger { display: block; }
		.box { display: none; }
		.global[data-open] { position: fixed; inset-inline-start: calc(var(--rail-width) + var(--space-4)); inset-inline-end: var(--space-4); inset-block-start: var(--space-2); max-inline-size: none; z-index: var(--layer-header); }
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
</style>
