<script lang="ts">
	import { untrack } from 'svelte';
	import Select from '#lib/ui/Select.svelte';

	// A date as day, month name and year, so it reads the same in every browser and language (a native date box follows the browser).
	type Props = { label: string; value?: string; locale: string; from: number; to: number; t: (key: string) => string; error?: string };
	let { label, value = $bindable(''), locale, from, to, t, error }: Props = $props();

	const pad = (n: string) => n.padStart(2, '0');
	let y = $state(value.slice(0, 4));
	let m = $state(String(Number(value.slice(5, 7)) || ''));
	let d = $state(String(Number(value.slice(8, 10)) || ''));

	const blank = (key: string) => ({ id: '', label: t(key) });
	const upto = $derived(new Date(Date.UTC(Number(y) || 2000, Number(m) || 1, 0)).getUTCDate());
	const days = $derived([blank('reg.day'), ...Array.from({ length: 31 }, (_, i) => ({ id: String(i + 1), label: String(i + 1) }))]);
	const months = $derived([blank('reg.month'), ...Array.from({ length: 12 }, (_, i) => ({ id: String(i + 1), label: new Intl.DateTimeFormat(locale, { month: 'long', timeZone: 'UTC' }).format(new Date(Date.UTC(2000, i, 1))) }))]);
	const years = $derived([blank('reg.year'), ...Array.from({ length: Math.abs(to - from) + 1 }, (_, i) => String(from <= to ? from + i : from - i)).map((id) => ({ id, label: id }))]);
	const joined = $derived(y && m && d && Number(d) <= upto ? `${y}-${pad(m)}-${pad(d)}` : '');

	$effect(() => {
		value = joined;
	});
	// The record was emptied or filled from outside (a new person, a loaded form).
	$effect(() => {
		const v = value;
		untrack(() => {
			if (!v && joined) y = m = d = '';
			else if (v && v !== joined) {
				y = v.slice(0, 4);
				m = String(Number(v.slice(5, 7)));
				d = String(Number(v.slice(8, 10)));
			}
		});
	});
</script>

<fieldset>
	<legend>{label}</legend>
	<Select label={t('reg.day')} hideLabel options={days} bind:value={d} invalid={!!error} />
	<Select label={t('reg.month')} hideLabel options={months} bind:value={m} invalid={!!error} />
	<Select label={t('reg.year')} hideLabel options={years} bind:value={y} invalid={!!error} />
{#if error}<p class="error">{error}</p>{/if}
</fieldset>

<style>
	/* A whole row, so each select has room for its Day, Month or Year word. */
	fieldset {
		grid-column: 1 / -1;
		display: grid;
		grid-template-columns: minmax(max-content, 1fr) minmax(0, 2fr) minmax(max-content, 1.4fr);
		gap: var(--gap-related);
		min-inline-size: 0;
		margin: 0;
		padding: 0;
		border: 0;
	}
	.error {
		grid-column: 1 / -1;
		margin: 0;
		font: var(--font-caption);
		color: var(--color-status-danger-fg);
	}
	legend {
		padding: 0;
		margin-block-end: var(--gap-tight);
		font: var(--font-label);
		color: var(--color-text-subtle);
	}
	/* At 320 the three do not fit, so the year takes its own row. */
	@media (width < 360px) {
		fieldset { grid-template-columns: minmax(max-content, 1fr) minmax(0, 3fr); }
		fieldset > :global(div:last-of-type) { grid-column: 1 / -1; }
	}
</style>
