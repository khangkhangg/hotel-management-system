<script lang="ts">
	import { guestDay, type Monthly } from './monthly.ts';

	type Props = { monthly: Monthly; locale: string; money: (n: number) => string; t: (key: string, params?: Record<string, string | number>) => string };
	let { monthly: m, locale, money, t }: Props = $props();
	const day = (iso: string) => guestDay(iso, locale);
	const later = $derived(m.periods.slice(1));
</script>

<table>
	<caption>{t('monthly.today', { amount: money(m.today) })}</caption>
	<tbody>
		<tr><th scope="row">{t('monthly.firstBill')}</th><td>{money(m.periods[0].amount)}</td></tr>
		<tr><th scope="row">{t('monthly.depositLater')}</th><td>{money(m.deposit)}</td></tr>
	</tbody>
</table>
{#if later.length}
	<table>
		<caption>{t('monthly.later', { amount: money(m.stayCost - m.periods[0].amount) })}</caption>
		<thead><tr><th scope="col">{t('monthly.due')}</th><th scope="col">{t('monthly.amount')}</th></tr></thead>
		<tbody>
			{#each later as p (p.from)}<tr><th scope="row">{day(p.dueOn)}</th><td>{money(p.amount)}</td></tr>{/each}
		</tbody>
	</table>
{/if}
<p><strong>{t('monthly.stayCost', { amount: money(m.stayCost) })}</strong></p>
<p>{t('monthly.depositSeparate', { amount: money(m.deposit), count: m.depositReturnDays })}</p>
{#each m.extras as x (x.name)}<p class="muted">{t('monthly.extra', { name: x.name, price: money(x.price) })}</p>{/each}
{#if m.includes}<p class="muted">{t('monthly.included', { list: m.includes })}</p>{/if}
{#if m.model === 'mini_apartment'}<p class="muted">{t('monthly.meters')}</p>{/if}
<ul>
	<li>{t(`monthly.cancel.${m.lateCancelCost}`, { count: m.freeCancelDays })}</li>
	<li>{t('monthly.noticeRule', { count: m.noticeDays })}</li>
	{#if m.lateFee}<li>{t('monthly.lateFee', { fee: money(m.lateFee), count: m.graceDays })}</li>{/if}
	{#if m.lateFeePercent}<li>{t('monthly.lateFeePercent', { percent: m.lateFeePercent, count: m.graceDays })}</li>{/if}
</ul>

<style>
	table {
		inline-size: 100%;
		border-collapse: collapse;
	}
	caption,
	th {
		text-align: start;
		font-weight: normal;
	}
	caption {
		font: var(--font-body-strong);
	}
	td,
	thead th:last-child {
		text-align: end;
	}
	p {
		margin: 0;
	}
	ul {
		margin: 0;
		padding-inline-start: var(--space-4);
	}
	.muted {
		color: var(--color-text-muted);
	}
</style>
