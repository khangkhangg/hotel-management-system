<script lang="ts">
	import { onMount } from 'svelte';
	import { api, errorText } from '#lib/api.ts';
	import { numberFormat, toBp } from '#lib/format.ts';
	import { t } from '#lib/i18n.ts';
	import { toasts } from '#lib/ui/toast.svelte.ts';
	import Button from '#lib/ui/Button.svelte';
	import Field from '#lib/ui/Field.svelte';
	import Select from '#lib/ui/Select.svelte';
	import FormGrid from '#lib/ui/FormGrid.svelte';
	import LoadState from '#lib/ui/LoadState.svelte';
	import PageHeader from '#lib/ui/PageHeader.svelte';
	import Section from '#lib/ui/Section.svelte';

	type Contact = { address: string; mapLink: string; phone: string; email: string; whatsapp: string; checkIn: string; checkOut: string; deskHours?: string; distances?: { label: string; amount: number; unit: string }[] };
	type Period = { from: string; to: string; percent: string };

	let loaded = $state(false);
	let message = $state('');
	let phone = $state('');
	let email = $state('');
	let checkIn = $state('');
	let checkOut = $state('');
	let deskHours = $state('');
	let distances = $state<{ label: string; amount: string; unit: string }[]>([]);
	let address = $state('');
	let mapLink = $state('');
	let whatsapp = $state('');
	let periods = $state<Period[]>([]);
	let baseVat = $state(0);
	type Channel = { id: string; name: string; kind: string; active: boolean; priceRuleKind: string; priceRuleValue: number; commissionBp: number };
	let sellers = $state<{ ch: Channel; link: string; rate: string; commission: string; error: string }[]>([]);
	const percent = numberFormat({ style: 'percent', maximumFractionDigits: 2 });
	let error = $state<Record<string, string>>({});

	async function load() {
		try {
			message = '';
			const [c, v, s, ch, site] = await Promise.all([
				api.get<Contact>('/api/public-contact'),
				api.get<{ periods: { from: string; to: string; percent: number }[] }>('/api/vat-periods'),
				api.get<{ vatPercent: number }>('/api/invoice-settings'),
				api.get<Channel[]>('/api/sales-channels'),
				api.get<{ slug: string }>('/api/site')
			]);
			sellers = ch.filter((x) => x.kind === 'tour_agency' && x.active).map((x) => ({ ch: x, commission: String(x.commissionBp / 100), error: '', link: `${location.origin}/book/${site.slug}?seller=${x.id}`, rate: x.priceRuleKind === 'net' ? t('sales.rule.net') : x.priceRuleValue ? t('sales.rule.percent', { pct: percent.format(x.priceRuleValue / 10000) }) : t('sales.ownRule') }));
			({ phone, email, checkIn } = c);
			[checkOut, address, mapLink, whatsapp] = [c.checkOut ?? '', c.address ?? '', c.mapLink ?? '', c.whatsapp ?? ''];
			deskHours = c.deskHours ?? '';
			distances = (c.distances ?? []).map((d) => ({ ...d, amount: String(d.amount) }));
			periods = v.periods.map((p) => ({ ...p, percent: String(p.percent) }));
			baseVat = s.vatPercent;
			loaded = true;
		} catch (e) {
			message = errorText(e);
		}
	}
	onMount(load);

	async function saveRate(s: (typeof sellers)[number]) {
		const bp = toBp(s.commission);
		s.error = bp === null ? t('sales.badPercent') : '';
		if (bp === null) return;
		try {
			await api.put(`/api/sales-channels/${s.ch.id}`, { ...s.ch, commissionBp: bp });
			s.ch.commissionBp = bp;
			toasts.show(t('guestDetails.agencyRateSaved'));
		} catch (e) {
			s.error = errorText(e);
		}
	}

	async function save(what: 'contact' | 'vat') {
		error = {};
		try {
			if (what === 'contact') await api.put('/api/public-contact', { address, mapLink, phone, email, whatsapp, checkIn, checkOut, deskHours, distances: distances.map((d) => ({ ...d, amount: Number(d.amount) })) });
			else await api.put('/api/vat-periods', { periods: periods.map((p) => ({ from: p.from, to: p.to, percent: Number(p.percent) })) });
			toasts.show(t(what === 'contact' ? 'guestDetails.contactSaved' : 'guestDetails.vatSaved'));
		} catch (e) {
			error = { [what]: errorText(e) };
		}
	}

	const nights = (p: Period) => (p.from && p.to ? Math.round((Date.parse(p.to) - Date.parse(p.from)) / 86400000) + 1 : 0);
</script>

<svelte:head><title>{t('guestDetails.title')} · {t('app.name')}</title></svelte:head>

<PageHeader title={t('guestDetails.title')} note={t('guestDetails.note')} />
<LoadState {loaded} {message} what={t('guestDetails.title')} onretry={load} />

