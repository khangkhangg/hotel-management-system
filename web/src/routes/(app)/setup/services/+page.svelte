<script lang="ts">
	import { api, errorText } from '#lib/api.ts';
	import { currencySymbol, formatMoney, groupedAmount, liveAmount, parseMoney } from '#lib/booking/money.ts';
	import { session } from '#lib/session.svelte.ts';
	import { t } from '#lib/i18n.ts';
	import Button from '#lib/ui/Button.svelte';
	import Checkbox from '#lib/ui/Checkbox.svelte';
	import Field from '#lib/ui/Field.svelte';
	import LoadState from '#lib/ui/LoadState.svelte';
	import PageHeader from '#lib/ui/PageHeader.svelte';
	import Section from '#lib/ui/Section.svelte';
	import Select from '#lib/ui/Select.svelte';
	import SidePanel from '#lib/ui/SidePanel.svelte';

	type Service = {
		id: string;
		name: string;
		unit: string;
		price: number;
		active: boolean;
		description: string;
		byRequest: boolean;
		needsSlot: boolean;
		leadHours: number;
		openFrom: string;
		openTo: string;
		maxPerDay: number;
		hasPhoto: boolean;
	};

	let list = $state<Service[]>([]);
	let slug = $state('');
	const currency = $derived(session.currency);
	let loaded = $state(false);
	let message = $state('');
	let ok = $state('');
	let busy = $state(false);
	let open = $state(false);
	let editing = $state<Service | null>(null);
	let name = $state('');
	let description = $state('');
	let unit = $state('each');
	let price = $state('');
	let needsSlot = $state(true);
	let leadHours = $state('0');
	let openFrom = $state('');
	let openTo = $state('');
	let maxPerDay = $state('');

	async function load() {
		try {
			message = '';
			const [all, site] = await Promise.all([api.get<Service[]>('/api/extras?all=1'), api.get<{ slug: string }>('/api/site')]);
			list = all.filter((x) => x.byRequest);
			slug = site.slug;
			loaded = true;
		} catch (e) {
			message = errorText(e);
		}
	}
	$effect(() => {
		load();
	});

	async function run(f: () => Promise<void>, done: string) {
		message = ok = '';
		busy = true;
		try {
			await f();
			ok = done;
			await load();
		} catch (e) {
			message = errorText(e);
		} finally {
			busy = false;
		}
	}

	function start(s: Service | null) {
		editing = s;
		name = s?.name ?? '';
		description = s?.description ?? '';
		unit = s?.unit ?? 'each';
		price = s?.price ? groupedAmount(s.price, currency) : '';
		needsSlot = s?.needsSlot ?? true;
		leadHours = String(s?.leadHours ?? 0);
		openFrom = s?.openFrom ?? '';
		openTo = s?.openTo ?? '';
		maxPerDay = s?.maxPerDay ? String(s.maxPerDay) : '';
		open = true;
	}

	const amount = $derived(price.trim() ? parseMoney(price, currency) : 0);
	const valid = $derived(name.trim() !== '' && amount !== null && Number.isInteger(Number(leadHours)) && Number(leadHours) >= 0 && (!maxPerDay.trim() || Number(maxPerDay) >= 1));

	const save = (event: SubmitEvent) => {
		event.preventDefault();
		const body = { name: name.trim(), description: description.trim(), unit, price: amount, needsSlot, leadHours: Number(leadHours), openFrom, openTo, maxPerDay: Number(maxPerDay) || 0 };
		return run(async () => {
			if (editing) await api.patch(`/api/extras/${editing.id}`, body);
			else await api.post('/api/extras', { ...body, kind: 'service', byRequest: true });
			open = false;
		}, t('services.saved'));
	};

	const toggle = (s: Service) => run(() => api.patch(`/api/extras/${s.id}`, { active: !s.active }).then(() => undefined), t(s.active ? 'services.off' : 'services.on'));

	const photo = (event: Event) => {
		const input = event.currentTarget as HTMLInputElement;
		const file = input.files?.[0];
		if (!file || !editing) return;
		const id = editing.id;
		return run(async () => {
			await api.put(`/api/extra-photo/${id}`, file);
			input.value = '';
		}, t('services.photoSaved'));
	};
	const removePhoto = () => editing && run(() => api.delete(`/api/extra-photo/${editing!.id}`).then(() => undefined), t('services.photoRemoved'));

	const hours = (s: Service) => (s.openFrom || s.openTo ? `${s.openFrom || '00:00'} - ${s.openTo || '24:00'}` : t('services.allDay'));
</script>

