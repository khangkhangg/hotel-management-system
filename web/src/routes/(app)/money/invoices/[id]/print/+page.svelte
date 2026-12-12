<script lang="ts">
	import { page } from '$app/state';
	import { api, errorText } from '#lib/api.ts';
	import { formatDay } from '#lib/booking/dates.ts';
	import { hotelDay } from '#lib/format.ts';
	import { formatMoney } from '#lib/booking/money.ts';
	import { vatByRate } from '#lib/booking/vatRates.ts';
	import { t } from '#lib/i18n.ts';
	import Button from '#lib/ui/Button.svelte';
	import LoadState from '#lib/ui/LoadState.svelte';
	import Field from '#lib/ui/Field.svelte';
	import SidePanel from '#lib/ui/SidePanel.svelte';
	import { session } from '#lib/session.svelte.ts';
	import { toasts } from '#lib/ui/toast.svelte.ts';
	import HotelLogo from '#lib/shell/HotelLogo.svelte';
	import StatusBadge from '#lib/ui/StatusBadge.svelte';

	type Invoice = {
		number: number;
		status: 'issued' | 'voided' | 'fixed'; replacedBy: number;
		buyerName: string;
		buyerTaxCode: string;
		buyerAddress: string;
		seller: { legalName: string; taxCode: string; address: string };
		vatPercent: number;
		currency: string;
		lines: { description: string; quantity: number; amount: number; net: number; vat: number; vatPercent: number }[];
		net: number;
		vat: number;
		total: number;
		externalNumber: string;
		externalSeries: string;
		voidReason: string;
		issuedAt: string;
	};

	let inv = $state<Invoice | null>(null);
	let message = $state('');

	async function load() {
		message = '';
		try {
			inv = await api.get<Invoice>(`/api/invoices/${page.params.id}`);
		} catch (e) {
			message = errorText(e);
		}
	}

	$effect(() => {
		void load();
	});

	const canFix = $derived(
		inv?.status === 'issued' && (session.effectiveRole === 'owner' || session.effectiveRole === 'manager')
	);
	let fixing = $state(false);
	let saving = $state(false);
	let manual = $state(true);
	let fix = $state({ buyerName: '', buyerTaxCode: '', buyerAddress: '', externalNumber: '', externalSeries: '' });
	const ready = $derived(fix.buyerName.trim() !== '' && (!manual || fix.externalNumber.trim() !== ''));

	async function openFix() {
		if (!inv) return;
		message = '';
		fix = { buyerName: inv.buyerName, buyerTaxCode: inv.buyerTaxCode, buyerAddress: inv.buyerAddress, externalNumber: '', externalSeries: '' };
		try {
			manual = (await api.get<{ provider: string }>('/api/invoice-settings')).provider === 'manual';
			fixing = true;
		} catch (e) {
			message = errorText(e);
		}
	}

	async function saveFix(event: SubmitEvent) {
		event.preventDefault();
		saving = true;
		message = '';
		try {
			await api.post(`/api/invoices/${page.params.id}/fix`, fix);
			fixing = false;
			toasts.show(t('invoices.fixed'));
			await load();
		} catch (e) {
			message = errorText(e);
		} finally {
			saving = false;
		}
	}

	const money = (n: number) => formatMoney(n, inv?.currency ?? session.currency);
</script>

<svelte:head><title>{t('invoices.printTitle')} · {t('app.name')}</title></svelte:head>

<LoadState loaded={inv !== null} {message} what={t('invoices.printTitle')} onretry={load} />

