<script lang="ts">
	// What a guest wants to know before booking: times, cancelling, payment and taxes. Only the facts the hotel has set.
	import Icon, { type IconName } from '#lib/ui/Icon.svelte';
	import type { Booking } from '../../booking.svelte.ts';
	import { cancellationTerms } from '../../cancellation.ts';
	import { hoursText } from '../../visit.ts';

	let { b }: { b: Booking } = $props();

	const times = $derived(hoursText(b.info.checkIn, b.info.visit?.checkOut ?? ''));
	// One line per distinct rule, so a hotel with two rates does not show the same sentence twice.
	const rules = $derived([...new Set(b.info.ratePlans.filter((p) => !p.monthly).map((p) => b.t(cancellationTerms(p).key, cancellationTerms(p).params)))]);
	const facts = $derived(
		(
			[
				['key', 'guest.facts.times', [times.checkIn && b.t('guest.checkin.time', { time: times.checkIn }), times.checkOut && b.t('guest.checkout.time', { time: times.checkOut })].filter(Boolean)],
				['calendar', 'guest.cancelling', rules],
				['card', 'guest.paying', b.info.payments.length ? [b.info.payments.map((k) => b.t(`guest.pay.${k}`)).join(', ')] : []],
				['tag', 'guest.taxes', b.info.legal.vatPercent ? [b.t('guest.vatIncluded', { rate: b.info.legal.vatPercent })] : []]
			] as [IconName, string, string[]][]
		).filter(([, , lines]) => lines.length)
	);
</script>

{#if facts.length}
	<section class="facts" data-part="facts" aria-label={b.t('guest.beforeYouBook')}>
		<h2>{b.t('guest.beforeYouBook')}</h2>
		<ul class="grid" data-count={facts.length}>
			{#each facts as [icon, label, lines] (label)}
				<li>
					<span class="mark"><Icon name={icon} /></span>
					<div class="text">
						<h3>{b.t(label)}</h3>
						{#each lines as line (line)}<p dir="auto">{line}</p>{/each}
					</div>
				</li>
			{/each}
		</ul>
	</section>
{/if}

<style>
	.facts {
		display: flex;
		flex-direction: column;
		gap: var(--space-4);
		text-align: start;
	}
	h2 {
		margin: 0;
		font: var(--bottom-heading);
	}
	/* The 1px gap shows the grid background as the rules between facts. */
	.grid {
		display: grid;
		grid-template-columns: minmax(0, 1fr);
		gap: var(--border-width);
		margin: 0;
		padding: 0;
		list-style: none;
		border: var(--border-width) solid var(--color-border);
		border-radius: var(--radius-md);
		background: var(--color-border);
		overflow: hidden;
	}
	li {
		display: flex;
		align-items: flex-start;
		gap: var(--space-4);
		padding: var(--space-4) var(--space-6);
		background: var(--color-surface);
	}
	.mark {
		display: grid;
		place-items: center;
		flex: none;
		inline-size: var(--control-height);
		block-size: var(--control-height);
		border-radius: var(--radius-full);
		background: var(--color-surface-muted);
		color: var(--color-action-ink);
	}
	.text {
		display: flex;
		flex-direction: column;
		gap: var(--space-1);
		min-inline-size: 0;
	}
	h3 {
		margin: 0;
		font: var(--font-control);
	}
	p {
		margin: 0;
		color: var(--color-text-muted);
		font: var(--font-body);
		overflow-wrap: anywhere;
	}
	@media (min-width: 640px) {
		.grid {
			grid-template-columns: repeat(2, minmax(0, 1fr));
		}
		li:last-child:nth-child(odd) {
			grid-column: 1 / -1;
		}
	}
	@media (min-width: 1024px) {
		.grid[data-count='3'] {
			grid-template-columns: repeat(3, minmax(0, 1fr));
		}
	}
</style>
