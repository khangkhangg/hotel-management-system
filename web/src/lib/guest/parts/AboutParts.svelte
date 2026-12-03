<script module lang="ts">
	// Themes that want their own order take the parts one by one.
	import Amenities from './about/Amenities.svelte';
	import Description from './about/Description.svelte';
	import Gallery from './about/Gallery.svelte';
	import AboutBottom from './about/AboutBottom.svelte';
import Policies from './about/Policies.svelte';
	import Reviews from './about/Reviews.svelte';
	import Times from './about/Times.svelte';
	import Visit from './about/Visit.svelte';

	export { AboutBottom, Amenities, Description, Gallery, Policies, Reviews, Times, Visit };
</script>

<script lang="ts">
	import type { Booking } from '../booking.svelte.ts';

	let { b }: { b: Booking } = $props();
	const any = $derived(!!(b.siteText('tagline') || b.siteText('description') || b.policyItems.length || b.info.site.amenities.length || b.info.site.photos.length || b.info.reviews.count || b.info.address || b.info.legal.phone));
</script>

{#if any}
	<section class="stack" data-part="about" aria-label={b.t('guest.about')}>
		<Description {b} />
		<Gallery {b} />
		<Amenities {b} />
		<Reviews {b} />
		<AboutBottom {b} />
	</section>
{/if}
