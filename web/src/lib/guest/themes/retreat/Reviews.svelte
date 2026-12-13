<script lang="ts">
	import Button from '#lib/ui/Button.svelte';
	import type { Booking } from '../../booking.svelte.ts';

	let { b }: { b: Booking } = $props();
	const reviews = $derived(b.info.reviews);
	const total = $derived(reviews.recent.length);
	let n = $state(0);
	const review = $derived(reviews.recent[n]);
	const turn = (by: number) => (n = (n + by + total) % total);
</script>

<section class="reviews" data-part="reviews">
	<h2>{b.t('guest.reviews')}{b.t('guest.comma')}{b.t('guest.reviewRating', { rating: reviews.average })} · {b.t('guest.reviewsCount', { count: reviews.count })}</h2>
	{#if review}
		<figure aria-live="polite">
			<blockquote dir="auto">{review.comment}</blockquote>
			<figcaption>
				<strong>{review.name}</strong> {b.t('guest.reviewRating', { rating: review.rating })}
				{#if review.reply}<p dir="auto"><strong>{b.t('guest.hotelReply')}</strong> <bdi>{review.reply}</bdi></p>{/if}
			</figcaption>
		</figure>
		{#if total > 1}
			<div class="turn">
				<Button variant="secondary" icon={b.dir === 'rtl' ? 'right' : 'left'} iconOnly onclick={() => turn(-1)}>{b.t('guest.review.previous')}</Button>
				<span>{b.t('guest.review.of', { n: n + 1, total })}</span>
				<Button variant="secondary" icon={b.dir === 'rtl' ? 'left' : 'right'} iconOnly onclick={() => turn(1)}>{b.t('guest.review.next')}</Button>
			</div>
		{/if}
	{/if}
</section>

<style>
	.reviews {
		max-inline-size: 800px;
		margin: 88px auto;
		padding-inline: 16px;
		text-align: center;
	}
	h2 {
		margin-block-end: 24px;
		font: var(--font-input);
	}
	figure {
		margin: 0 0 24px;
	}
	blockquote {
		margin: 0 0 12px;
		font: italic 500 32px/40px var(--retreat-display);
		overflow-wrap: anywhere;
	}
	p {
		margin-block-start: 12px;
	}
	.turn {
		display: flex;
		justify-content: center;
		align-items: center;
		gap: 24px;
	}
	@media (min-width: 1024px) {
		.reviews {
			margin-block: 160px;
		}
		blockquote {
			font-size: 48px;
			line-height: 56px;
		}
	}
</style>
