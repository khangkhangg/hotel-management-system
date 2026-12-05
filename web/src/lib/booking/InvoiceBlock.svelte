<script lang="ts">
	import { api, errorText } from '#lib/api.ts';
	import { t } from '#lib/i18n.ts';
	import { session } from '#lib/session.svelte.ts';
	import Button from '#lib/ui/Button.svelte';
	import Dialog from '#lib/ui/Dialog.svelte';
	import Field from '#lib/ui/Field.svelte';
	import PanelSection from '#lib/ui/PanelSection.svelte';
	import SidePanel from '#lib/ui/SidePanel.svelte';
	import StatusBadge from '#lib/ui/StatusBadge.svelte';
	import { toasts } from '#lib/ui/toast.svelte.ts';
	import { formatMoney } from './money.ts';

	type Invoice = { id: string; number: number; externalNumber: string; externalSeries: string; total: number };
	type Props = { folioId: string; balance: number; total: number; currency: string; guestName: string; billingPeriodId?: string };

	let { folioId, balance, total, currency, guestName, billingPeriodId }: Props = $props();

	let invoice = $state<Invoice | null>(null);
	let justIssued = $state(false);
	let issuing = $state(false);
	let voiding = $state(false);
	let message = $state('');
	let saving = $state(false);
	let vatPercent = $state(0);
	let buyerName = $state('');
	let buyerTaxCode = $state('');
	let buyerAddress = $state('');
	let externalNumber = $state('');
	let externalSeries = $state('');
	let manual = $state(true);
	let reason = $state('');

	const canVoid = $derived(session.effectiveRole === 'owner' || session.effectiveRole === 'manager');
	const settled = $derived(balance <= 0 && total > 0);
	const ready = $derived(buyerName.trim() !== '' && (!manual || externalNumber.trim() !== ''));

	async function load() {
		invoice = (await api.get<{ invoice: Invoice | null }>(`/api/folios/${folioId}/invoice${billingPeriodId ? `?billingPeriodId=${billingPeriodId}` : ''}`)).invoice;
	}

	$effect(() => {
		folioId;
		justIssued = false;
		void load().catch((e) => (message = errorText(e)));
	});

	async function openForm() {
		message = '';
		buyerName = guestName;
		buyerTaxCode = buyerAddress = externalNumber = externalSeries = '';
		try {
			const s = await api.get<{ vatPercent: number; provider: string; legalName?: string; taxCode?: string; address?: string }>('/api/invoice-settings');
			// The invoice cannot be made without these, so say so before the form opens, and who can set them.
			if (!s.legalName?.trim() || !s.taxCode?.trim() || !s.address?.trim()) {
				message = t(session.effectiveRole === 'owner' ? 'invoice.sellerMissingOwner' : 'invoice.sellerMissing');
				return;
			}
			vatPercent = s.vatPercent;
			manual = s.provider === 'manual';
			issuing = true;
		} catch (e) {
			message = errorText(e);
		}
	}

	async function issue(event: SubmitEvent) {
		event.preventDefault();
		saving = true;
		message = '';
		try {
			await api.post(`/api/folios/${folioId}/invoice`, { buyerName, buyerTaxCode, buyerAddress, externalNumber, externalSeries, billingPeriodId });
			issuing = false;
			justIssued = true;
			toasts.show(t('invoice.issued'));
			await load();
		} catch (e) {
			message = errorText(e);
		} finally {
			saving = false;
		}
	}

	async function voidIt() {
		try {
			await api.post(`/api/invoices/${invoice!.id}/void`, { reason });
			voiding = false;
			reason = '';
			toasts.show(t('invoice.voided'));
			await load();
		} catch (e) {
			message = errorText(e);
			voiding = false;
		}
	}
</script>

