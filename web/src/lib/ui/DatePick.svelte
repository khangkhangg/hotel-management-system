<script lang="ts">
	import DateField from '#lib/registration/DateField.svelte';
	import { locale, t } from '#lib/i18n.ts';
	import { session } from '#lib/session.svelte.ts';

	// A staff date: day, month and year selects like the guest forms, so it reads the same in every browser.
	let { label, value = $bindable(''), error }: { label: string; value?: string; error?: string } = $props();
	const year = $derived(Number(session.today.slice(0, 4)));
	const words = (key: string) => t(key.replace('reg.', 'date.'));
</script>

<DateField {label} {error} {locale} t={words} from={year - 1} to={year + 2} bind:value />
