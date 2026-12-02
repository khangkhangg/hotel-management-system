<script lang="ts">
	import ArrivalSettings from '#lib/setup/ArrivalSettings.svelte';
	import PageHeader from '#lib/ui/PageHeader.svelte';
	import { t } from '#lib/i18n.ts';
</script>

<svelte:head><title>{t('arrival.title')} · {t('app.name')}</title></svelte:head>
<PageHeader title={t('arrival.title')} />
<ArrivalSettings />