{#if loaded}
	<div class="stack">
		<Section title={t('guestDetails.contact')} note={t('guestDetails.contactNote')}>
			<form class="stack" onsubmit={(e) => (e.preventDefault(), save('contact'))}>
				<Field label={t('guestDetails.address')} bind:value={address} rows={2} />
				<Field label={t('guestDetails.mapLink')} bind:value={mapLink} placeholder="https://maps.google.com/..." />
				<p class="muted">{t('guestDetails.mapLinkNote')}</p>
				<FormGrid>
					<Field label={t('guestDetails.phone')} type="tel" autocomplete="off" bind:value={phone} />
					<Field label={t('guestDetails.email')} type="email" autocomplete="off" bind:value={email} />
					<Field label={t('guestDetails.checkIn')} type="time" bind:value={checkIn} />
					<Field label={t('guestDetails.checkout')} type="time" bind:value={checkOut} />
					<Field label={t('guestDetails.whatsapp')} type="tel" autocomplete="off" bind:value={whatsapp} />
					<Field label={t('guestDetails.deskHours')} bind:value={deskHours} placeholder={t('guestDetails.deskHoursHint')} />
				</FormGrid>
				{#each distances as d, i (i)}
					<fieldset class="period">
						<legend>{t('guestDetails.distanceN', { n: i + 1 })}</legend>
						<FormGrid>
							<Field label={t('guestDetails.place')} bind:value={d.label} placeholder={t('guestDetails.placeHint')} />
							<Field label={t('guestDetails.distance')} inputmode="decimal" unit={d.unit === 'km' ? t('guestDetails.km') : t('guestDetails.min')} bind:value={d.amount} />
							<Select label={t('guestDetails.unit')} options={[{ id: 'km', label: t('guestDetails.km') }, { id: 'min', label: t('guestDetails.min') }]} bind:value={d.unit} />
						</FormGrid>
						<div class="row"><Button variant="quiet" icon="close" onclick={() => distances.splice(i, 1)}>{t('guestDetails.removeDistance')}</Button></div>
					</fieldset>
				{/each}
				{#if distances.length < 6}
					<div class="row"><Button variant="secondary" icon="plus" onclick={() => distances.push({ label: '', amount: '', unit: 'km' })}>{t('guestDetails.addDistance')}</Button></div>
				{/if}
				{#if error.contact}<p class="error" role="alert">{error.contact}</p>{/if}
				<div class="row">
					<Button type="submit">{t('guestDetails.saveContact')}</Button>
					
				</div>
			</form>
		</Section>

		<Section title={t('guestDetails.vat')} note={t('guestDetails.vatNote', { percent: baseVat })}>
			<form class="stack" onsubmit={(e) => (e.preventDefault(), save('vat'))}>
				{#if !periods.length}<p class="muted">{t('guestDetails.vatNone')}</p>{/if}
				{#each periods as p, i (i)}
					<fieldset class="period">
						<legend>{t('guestDetails.period', { n: i + 1 })}</legend>
						<FormGrid>
							<Field label={t('guestDetails.from')} type="date" bind:value={p.from} />
							<Field label={t('guestDetails.to')} type="date" bind:value={p.to} />
							<Field label={t('guestDetails.rate')} inputmode="numeric" unit={t('unit.percent')} bind:value={p.percent} />
						</FormGrid>
						<div class="row">
							{#if nights(p) > 0}<p class="muted">{t('guestDetails.effect', { count: nights(p), percent: p.percent || '0', base: baseVat })}</p>{/if}
							<Button variant="quiet" icon="close" onclick={() => periods.splice(i, 1)}>{t('guestDetails.remove')}</Button>
						</div>
					</fieldset>
				{/each}
				{#if error.vat}<p class="error" role="alert">{error.vat}</p>{/if}
				<div class="row">
					<Button variant="secondary" icon="plus" onclick={() => periods.push({ from: '', to: '', percent: String(baseVat) })}>{t('guestDetails.add')}</Button>
					<Button type="submit">{t('guestDetails.saveVat')}</Button>
					
				</div>
			</form>
		</Section>

		<Section title={t('guestDetails.sellers')} note={t('guestDetails.sellersNote')}>
			{#if !sellers.length}<p class="muted">{t('guestDetails.sellersNone')}</p>{/if}
			{#each sellers as s (s.link)}
				<div class="row">
					<Field label={t('guestDetails.link', { name: s.ch.name })} value={s.link} />
					<Button variant="secondary" icon="link" onclick={() => navigator.clipboard.writeText(s.link)}>{t('guestDetails.copy')}</Button>
				</div>
				<p class="muted">{s.rate}</p>
				<div class="row">
					<Field label={t('guestDetails.agencyRate', { name: s.ch.name })} inputmode="decimal" bind:value={s.commission} error={s.error || undefined} />
					<Button variant="secondary" onclick={() => saveRate(s)}>{t('guestDetails.agencyRateSave', { name: s.ch.name })}</Button>
				</div>
			{/each}
		</Section>
	</div>
{/if}

<style>
	.stack {
		display: flex;
		flex-direction: column;
		gap: var(--gap-group);
	}
	.row {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: var(--gap-related);
	}
	.period {
		display: flex;
		flex-direction: column;
		gap: var(--gap-related);
		margin: 0;
		padding: var(--space-4);
		border: var(--border-width) solid var(--color-border);
		border-radius: var(--radius-md);
	}
	legend {
		font: var(--font-label);
		padding-inline: var(--space-1);
	}
	p {
		margin: 0;
		font: var(--font-body);
	}
	.muted {
		color: var(--color-text-muted);
	}
	.error {
		color: var(--palette-danger-fg);
	}
</style>
