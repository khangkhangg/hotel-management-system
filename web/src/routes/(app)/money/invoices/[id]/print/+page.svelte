<script lang="ts">
	import { page } from '$app/state';
	import { api, errorText } from '#lib/api.ts';
	import { formatDay } from '#lib/booking/dates.ts';
	import { formatMoney } from '#lib/booking/money.ts';
	import { t } from '#lib/i18n.ts';
	import Button from '#lib/ui/Button.svelte';
	import LoadState from '#lib/ui/LoadState.svelte';
	import StatusBadge from '#lib/ui/StatusBadge.svelte';

	type Invoice = {
		number: number;
		status: 'issued' | 'voided';
		buyerName: string;
		buyerTaxCode: string;
		buyerAddress: string;
		seller: { legalName: string; taxCode: string; address: string };
		vatPercent: number;
		currency: string;
		lines: { description: string; quantity: number; amount: number; net: number; vat: number }[];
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

	const money = (n: number) => formatMoney(n, inv?.currency ?? 'USD');
</script>

<svelte:head><title>{t('invoices.printTitle')} · {t('app.name')}</title></svelte:head>

<LoadState loaded={inv !== null} {message} what={t('invoices.printTitle')} onretry={load} />

{#if inv}
		<div class="bar">
			<Button href="/money/invoices" variant="secondary">{t('invoices.back')}</Button>
			<Button onclick={() => window.print()}>{t('invoice.print')}</Button>
		</div>
		<article class="sheet">
			<header>
				<h1>{t('invoices.printTitle')} {String(inv.number).padStart(6, '0')}</h1>
				{#if inv.status === 'voided'}<StatusBadge tone="danger">{t('invoices.status.voided')}</StatusBadge>{/if}
			</header>
			{#if inv.status === 'voided'}<p>{t('invoices.voidReason', { reason: inv.voidReason })}</p>{/if}
			<dl class="facts">
				<dt>{t('invoices.col.issued')}</dt>
				<dd>{formatDay(inv.issuedAt.slice(0, 10))}</dd>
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
							<td>{line.description.replace(/\d{4}-\d{2}-\d{2}/g, (d) => formatDay(d))}</td>
							<td class="num">{line.quantity}</td>
							<td class="num">{money(line.net)}</td>
							<td class="num">{money(line.vat)}</td>
							<td class="num">{money(line.amount)}</td>
						</tr>
					{/each}
				</tbody>
				<tfoot>
					<tr><th scope="row" colspan="4">{t('invoices.print.netTotal')}</th><td class="num">{money(inv.net)}</td></tr>
					<tr><th scope="row" colspan="4">{t('invoices.print.vatTotal', { percent: inv.vatPercent })}</th><td class="num">{money(inv.vat)}</td></tr>
					<tr class="grand"><th scope="row" colspan="4">{t('invoices.col.total')}</th><td class="num">{money(inv.total)}</td></tr>
				</tfoot>
			</table>
		</article>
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
	.parties {
		display: grid;
		grid-template-columns: 1fr 1fr;
		gap: var(--gap-section);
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
	@media print {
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
