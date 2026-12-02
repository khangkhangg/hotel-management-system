<script lang="ts">
	import { t } from '#lib/i18n.ts';
	import { homeFor, homeName } from '#lib/nav.ts';
	import { session } from '#lib/session.svelte.ts';
	import Button from '#lib/ui/Button.svelte';
	import PageHeader from '#lib/ui/PageHeader.svelte';

	const role = $derived(session.effectiveRole ?? 'manager');
</script>

<svelte:head><title>{t('notFound.title')} · {t('app.name')}</title></svelte:head>

<PageHeader title={t('notFound.title')} note={t('notFound.help')} />
<p><Button href={homeFor(role)}>{t('access.goHome', { screen: homeName(role) })}</Button></p>
