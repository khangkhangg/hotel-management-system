<script lang="ts">
	import { t, locale, locales, offered, setLocale } from '#lib/i18n.ts';
	import Select from '#lib/ui/Select.svelte';

	import { api } from '#lib/api.ts';
	// The account keeps the choice; a failed save still switches this browser.
	const choose = async (code: string) => {
		await api.put('/api/me/locale', { locale: code }).catch(() => {});
		setLocale(code);
	};
	const options =offered().map((l) => ({ id: l.code, label: l.name }));
	const draft = !locales.find((l) => l.code === locale)?.reviewed;
</script>

<Select label={t('shell.language')} {options} value={locale} onchange={choose} />
{#if draft}<p class="note">{t('shell.machineDraft')}</p>{/if}

<style>
	.note {
		font: var(--font-label);
		color: var(--color-text-subtle);
	}
</style>
