<script lang="ts">
	import KioskSettings from '#lib/kiosk-staff/KioskSettings.svelte';
	import PageHeader from '#lib/ui/PageHeader.svelte';
	import { t } from '#lib/i18n.ts';
</script>

<svelte:head><title>{t('selfcheckin.title')} · {t('app.name')}</title></svelte:head>
<PageHeader title={t('selfcheckin.title')} />
<KioskSettings />
