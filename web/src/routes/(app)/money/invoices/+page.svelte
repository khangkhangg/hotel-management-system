<script lang="ts">
		import { api, errorText } from '#lib/api.ts';
	import { formatDay } from '#lib/booking/dates.ts';
	import { hotelDay } from '#lib/format.ts';
	import { formatMoney } from '#lib/booking/money.ts';
	import { t } from '#lib/i18n.ts';
	import { session } from '#lib/session.svelte.ts';
	import Button from '#lib/ui/Button.svelte';
	import DataTable from '#lib/ui/DataTable.svelte';
	import EmptyState from '#lib/ui/EmptyState.svelte';
	import Field from '#lib/ui/Field.svelte';
	import FilterChips from '#lib/ui/FilterChips.svelte';
	import LoadState from '#lib/ui/LoadState.svelte';
	import PageHeader from '#lib/ui/PageHeader.svelte';
	import SearchBox from '#lib/ui/SearchBox.svelte';
	import Segmented from '#lib/ui/Segmented.svelte';
	import SidePanel from '#lib/ui/SidePanel.svelte';
	import StatusBadge from '#lib/ui/StatusBadge.svelte';
	import { toasts } from '#lib/ui/toast.svelte.ts';

	type Row = { id: string; folioId: string; billingPeriodId?: string; number: number; status: 'issued' | 'voided' | 'fixed' | 'refused'; code: string; buyerName: string; externalNumber: string; externalSeries: string; total: number; currency: string; issuedAt: string };

	let q = $state('');
	let term = $state('');
	let status = $state('');
	let rows = $state<Row[]>([]);
	let loaded = $state(false);
	let message = $state('');
	let sellerOpen = $state(false);
	let saving = $state(false);
	type Detail = Row & { replacedBy: number; voidReason: string; refusedReason: string; buyerTaxCode: string; buyerAddress: string };
	let shown = $state<Detail | null>(null);
	let shownOpen = $state(false);
	const canFix = $derived(shown?.status === 'issued' && (session.effectiveRole === 'owner' || session.effectiveRole === 'manager'));

	async function show(r: Row) {
		message = '';
		try {
			shown = await api.get<Detail>(`/api/invoices/${r.id}`);
			buyer = { name: shown.buyerName, taxCode: shown.buyerTaxCode, address: shown.buyerAddress };
			sendError = '';
			shownOpen = true;
		} catch (e) {
			message = errorText(e);
		}
	}
	// A refused attempt is sent again with the buyer fixed; the provider's answer says what to fix.
	let buyer = $state({ name: '', taxCode: '', address: '' });
	let sending = $state(false);
	let sendError = $state('');
	const sendWhy = $derived(buyer.name.trim() ? '' : t('invoices.needsName'));

	async function sendAgain(event: SubmitEvent) {
		event.preventDefault();
		if (!shown || sendWhy) return;
		sending = true;
		sendError = '';
		try {
			await api.post(`/api/folios/${shown.folioId}/invoice`, { buyerName: buyer.name.trim(), buyerTaxCode: buyer.taxCode.trim(), buyerAddress: buyer.address.trim(), externalNumber: '', externalSeries: '', billingPeriodId: shown.billingPeriodId });
			shownOpen = false;
			toasts.show(t('invoices.sentAgain'));
			await load();
		} catch (e) {
			sendError = errorText(e);
			await load(); // a refusal is kept as the newest attempt, so the panel shows its answer
			const again = rows.find((x) => x.status === 'refused' && x.folioId === shown?.folioId && x.billingPeriodId === shown?.billingPeriodId);
			if (again && again.id !== shown.id) shown = await api.get<Detail>(`/api/invoices/${again.id}`).catch(() => shown);
		} finally {
			sending = false;
		}
	}

	let seller = $state({ legalName: '', taxCode: '', address: '', vatPercent: '8' });

	const canConfigure = $derived(session.effectiveRole === 'owner');
	const chips = $derived([...(term ? [{ id: 'q', label: `“${term}”` }] : []), ...(status ? [{ id: 'status', label: t(`invoices.status.${status}`) }] : [])]);

	async function load() {
		message = '';
		try {
			rows = await api.get<Row[]>(`/api/invoices?q=${encodeURIComponent(term)}&status=${status}`);
			loaded = true;
		} catch (e) {
			message = errorText(e);
		}
	}

	$effect(() => {
		term;
		status;
		void load();
	});

	async function openSeller() {
		try {
			const s = await api.get<{ legalName: string; taxCode: string; address: string; vatPercent: number }>('/api/invoice-settings');
			seller = { ...s, vatPercent: String(s.vatPercent) };
			sellerOpen = true;
		} catch (e) {
			message = errorText(e);
		}
	}

	async function saveSeller(event: SubmitEvent) {
		event.preventDefault();
		saving = true;
		try {
			await api.put('/api/invoice-settings', { ...seller, vatPercent: Number(seller.vatPercent) });
			sellerOpen = false;
			toasts.show(t('invoices.sellerSaved'));
		} catch (e) {
			message = errorText(e);
		} finally {
			saving = false;
		}
	}

	const columns = $derived([
		{ id: 'number', label: t('invoices.col.number'), value: (r: Row) => (r.number ? String(r.number).padStart(6, '0') : '-'), priority: 'main' as const },
		{ id: 'buyer', label: t('invoices.col.buyer'), value: (r: Row) => r.buyerName, priority: 'detail' as const },
		{ id: 'provider', label: t('invoices.col.provider'), value: (r: Row) => `${r.externalSeries} ${r.externalNumber}`.trim(), priority: 'extra' as const },
		{ id: 'stay', label: t('invoices.col.stay'), value: (r: Row) => r.code, priority: 'extra' as const },
		{ id: 'issued', label: t('invoices.col.issued'), value: (r: Row) => formatDay(hotelDay(r.issuedAt)), priority: 'extra' as const },
		{ id: 'total', label: t('invoices.col.total'), value: (r: Row) => formatMoney(r.total, r.currency), priority: 'detail' as const, align: 'end' as const },
		{ id: 'status', label: t('invoices.col.status'), value: (r: Row) => t(`invoices.status.${r.status}`), priority: 'status' as const }
	]);