<PanelSection title={t('invoice.title')}>
	{#if message && !issuing}<p class="notice danger" role="alert">{message}</p>{/if}
	{#if invoice}
		<dl class="facts">
			<dt>{t('invoice.number')}</dt>
			<dd>{String(invoice.number).padStart(6, '0')} <StatusBadge tone="success">{t('invoice.statusIssued')}</StatusBadge></dd>
			<dt>{t('invoice.providerNumber')}</dt>
			<dd>{invoice.externalSeries} {invoice.externalNumber}</dd>
			<dt>{t('invoice.total')}</dt>
			<dd>{formatMoney(invoice.total, currency)}</dd>
		</dl>
		<p class="row">
			<Button href={`/money/invoices/${invoice.id}/print`}>{justIssued ? t('invoice.print') : t('invoice.reprint')}</Button>
			{#if canVoid}<Button variant="quiet" onclick={() => (voiding = true)}>{t('invoice.void')}</Button>{/if}
		</p>
	{:else if settled}
		<Button variant="secondary" onclick={openForm}>{t('invoice.issue')}</Button>
	{:else}
		<p class="muted">{t(billingPeriodId ? 'invoice.needsMonthPayment' : 'invoice.needsPayment')}</p>
	{/if}
</PanelSection>

<SidePanel title={t('invoice.issue')} bind:open={issuing} dirty={buyerTaxCode + buyerAddress + externalNumber !== ''}>
	<form id="invoice-form" class="form" onsubmit={issue}>
		<p class="muted">{t('invoice.outside')}</p>
		<PanelSection title={t('invoice.buyer')}>
			<Field label={t('invoice.buyerName')} bind:value={buyerName} autocomplete="organization" />
			<Field label={t('invoice.buyerTaxCode')} bind:value={buyerTaxCode} inputmode="numeric" />
			<Field label={t('invoice.buyerAddress')} bind:value={buyerAddress} autocomplete="street-address" />
		</PanelSection>
		<PanelSection title={t('invoice.provider')}>
			{#if manual}
				<Field label={t('invoice.providerNumber')} bind:value={externalNumber} inputmode="numeric" />
				<Field label={t('invoice.series')} bind:value={externalSeries} />
			{/if}
		</PanelSection>
		<p class="due-line">{t('invoice.effect', { total: formatMoney(total, currency), vat: vatPercent })}</p>
		{#if message}<p class="notice danger" role="alert">{message}</p>{/if}
	</form>
	{#snippet actions()}
		<Button type="submit" form="invoice-form" disabled={!ready || saving}>{saving ? t('invoice.issuing') : t('invoice.issue')}</Button>
		{#if !ready}<small class="muted">{t('invoice.needsFields')}</small>{/if}
	{/snippet}
</SidePanel>

<Dialog title={t('invoice.voidTitle', { number: invoice ? String(invoice.number).padStart(6, '0') : '' })} bind:open={voiding}>
	<p>{t('invoice.voidBody')}</p>
	<Field label={t('invoice.voidReason')} bind:value={reason} maxlength={300} />
	{#if reason.trim() === ''}<small class="muted">{t('invoice.voidWhy')}</small>{/if}
	{#snippet actions()}
		<Button disabled={reason.trim() === ''} onclick={voidIt}>{t('invoice.void')}</Button>
		<Button variant="secondary" onclick={() => (voiding = false)}>{t('invoice.keep')}</Button>
	{/snippet}
</Dialog>

<style>
	p {
		margin: 0;
	}
	.form {
		display: flex;
		flex-direction: column;
		gap: var(--gap-group);
	}
	.facts {
		display: grid;
		grid-template-columns: var(--label-width) 1fr;
		gap: var(--space-2) var(--gap-group);
		margin: 0;
		font: var(--font-body);
	}
	.facts dt,
	.muted {
		color: var(--color-text-muted);
	}
	.facts dd {
		margin: 0;
	}
	.row {
		display: flex;
		flex-wrap: wrap;
		gap: var(--gap-related);
		padding-block-start: var(--space-2);
	}
	.due-line {
		font: var(--font-body-strong);
	}
</style>