<svelte:head><title>{t('services.title')} · {t('app.name')}</title></svelte:head>

<PageHeader title={t('services.title')} note={t('services.note')}>
	{#snippet primary()}<Button onclick={() => start(null)}>{t('services.add')}</Button>{/snippet}
</PageHeader>
<LoadState {loaded} {message} what={t('services.title')} onretry={load} />
{#if ok}<p class="notice success" role="status">{ok}</p>{/if}

{#if loaded && !message}
	<Section title={t('services.listTitle')}>
		{#if list.length === 0}
			<p class="muted">{t('services.empty')}</p>
		{:else}
			<ul class="list">
				{#each list as s (s.id)}
					<li class="item">
						{#if s.hasPhoto}<img class="thumb" src={`/api/public/${slug}/extras/${s.id}/photo`} alt="" />{/if}
						<div class="body">
							<strong>{s.name}</strong>
							<span class="muted">{s.price === 0 ? t('services.free') : formatMoney(s.price, currency)} · {t(`services.unit.${s.unit}`)}{s.needsSlot ? ' · ' + hours(s) : ''}</span>
							{#if !s.active}<span class="muted">{t('services.inactive')}</span>{/if}
						</div>
						<div class="row">
							<Button variant="secondary" onclick={() => start(s)}>{t('services.editBtn')}</Button>
							<Button variant="quiet" disabled={busy} onclick={() => toggle(s)}>{s.active ? t('services.switchOff') : t('services.switchOn')}</Button>
						</div>
					</li>
				{/each}
			</ul>
		{/if}
	</Section>
{/if}

{#if open}
	<SidePanel title={editing ? t('services.edit') : t('services.add')} bind:open>
		<form id="service-form" class="stack" onsubmit={save}>
			<Field label={t('services.name')} bind:value={name} />
			<Field label={t('services.description')} bind:value={description} />
			<Select label={t('services.unitLabel')} options={[{ id: 'each', label: t('services.unit.each') }, { id: 'per_person', label: t('services.unit.per_person') }]} bind:value={unit} />
			<Field label={t('services.price')} inputmode="decimal" unit={currencySymbol(currency)} format={(v) => liveAmount(v, currency)} bind:value={price} placeholder={t('services.free')} />
			<Checkbox label={t('services.needsSlot')} bind:checked={needsSlot} />
			{#if needsSlot}
				<Field label={t('services.openFrom')} type="time" bind:value={openFrom} />
				<Field label={t('services.openTo')} type="time" bind:value={openTo} />
				<Field label={t('services.maxPerDay')} inputmode="numeric" bind:value={maxPerDay} />
			{/if}
			<Field label={t('services.lead')} inputmode="numeric" unit={t('unit.hours')} bind:value={leadHours} />
			{#if editing}
				<div class="stack">
					<label class="file">
						<span>{t('services.choosePhoto')}</span>
						<input type="file" accept="image/png,image/jpeg,image/webp" onchange={photo} disabled={busy} />
					</label>
					<p class="muted">{t('services.photoNote')}</p>
					{#if editing.hasPhoto}<div><Button variant="quiet" disabled={busy} onclick={removePhoto}>{t('services.removePhoto')}</Button></div>{/if}
				</div>
			{/if}
			{#if message}<p class="notice danger" role="alert">{message}</p>{/if}
		</form>
		{#snippet actions()}<Button type="submit" form="service-form" disabled={busy || !valid}>{t('common.save')}</Button>{/snippet}
	</SidePanel>
{/if}

<style>
	p {
		margin: 0;
	}
	.list {
		list-style: none;
		margin: 0;
		padding: 0;
		display: flex;
		flex-direction: column;
		gap: var(--gap-related);
	}
	.item {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: var(--space-4);
		padding-block: var(--space-2);
		border-block-end: var(--border-width) solid var(--color-border);
	}
	.thumb {
		inline-size: calc(var(--space-6) * 2);
		block-size: calc(var(--space-6) * 2);
		object-fit: cover;
		border-radius: var(--radius-control);
	}
	.body {
		display: flex;
		flex-direction: column;
		flex: 1;
		min-inline-size: calc(var(--space-8) * 6);
	}
	.row {
		display: flex;
		flex-wrap: wrap;
		gap: var(--gap-related);
	}
	.stack {
		display: flex;
		flex-direction: column;
		gap: var(--space-4);
	}
	.file {
		display: flex;
		flex-direction: column;
		gap: var(--space-1);
		font: var(--font-label);
	}
	.muted {
		color: var(--color-text-muted);
	}
</style>
