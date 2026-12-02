<script lang="ts">
	import { t, locale, locales, offered, setLocale } from '#lib/i18n.ts';
	import Select from '#lib/ui/Select.svelte';

	const options = offered().map((l) => ({ id: l.code, label: l.name }));
	const draft = !locales.find((l) => l.code === locale)?.reviewed;
</script>

<Select label={t('shell.language')} {options} value={locale} onchange={setLocale} />
{#if draft}<p class="note">{t('shell.machineDraft')}</p>{/if}

<style>
	.note {
		font: var(--font-label);
		color: var(--color-text-subtle);
	}
</style>
