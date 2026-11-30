<script lang="ts">
	import { t } from '#lib/i18n.ts';
	import EmptyState from '#lib/ui/EmptyState.svelte';
	import PageHeader from '#lib/ui/PageHeader.svelte';
</script>

<svelte:head><title>{t('meals.orders.title')} · {t('app.name')}</title></svelte:head>

<PageHeader title={t('meals.orders.title')} />
<EmptyState title={t('meals.orders.empty')} text={t('meals.orders.emptyText')} />
