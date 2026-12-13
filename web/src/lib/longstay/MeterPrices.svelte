<script lang="ts">
	import { api, errorText } from '#lib/api.ts';
	import { formatDay } from '#lib/booking/dates.ts';
	import { formatUnitPrice, parseUnitPrice } from '#lib/booking/money.ts';
	import { t } from '#lib/i18n.ts';
	import Button from '#lib/ui/Button.svelte';
	import DataTable from '#lib/ui/DataTable.svelte';
	import Field from '#lib/ui/Field.svelte';
	import LoadState from '#lib/ui/LoadState.svelte';
	import Section from '#lib/ui/Section.svelte';
	import SidePanel from '#lib/ui/SidePanel.svelte';
	import { toasts } from '#lib/ui/toast.svelte.ts';

	type Tariff = { kind: string; from: string; priceMilli: number };
	const meters = [{ kind: 'electricity', unit: 'kWh' }, { kind: 'water', unit: 'm3' }];

	let data = $state<{ currency: string; today: string; tariffs: Tariff[] } | null>(null);
	let message = $state('');
	let unfolded = $state<Record<string, boolean>>({});
	async function load() {
		message = '';
		try {
			data = await api.get('/api/tariffs');
		} catch (e) {
			message = errorText(e);
		}
	}
	$effect(() => void load());

	// Newest first, as the server sends them.
	const of = (kind: string) => data!.tariffs.filter((x) => x.kind === kind);
	const price = (x: Tariff) => formatUnitPrice(x.priceMilli, data!.currency);
	const now = (kind: string) => of(kind).find((x) => x.from <= data!.today);
	const later = (kind: string) => of(kind).filter((x) => x.from > data!.today);
	const earlier = (kind: string) => of(kind).filter((x) => x.from <= data!.today).slice(1);
	const until = (kind: string, x: Tariff) => of(kind)[of(kind).indexOf(x) - 1].from;

	let open = $state(false);
	let meter = $state(meters[0]);
	let text = $state('');
	let from = $state('');
	let problem = $state('');
	let busy = $state(false);
	const milli = $derived(data ? parseUnitPrice(text, data.currency) : null);
	function change(m: (typeof meters)[number]) {
		meter = m;
		text = problem = '';
		from = data!.today;
		open = true;
	}
	async function save(event: SubmitEvent) {
		event.preventDefault();
		busy = true;
		problem = '';
		try {
			await api.put('/api/tariffs', { kind: meter.kind, from, priceMilli: milli });
			open = false;
			toasts.show(t('meters.priceSaved'));
			await load();
		} catch (e) {
			problem = errorText(e);
		} finally {
			busy = false;
		}
	}
</script>

<Section title={t('meters.prices')} note={t('meters.pricedOn')}>
	<LoadState loaded={data !== null} {message} what={t('meters.prices')} onretry={load} />
	{#if data}
		<div class="meters">
			<DataTable
				label={t('meters.prices')}
				rows={meters}
				rowKey={(m) => m.kind}
				columns={[
					{ id: 'meter', label: t('meters.meter'), value: (m) => t(`meters.kind.${m.kind}`), priority: 'main' },
					{ id: 'price', label: t('meters.price'), value: () => '' },
					{ id: 'from', label: t('meters.from'), value: (m) => (now(m.kind) ? formatDay(now(m.kind)!.from) : '') },
					{ id: 'actions', label: t('staff.col.actions'), value: () => '', align: 'end', hideLabel: true }
				]}
			>
				{#snippet cell(m, column)}
					{#if column.id === 'price'}
						<span class="lines">
							{#if now(m.kind)}<span>{t('meters.per', { price: price(now(m.kind)!), unit: m.unit })}</span>{:else}<span>{t('meters.noPrice')}</span>{/if}
							{#each later(m.kind) as x (x.from)}<small>{t('meters.later', { day: formatDay(x.from), price: price(x) })}</small>{/each}
							{#each earlier(m.kind).slice(0, unfolded[m.kind] ? undefined : 3) as x (x.from)}<small>{t('meters.until', { day: formatDay(until(m.kind, x)), price: price(x) })}</small>{/each}
							{#if earlier(m.kind).length > 3 && !unfolded[m.kind]}<span><Button variant="quiet" onclick={() => (unfolded[m.kind] = true)}>{t('meters.more', { count: earlier(m.kind).length - 3 })}</Button></span>{/if}
						</span>
					{:else if column.id === 'actions'}
						<Button variant="secondary" onclick={() => change(m)}>{t('meters.change')} <span class="visually-hidden">{t(`meters.kind.${m.kind}`)}</span></Button>
					{:else}
						{column.value(m)}
					{/if}
				{/snippet}
			</DataTable>
		</div>
	{/if}
</Section>

<SidePanel title={t(`meters.priceOf.${meter.kind}`)} bind:open dirty={open && text !== ''}>
	{#if open}
		<form id="tariff-form" class="stack" onsubmit={save}>
			{#if problem}<p class="notice danger" role="alert">{problem}</p>{/if}
			<Field label={t('meters.priceIn', { unit: meter.unit, currency: data!.currency })} inputmode="decimal" bind:value={text} error={text && milli === null ? t('meters.badPrice') : undefined} />
			<Field label={t('meters.startsOn')} type="date" bind:value={from} />
			{#if milli !== null && from}<p>{t(`meters.effect.${meter.kind}`, { day: formatDay(from), price: formatUnitPrice(milli, data!.currency), unit: meter.unit })}</p>{/if}
		</form>
	{/if}
	{#snippet actions()}<Button type="submit" form="tariff-form" disabled={busy || milli === null || !from}>{t('meters.savePrice')}</Button>{/snippet}
</SidePanel>

<style>
	.lines {
		display: flex;
		flex-direction: column;
		align-items: flex-start;
		gap: var(--gap-tight);
	}
	small {
		color: var(--color-text-muted);
		font: var(--font-caption);
	}
	.stack {
		display: flex;
		flex-direction: column;
		gap: var(--gap-group);
	}
	/* a meter has one short button, so it stays beside the name and the price goes under both */
	@media (width < 640px) {
		.meters :global(.wrap tbody tr:has(td[data-action] .button:not(.icon-only)) td[data-priority][data-action]) {
			order: 0;
			grid-column: 2;
			grid-row: 1;
			padding-block-start: 0;
		}
	}
</style>
