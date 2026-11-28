<script lang="ts">
	import { goto } from '$app/navigation';
	import BookingDialog from '#lib/booking/BookingDialog.svelte';
	import { session } from '#lib/session.svelte.ts';

	// The same form as on Calendar and Today, with an address of its own. Closing or saving goes back to the calendar.
	let open = $state(true);
	$effect(() => {
		if (!open) void goto('/calendar');
	});
</script>

<BookingDialog bind:open from={session.today} onsaved={() => goto('/calendar')} />
