<script lang="ts">
	import { api } from '#lib/api.ts';
	import { t } from '#lib/i18n.ts';
	import SearchBox from '#lib/ui/SearchBox.svelte';

	type Hit = { id: string; guestName: string; code: string; status: string; from: string; to: string };
	let { onpick, delay }: { onpick: (id: string) => void; delay?: number } = $props();
	let hits = $state<Hit[]>([]);
	let asked = $state(false);
	let wrap: HTMLDivElement;

	async function search(q: string) {
		asked = q.trim() !== '';
		hits = asked ? await api.get<Hit[]>(`/api/reservations?q=${encodeURIComponent(q.trim())}&limit=8`).catch(() => []) : [];
	}
	function pick(id: string) {
		hits = [];
		asked = false;
		onpick(id);
	}
	// Slash jumps to the box, unless the person is already typing somewhere.
	function slash(e: KeyboardEvent) {
		const el = e.target as HTMLElement;
		if (e.key !== '/' || /^(input|textarea|select)$/i.test(el.tagName) || el.isContentEditable) return;
		e.preventDefault();
		wrap.querySelector('input')?.focus();
	}
	function enter(e: KeyboardEvent) {
		// The panel takes focus at once, so a default Enter would press its first button.
		if (e.key === 'Enter' && hits[0]) {
			e.preventDefault();
			pick(hits[0].id);
		}
		if (e.key === 'Escape') hits = [];
	}
</script>

<svelte:window onkeydown={slash} />

<div class="global" bind:this={wrap} onkeydown={enter} role="presentation">
	<SearchBox landmark={t('search.find')} label={t('search.global')} onsearch={search} {delay} />
	{#if asked}
		<ul class="results">
			{#each hits as h (h.id)}
				<li><button type="button" onclick={() => pick(h.id)}><span class="who">{h.guestName}</span><span class="meta">{h.code} · {h.from} to {h.to}</span></button></li>
			{:else}
				<li class="none">{t('search.none')}</li>
			{/each}
		</ul>
	{/if}
</div>

<style>
	.global { position: relative; flex: 1; max-inline-size: var(--form-width); }
	.results { position: absolute; inset-inline: 0; inset-block-start: 100%; margin: var(--space-1) 0 0; padding: var(--space-1); list-style: none; background: var(--color-surface); border: var(--border-width) solid var(--color-border); border-radius: var(--radius-control); z-index: var(--layer-header); }
	button { display: flex; flex-direction: column; inline-size: 100%; padding: var(--space-2) var(--space-3); border: 0; background: none; text-align: start; font: var(--font-body); color: var(--color-text); border-radius: var(--radius-control); cursor: pointer; }
	button:focus-visible { background: var(--color-action-wash); }
	@media (hover: hover) {
		button:hover { background: var(--color-action-wash); }
	}
	.who { font: var(--font-control); }
	.meta, .none { color: var(--color-text-muted); font: var(--font-label); }
	.none { padding: var(--space-2) var(--space-3); }
</style>