{#if inv}
		<div class="bar">
			<Button href="/money/invoices" variant="secondary">{t('invoices.back')}</Button>
			<Button onclick={() => window.print()}>{t('invoice.print')}</Button>
			{#if canFix}<Button variant="secondary" onclick={openFix}>{t('invoices.fix')}</Button>{/if}
		</div>
		{#if message && !fixing}<p class="notice danger" role="alert">{message}</p>{/if}
		<article class="sheet">
			<header>
				<HotelLogo />
				<h1>{t('invoices.printTitle')} {String(inv.number).padStart(6, '0')}</h1>
				{#if inv.status === 'voided'}<StatusBadge tone="danger">{t('invoices.status.voided')}</StatusBadge>{/if}
				{#if inv.status === 'fixed'}<StatusBadge tone="neutral">{t('invoices.status.fixed')}</StatusBadge>{/if}
			</header>
			{#if inv.status === 'fixed'}<p>{t('invoices.replacedBy', { number: String(inv.replacedBy).padStart(6, '0') })}</p>{/if}
			{#if inv.status === 'voided'}<p>{t('invoices.voidReason', { reason: inv.voidReason })}</p>{/if}
			<dl class="facts">
				<dt>{t('invoices.col.issued')}</dt>
				<dd>{formatDay(hotelDay(inv.issuedAt))}</dd>
				<dt>{t('invoices.col.provider')}</dt>
				<dd>{inv.externalSeries} {inv.externalNumber}</dd>
			</dl>
			<div class="parties">
				<section aria-label={t('invoices.sellerLabel')}>
					<h2>{t('invoices.sellerLabel')}</h2>
					<p><strong>{inv.seller.legalName}</strong></p>
					<p>{t('invoices.taxCode')}: {inv.seller.taxCode}</p>
					<p>{inv.seller.address}</p>
				</section>
				<section aria-label={t('invoice.buyer')}>
					<h2>{t('invoice.buyer')}</h2>
					<p><strong>{inv.buyerName}</strong></p>
					{#if inv.buyerTaxCode}<p>{t('invoices.taxCode')}: {inv.buyerTaxCode}</p>{/if}
					{#if inv.buyerAddress}<p>{inv.buyerAddress}</p>{/if}
				</section>
			</div>
			<div class="scroll">
			<table>
				<thead>
					<tr>
						<th scope="col">{t('invoices.print.description')}</th>
						<th scope="col" class="num">{t('invoices.print.quantity')}</th>
						<th scope="col" class="num">{t('invoices.print.net')}</th>
						<th scope="col" class="num">{t('invoices.print.vat')}</th>
						<th scope="col" class="num">{t('invoices.col.total')}</th>
					</tr>
				</thead>
				<tbody>
					{#each inv.lines as line}
						<tr>
							<td class="desc">{line.description.replace(/\d{4}-\d{2}-\d{2}/g, (d) => formatDay(d))}</td>
							<td class="num" data-label={t('invoices.print.quantity')}>{line.quantity}</td>
							<td class="num" data-label={t('invoices.print.net')}>{money(line.net)}</td>
							<td class="num" data-label={t('invoices.print.vat')}>{money(line.vat)}</td>
							<td class="num" data-label={t('invoices.col.total')}>{money(line.amount)}</td>
						</tr>
					{/each}
				</tbody>
				<tfoot>
					<tr><th scope="row" colspan="4">{t('invoices.print.netTotal')}</th><td class="num">{money(inv.net)}</td></tr>
					{#each vatByRate(inv.lines, inv.vatPercent) as r (r.percent)}
						<tr><th scope="row" colspan="4">{t('invoices.print.vatTotal', { percent: r.percent })}</th><td class="num">{money(r.vat)}</td></tr>
					{/each}
					<tr class="grand"><th scope="row" colspan="4">{t('invoices.col.total')}</th><td class="num">{money(inv.total)}</td></tr>
				</tfoot>
			</table>
			</div>
		</article>

	<SidePanel title={t('invoices.fix')} bind:open={fixing}>
		<form id="fix-form" class="form" onsubmit={saveFix}>
			<p class="muted">{t('invoices.fixNote', { number: String(inv.number).padStart(6, '0') })}</p>
			<Field label={t('invoice.buyerName')} bind:value={fix.buyerName} autocomplete="organization" />
			<Field label={t('invoice.buyerTaxCode')} bind:value={fix.buyerTaxCode} inputmode="numeric" />
			<Field label={t('invoice.buyerAddress')} bind:value={fix.buyerAddress} autocomplete="street-address" />
			{#if manual}
				<Field label={t('invoice.providerNumber')} bind:value={fix.externalNumber} inputmode="numeric" />
				<Field label={t('invoice.series')} bind:value={fix.externalSeries} />
			{/if}
			{#if message}<p class="notice danger" role="alert">{message}</p>{/if}
		</form>
		{#snippet actions()}
			{#if !ready}<small class="muted">{t(manual ? 'invoice.needsFields' : 'invoices.needsName')}</small>{/if}
			<Button type="submit" form="fix-form" disabled={!ready || saving}>{t('invoices.fixSend')}</Button>
		{/snippet}
	</SidePanel>
{/if}

<style>
	@page {
		size: A4;
		margin: 15mm;
	}
	p,
	h1,
	h2 {
		margin: 0;
	}
	.form {
		display: flex;
		flex-direction: column;
		gap: var(--gap-group);
	}

	.muted {
		margin: 0;
		color: var(--color-text-muted);
	}

	.bar {
		display: flex;
		flex-wrap: wrap;
		gap: var(--gap-related);
	}
	.sheet {
		display: flex;
		flex-direction: column;
		gap: var(--gap-section);
		padding: var(--space-6);
		background: var(--color-surface);
		border: var(--border-width) solid var(--color-border);
		border-radius: var(--radius-card);
		font: var(--font-body);
		color: var(--color-text);
	}
	header {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: var(--gap-related);
	}
	h1 {
		font: var(--font-heading);
	}
	h2 {
		font: var(--font-body-strong);
		color: var(--color-text-muted);
	}
	.facts {
		display: grid;
		grid-template-columns: minmax(var(--label-width), max-content) 1fr;
		gap: var(--space-1) var(--gap-group);
		margin: 0;
	}
	.facts dt {
		color: var(--color-text-muted);
	}
	.facts dd {
		margin: 0;
	}
	.parties {
		display: grid;
		grid-template-columns: 1fr 1fr;
		gap: var(--gap-section);
	}
	/* A wide table scrolls in its own box on a phone; the page does not. */
	.scroll {
		overflow-x: auto;
	}

	table {
		inline-size: 100%;
		border-collapse: collapse;
		font-variant-numeric: tabular-nums;
	}
	th,
	td {
		padding: var(--space-2) var(--space-3);
		text-align: start;
		border-block-end: var(--border-width) solid var(--color-divider);
	}
	.num {
		text-align: end;
	}
	.grand th,
	.grand td {
		font-weight: var(--font-weight-semibold);
	}
	/* On a phone each line is a small block, so no column is cut off; on paper it stays a table. */
	@media screen and (width < 640px) {
		.parties {
			grid-template-columns: 1fr;
		}
		thead {
			position: absolute;
			inline-size: var(--border-width);
			block-size: var(--border-width);
			overflow: hidden;
			clip-path: inset(50%);
		}
		table,
		tbody,
		tfoot {
			display: block;
		}
		tbody tr {
			display: grid;
			gap: var(--space-1);
			padding-block: var(--space-2);
			border-block-end: var(--border-width) solid var(--color-divider);
		}
		tfoot tr {
			display: flex;
			justify-content: space-between;
			gap: var(--gap-group);
		}
		tbody td,
		tfoot th,
		tfoot td {
			padding: var(--space-1) 0;
			border: 0;
		}
		td.desc {
			font: var(--font-body-strong);
		}
		td.num[data-label] {
			display: flex;
			justify-content: space-between;
			gap: var(--gap-group);
			color: var(--color-text-muted);
		}
		td.num[data-label]::before {
			content: attr(data-label);
		}
	}
	@media print {
		.scroll {
			overflow: visible;
		}

		/* The shell's own rules are more specific than these, so only !important wins on paper. */
		:global(.sidebar, .topbar, .bottom, .tabbar, .toaster, .banner) {
			display: none !important;
		}
		:global(main) {
			padding: 0;
			max-inline-size: none;
		}
		.bar {
			display: none;
		}
		.sheet {
			padding: 0;
			border: none;
		}
	}
</style>
