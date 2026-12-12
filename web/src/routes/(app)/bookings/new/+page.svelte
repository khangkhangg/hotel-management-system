<script lang="ts">
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import BookingDialog from '#lib/booking/BookingDialog.svelte';
	import { session } from '#lib/session.svelte.ts';
	import { t } from '#lib/i18n.ts';
	import { api, errorText } from '#lib/api.ts';
	import { linkToGroup } from '#lib/booking/groupLink.ts';
	import { toasts } from '#lib/ui/toast.svelte.ts';

	// The same form as on Calendar and Today, with an address of its own. Closing or saving goes back to the calendar.
	let open = $state(true);
	const group = page.url.searchParams.get('group');
	let groupName = $state('');
	if (group) api.get<{ group: { name: string } }>(`/api/group-bookings/${group}`).then((d) => (groupName = d.group.name), () => {});
	async function saved(id: string) {
		if (group) await linkToGroup(api, group, id).catch((e) => toasts.show(errorText(e)));
		void goto('/calendar');
	}
	$effect(() => {
		if (!open) void goto('/calendar');
	});
</script>

<h1 class="visually-hidden">{t('booking.new')}</h1>
<BookingDialog bind:open from={page.url.searchParams.get('from') || session.today} to={page.url.searchParams.get('to') || ''} roomTypeId={page.url.searchParams.get('roomType') || ''} {groupName} onsaved={saved} />