</script>

<svelte:head><title>{t('invoices.title')} · {t('app.name')}</title></svelte:head>

<PageHeader title={t('invoices.title')} note={t('invoices.note')}>
	{#snippet primary()}{#if canConfigure}<Button variant="secondary" onclick={openSeller}>{t('invoices.seller')}</Button>{/if}{/snippet}
</PageHeader>

<div class="filters"><Segmented
	options={[
		{ id: '', label: t('invoices.status.all') },
		{ id: 'issued', label: t('invoices.status.issued') },
		{ id: 'voided', label: t('invoices.status.voided') },
			{ id: 'fixed', label: t('invoices.status.fixed') },
			{ id: 'refused', label: t('invoices.status.refused') }
	]}
	bind:value={status}
/>
	<SearchBox label={t('invoices.search')} bind:value={q} onsearch={(v) => (term = v.trim())} /></div>

	<FilterChips {chips} onremove={(id) => (id === 'q' ? ((q = ''), (term = '')) : (status = ''))} onclear={() => ((q = ''), (term = ''), (status = ''))} />

<LoadState {loaded} {message} what={t('invoices.title')} onretry={load} />

{#if loaded}
	<DataTable label={t('invoices.title')} {rows} {columns} rowKey={(r) => r.id} onopen={show}>
		{#snippet cell(row, column)}
			{#if column.id === 'status'}<StatusBadge tone={row.status === 'issued' ? 'success' : row.status === 'refused' ? 'danger' : 'neutral'}>{column.value(row)}</StatusBadge>{:else}{column.value(row)}{/if}
		{/snippet}
		{#snippet empty()}
			<EmptyState title={term || status ? t('invoices.noMatchTitle') : t('invoices.emptyTitle')} text={term || status ? t('invoices.noMatch') : t('invoices.emptyText')} />
		{/snippet}
	</DataTable>
{/if}

<SidePanel title={shown ? (shown.status === 'refused' ? t('invoices.refusedTitle') : t('invoices.panelTitle', { number: String(shown.number).padStart(6, '0') })) : ''} bind:open={shownOpen} dirty={shown?.status === 'refused' && buyer.name + buyer.taxCode + buyer.address !== shown.buyerName + shown.buyerTaxCode + shown.buyerAddress}>
	{#if shown}
		<dl class="facts">
			<dt>{t('invoices.col.status')}</dt><dd>{t(`invoices.status.${shown.status}`)}</dd>
			<dt>{t('invoices.col.buyer')}</dt><dd>{shown.buyerName}</dd>
			<dt>{t('invoices.col.stay')}</dt><dd>{shown.code}</dd>
			<dt>{t('invoices.col.issued')}</dt><dd>{formatDay(hotelDay(shown.issuedAt))}</dd>
			<dt>{t('invoices.col.total')}</dt><dd>{formatMoney(shown.total, shown.currency)}</dd>
		</dl>
		{#if shown.status === 'fixed'}<p class="muted">{t('invoices.replacedBy', { number: String(shown.replacedBy).padStart(6, '0') })}</p>{/if}
		{#if shown.status === 'voided'}<p class="muted">{t('invoices.voidReason', { reason: shown.voidReason })}</p>{/if}
		{#if shown.status === 'refused'}
			<p class="muted">{t('invoices.refusedAnswer', { reason: shown.refusedReason || '-' })}</p>
			<form id="refused-form" class="form" onsubmit={sendAgain}>
				<Field label={t('invoice.buyerName')} bind:value={buyer.name} autocomplete="organization" maxlength={200} />
				<Field label={t('invoice.buyerTaxCode')} bind:value={buyer.taxCode} inputmode="numeric" />
				<Field label={t('invoice.buyerAddress')} bind:value={buyer.address} autocomplete="street-address" maxlength={300} />
				<p class="muted">{t('invoices.sendEffect', { total: formatMoney(shown.total, shown.currency) })}</p>
				{#if sendError}<p class="notice danger" role="alert">{sendError}</p>{/if}
			</form>
		{/if}
	{/if}
	{#snippet actions()}
		{#if shown?.status === 'refused'}
			{#if sendWhy}<small class="muted">{sendWhy}</small>{/if}
			<Button type="submit" form="refused-form" disabled={!!sendWhy || sending}>{t('invoices.sendAgain')}</Button>
		{:else if shown}
			<Button href="/money/invoices/{shown.id}/print">{t('invoices.openPrint')}</Button>
			{#if canFix}<Button href="/money/invoices/{shown.id}/print" variant="secondary">{t('invoices.fix')}</Button>{/if}
		{/if}
	{/snippet}
</SidePanel>

<SidePanel title={t('invoices.seller')} bind:open={sellerOpen}>
	<form id="seller-form" class="form" onsubmit={saveSeller}>
		<p class="muted">{t('invoices.sellerNote')}</p>
		<Field label={t('invoices.legalName')} bind:value={seller.legalName} autocomplete="organization" />
		<Field label={t('invoices.taxCode')} bind:value={seller.taxCode} inputmode="numeric" />
		<Field label={t('invoices.address')} bind:value={seller.address} autocomplete="street-address" />
		<Field label={t('invoices.vatPercent')} bind:value={seller.vatPercent} inputmode="numeric" unit="%" />
		{#if message}<p class="notice danger" role="alert">{message}</p>{/if}
	</form>
	{#snippet actions()}
		{#if !seller.legalName.trim() || !seller.taxCode.trim() || !seller.address.trim()}<small class="muted">{t('invoices.sellerWhy')}</small>{/if}
		<Button type="submit" form="seller-form" disabled={saving || !seller.legalName.trim() || !seller.taxCode.trim() || !seller.address.trim()}>{t('invoices.sellerSave')}</Button>
	{/snippet}
</SidePanel>

<style>
	p {
		margin: 0;
	}
	.filters {
		display: flex;
		flex-wrap: wrap;
		gap: var(--gap-related);
	}
	.muted {
		color: var(--color-text-muted);
		overflow-wrap: anywhere;
	}
	.facts {
		display: grid;
		grid-template-columns: var(--label-width) 1fr;
		gap: var(--space-1) var(--gap-group);
		margin: 0;
	}
	.facts dt {
		color: var(--color-text-muted);
	}
	.facts dd {
		margin: 0;
	}
	.form {
		display: flex;
		flex-direction: column;
		gap: var(--gap-group);
	}
</style>
