<script lang="ts">
	import { api, errorText } from '#lib/api.ts';
	import { t } from '#lib/i18n.ts';
	import Button from '#lib/ui/Button.svelte';
	import LoadState from '#lib/ui/LoadState.svelte';
	import Section from '#lib/ui/Section.svelte';

	type Occasion = { reservationId: string; packageId: string; date: string; name: string; time: string; room: string; guest: string; setupNote: string; owner: string; done: boolean };
	type Day = { portions: { slot: string; portions: number }[]; occasions: Occasion[] };

	let day = $state<Day | null>(null);
	let message = $state('');
	let saving = $state(false);
	const open = $derived(day?.occasions?.filter((o) => !o.done) ?? []);

	async function load() {
		try {
			message = '';
			day = await api.get<Day>('/api/meals/today');
		} catch (e) {
			message = errorText(e);
		}
	}
	load();

	async function done(o: Occasion) {
		saving = true;
		try {
			await api.post('/api/meals/occasions/done', { reservationId: o.reservationId, packageId: o.packageId, date: o.date });
			await load();
		} catch (e) {
			message = errorText(e);
		} finally {
			saving = false;
		}
	}
</script>

{#if !day}
	<LoadState loaded={false} {message} what={t('meals.today.title')} onretry={load} rows={1} />
{:else if day.portions?.length || day.occasions?.length}
	<Section title={t('meals.today.title')}>
		{#if message}<p class="error" role="alert">{message}</p>{/if}
		<div class="line">
			{#each day.portions ?? [] as p (p.slot)}<span>{t('meals.today.portions', { slot: t(`meals.slot.${p.slot}`), n: p.portions })}</span>{/each}
			<a href="/meals">{t('meals.today.open')}</a>
		</div>
		{#if open.length}
			<ul>
				{#each open as o (o.reservationId + o.packageId)}
					<li>
						<div class="what">
							<span>{t(o.owner ? 'meals.today.reminderFor' : 'meals.today.reminder', { owner: o.owner, who: [o.room, o.guest].filter(Boolean).join(', '), name: o.name, time: o.time })}</span>
							{#if o.setupNote}<small>{o.setupNote}</small>{/if}
						</div>
						<Button variant="secondary" disabled={saving} onclick={() => done(o)}>{t('meals.today.done')}<span class="visually-hidden"> {o.room || o.guest}</span></Button>
					</li>
				{/each}
			</ul>
		{/if}
	</Section>
{/if}

<style>
	.line,
	li {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: var(--gap-related);
	}
	.line a {
		display: inline-flex;
		align-items: center;
		min-block-size: var(--control-height);
		margin-inline-start: auto;
	}
	ul {
		margin: 0;
		padding: 0;
		list-style: none;
	}
	li {
		justify-content: space-between;
	}
	.what {
		display: flex;
		flex-direction: column;
		min-inline-size: 0;
		overflow-wrap: anywhere;
	}
	small {
		color: var(--color-text-muted);
	}
	.error {
		margin: 0;
		color: var(--color-status-danger-fg);
	}
</style>
