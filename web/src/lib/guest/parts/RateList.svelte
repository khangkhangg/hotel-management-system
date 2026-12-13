<script lang="ts">
	import Button from '#lib/ui/Button.svelte';
	import type { Booking } from '../booking.svelte.ts';
	import { cancellationTerms } from '../cancellation.ts';
	import type { RoomCard } from '../cards.ts';
	import { allergenLine, mealWhen } from '../offers.ts';
	import { plainDates } from '../monthly.ts';
	import { vatLine } from '../stay.ts';
	import type { RatePlan } from '../types.ts';

	let { b, card, collapsed = false }: { b: Booking; card: RoomCard; collapsed?: boolean } = $props();
	const rule = (plan: RatePlan) => b.t(cancellationTerms(plan).key, cancellationTerms(plan).params);
	const cheapest = (offers: { total: number }[]) => Math.min(...offers.map((o) => o.total));
	const totals = $derived(card.plans.flatMap(({ quote: q }) => (q && !q.soldOut && !q.monthly ? [q.total] : [])));
	const low = $derived(Math.min(...totals));
	const lowText = $derived(b.nights > 1 ? `${b.money(Math.round(low / b.nights))} ${b.t('guest.perNight')}` : b.money(low));
	const freeCancel = $derived(card.plans.some(({ plan }) => cancellationTerms(plan).key === 'guest.cancel.free'));
</script>

{#snippet list()}

<ul class="plain" data-part="rates" data-off={b.preview || undefined}>
	{#each card.plans as { plan, quote: q } (plan.id)}
		{@const m = q.monthly}
		<li data-part="rate">
			<div class="rate">
				<div class="what">
					{#if plan.name.trim().toLowerCase() !== card.type.name.trim().toLowerCase()}<h3 dir="auto">{b.planName(plan.name)}</h3>{/if}
					<p class="muted" data-rule>{m ? b.t(`monthly.cancel.${m.lateCancelCost}`, { count: m.freeCancelDays }) : rule(plan)}</p>
					{#if !m && q.lines.length > 1}
						<details class="nights">
							<summary>{b.t('guest.priceDetails')}</summary>
							<ul class="plain" data-part="breakdown">
								{#each q.lines as l, i (i)}<li><span>{plainDates(l.description, b.locale)}</span> <bdi>{b.money(l.amount)}</bdi></li>{/each}
							</ul>
						</details>
					{/if}
				</div>
				<div class="buy">
					{#if m}
						<p><strong>{m.model === 'all_in' ? b.t('monthly.forNights', { amount: b.money(m.stayCost), count: b.nights }) : b.t('monthly.fromMonth', { amount: b.money(m.rent + m.extras.reduce((sum, x) => sum + x.price, 0)) })}</strong> <span class="muted">{b.t('guest.withTaxes')}</span></p>
						{@const nightly = b.nightlyOf(card.type.id)}
						{#if m.model === 'all_in' && nightly > m.stayCost && nightly < Infinity}<p class="muted">{b.t('monthly.saving', { saving: b.money(nightly - m.stayCost), count: b.nights, amount: b.money(nightly) })}</p>{/if}
						<p>{b.t('monthly.todayLine', { amount: b.money(m.today), deposit: b.money(m.deposit) })}</p>
					{:else if !q.soldOut}
						<p><strong><bdi>{b.money(q.total)}</bdi></strong> <span class="muted">{b.nights > 1 ? `${b.t('guest.totalForNights', { count: b.nights })}${b.t('guest.comma')}` : ''}{b.t('guest.withTaxes')}</span></p>
						{#if b.nights > 1}<p class="muted">{b.t(q.total % b.nights ? 'guest.aboutPerNight' : 'guest.exactPerNight', { amount: b.money(Math.round(q.total / b.nights)) })}</p>{/if}
						{#if vatLine(b, q.total)}<p class="muted">{vatLine(b, q.total)}</p>{/if}
						{#if b.info.directSaving > 0}<p class="muted">{b.t('guest.directSaving', { percent: b.info.directSaving })}</p>{/if}
					{/if}
					{#if q.soldOut}
						<p class="muted">{b.t('guest.soldOut')}</p>
					{:else}
						<Button variant={m ? 'secondary' : 'primary'} onclick={() => b.select(card.type.id, plan.id)}>{b.t('guest.select')}</Button><p class="muted off">{b.t('guest.previewOff')}</p>
					{/if}
				</div>
			</div>
			{#if q.offers?.length}
				<details data-part="offers">
					<summary>{b.t('guest.withMeals', { count: q.offers.length, amount: b.money(cheapest(q.offers)) })}</summary>
					<ul class="plain">
						{#each q.offers as offer (offer.id)}
							<li class="rate" data-offer>
								<div class="what">
									<h4>{offer.name}</h4>
									{#if offer.description}<p>{offer.description}</p>{/if}
									<ul class="plain">
										{#each offer.meals as meal (meal.packageId + meal.date)}
											<li>
												{mealWhen(meal, b.locale, b.t)}
												{#each [...meal.dishes, ...meal.choices.flatMap((c) => c.dishes)] as d (d.id)}<br /><span class="muted">{d.name}: {allergenLine(d, b.locale, b.t)}</span>{/each}
												{#each meal.items as item (item)}<br /><span class="muted">{item}: {b.t('guest.offer.itemUnrecorded')}</span>{/each}
											</li>
										{/each}
									</ul>
									<p class="muted" data-rule>{rule(plan)}</p>
								</div>
								<div class="buy">
									<p><strong><bdi>{b.money(offer.total)}</bdi></strong> <span class="muted">{b.t('guest.withTaxes')}</span></p>
									<Button disabled={b.busy} onclick={() => b.select(card.type.id, plan.id, offer)}>{b.t('guest.offer.select', { name: offer.name })}</Button>
								</div>
							</li>
						{/each}
					</ul>
				</details>
			{/if}
		</li>
	{/each}
</ul>
{/snippet}

{#if card.soldOut}
	<!-- One answer for the room, outside any fold. When the notices already offer other dates, not twice. -->
	<div class="sold" data-part="rates">
		<p class="muted">{b.t('guest.soldOut')}</p>
		{#if !b.allSoldOut && !b.lastRoomGone}<Button variant="secondary" disabled={b.busy || b.preview} onclick={() => b.nextDates(card.type.id)}>{b.t('guest.nextDates')}</Button>{/if}
	</div>
{:else if collapsed}
	<details data-part="rates-fold">
		<summary>{totals.length ? b.t('guest.ratesFrom', { amount: lowText }) : b.t('guest.rates')}{#if freeCancel}<span class="muted"> · {b.t('guest.cancel.free')}</span>{/if}</summary>
		{@render list()}
	</details>
{:else}
	{@render list()}
{/if}

<style>
	[data-part='rate'] {
		padding-block-start: var(--space-3);
		border-block-start: var(--border-width) solid var(--color-border);
	}
	.rate {
		display: flex;
		flex-wrap: wrap;
		justify-content: space-between;
		gap: var(--space-4);
	}
	.nights li {
		display: flex;
		justify-content: space-between;
		gap: var(--space-4);
		font-size: var(--font-size-sm);
	}
	.what {
		flex: 1 1 var(--field-min);
	}
	.buy {
		display: flex;
		flex-direction: column;
		align-items: flex-end;
		gap: var(--gap-related);
		margin-inline-start: auto;
		text-align: end;
	}
	/* "with taxes" stays on the price's line. */
	.buy > p:has(> strong) {
		white-space: nowrap;
	}
	.off { display: none; }
</style>
