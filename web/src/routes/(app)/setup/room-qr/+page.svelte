<script lang="ts">
	import { tick } from 'svelte';
	import { api, errorText } from '#lib/api.ts';
	import { t } from '#lib/i18n.ts';
	import { qrSvg, shortUrl } from '#lib/setup/roomqr.ts';
	import Button from '#lib/ui/Button.svelte';
	import LoadState from '#lib/ui/LoadState.svelte';
	import PageHeader from '#lib/ui/PageHeader.svelte';
	import SearchBox from '#lib/ui/SearchBox.svelte';
	import Section from '#lib/ui/Section.svelte';

	type Card = { roomId: string; number: string; code: string; url: string };

	let hotel = $state('');
	let rooms = $state<Card[]>([]);
	let loaded = $state(false);
	let message = $state('');
	// The cards that go to the printer: one room, or all of them.
	let printing = $state<string>('');
	let q = $state('');
	let all = $state(false);
	const found = $derived(rooms.filter((r) => r.number.toLowerCase().includes(q.trim().toLowerCase())));
	const listed = $derived(q.trim() || all ? found : found.slice(0, 12));

	async function load() {
		try {
			message = '';
			const r = await api.get<{ hotel: string; rooms: Card[] }>('/api/room-qr');
			hotel = r.hotel;
			rooms = r.rooms;
			loaded = true;
		} catch (e) {
			message = errorText(e);
		}
	}
	$effect(() => {
		load();
	});

	async function print(which: string) {
		printing = which;
		await tick();
		window.print();
		printing = '';
	}

	const cards = $derived(printing === 'all' ? rooms : rooms.filter((r) => r.roomId === printing));
</script>

<svelte:head><title>{t('roomqr.title')} · {t('app.name')}</title></svelte:head>

<div class="screen">
	<PageHeader title={t('roomqr.title')} note={t('roomqr.note')}>
		{#snippet primary()}<Button disabled={!rooms.length} onclick={() => print('all')}>{t('roomqr.printAll')}</Button>{/snippet}
	</PageHeader>
	<LoadState {loaded} {message} what={t('roomqr.title')} onretry={load} />
	{#if loaded && !message}
		<Section title={t('roomqr.rooms')}>
			{#if rooms.length === 0}
				<p class="muted">{t('roomqr.empty')}</p>
			{:else}
				{#if rooms.length > 12}<SearchBox label={t('roomqr.search')} bind:value={q} />{/if}
				<ul class="list">
					{#each listed as r (r.roomId)}
						<li class="item">
							<div class="qr" aria-hidden="true">{@html qrSvg(r.url)}</div>
							<div class="body">
								<strong>{t('roomqr.room', { number: r.number })}</strong>
								<span class="muted" dir="ltr">{shortUrl(r.url)}</span>
							</div>
							<Button variant="secondary" onclick={() => print(r.roomId)}>{t('roomqr.print')}</Button>
						</li>
					{/each}
				</ul>
				{#if !found.length}<p class="muted">{t('roomqr.none')}</p>{:else if listed.length < found.length}<Button variant="quiet" onclick={() => (all = true)}>{t('roomqr.showAll', { n: found.length })}</Button>{/if}
			{/if}
		</Section>
	{/if}
</div>

<div class="sheet" aria-hidden="true">
	{#each cards as r (r.roomId)}
		<article class="card">
			<h1>{hotel}</h1>
			<p class="room">{t('roomqr.room', { number: r.number })}</p>
			<div class="big">{@html qrSvg(r.url)}</div>
			<p class="scan">{t('roomqr.scan')}</p>
			<p class="url" dir="ltr">{shortUrl(r.url)}</p>
		</article>
	{/each}
</div>

<style>
	p,
	h1 {
		margin: 0;
	}
	.list {
		list-style: none;
		margin: 0;
		padding: 0;
		display: flex;
		flex-direction: column;
		gap: var(--gap-related);
	}
	.item {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: var(--space-4);
		padding-block: var(--space-2);
		border-block-end: var(--border-width) solid var(--color-border);
	}
	.qr {
		inline-size: calc(var(--space-8) * 2);
		block-size: calc(var(--space-8) * 2);
	}
	.body {
		display: flex;
		flex-direction: column;
		flex: 1;
		min-inline-size: calc(var(--space-8) * 5);
	}
	.muted {
		color: var(--color-text-muted);
		overflow-wrap: anywhere;
	}
	.sheet {
		display: none;
	}
	@media print {
		:global(body *) {
			visibility: hidden;
		}
		.screen {
			display: none !important;
		}
		.sheet,
		.sheet :global(*) {
			visibility: visible;
		}
		.sheet {
			display: block;
			position: absolute;
			inset: 0 auto auto 0;
		}
		@page {
			size: A6;
			margin: 0;
		}
		.card {
			box-sizing: border-box;
			inline-size: 105mm;
			block-size: 148mm;
			padding: 10mm;
			display: flex;
			flex-direction: column;
			align-items: center;
			justify-content: center;
			gap: 5mm;
			text-align: center;
			break-after: page;
			color: CanvasText;
			background: Canvas;
		}
		.card h1 {
			font-size: 18pt;
		}
		.room {
			font-size: 28pt;
			font-weight: 700;
		}
		.big {
			inline-size: 62mm;
			block-size: 62mm;
		}
		.scan {
			font-size: 11pt;
		}
		.url {
			font-size: 10pt;
			word-break: break-all;
		}
	}
</style>
