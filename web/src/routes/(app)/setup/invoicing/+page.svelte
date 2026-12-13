<script lang="ts">
	import { api, errorText } from '#lib/api.ts';
	import { has, t } from '#lib/i18n.ts';
	import Button from '#lib/ui/Button.svelte';
	import Field from '#lib/ui/Field.svelte';
	import LoadState from '#lib/ui/LoadState.svelte';
	import PageHeader from '#lib/ui/PageHeader.svelte';
	import Section from '#lib/ui/Section.svelte';
	import Select from '#lib/ui/Select.svelte';

	type Spec = { key: string; label: string; help?: string; secret?: boolean; required?: boolean; options?: string[] };
	type Provider = { id: string; name: string; summary: string; voidNote?: string; fields: Spec[] };
	type Saved = {
		provider: string;
		values: Record<string, string>;
		set: Record<string, boolean>;
		providers: Provider[];
		secretsKey: boolean;
		tested: { ok: boolean; at: string | null; message: string };
	};

	let providers = $state<Provider[]>([]);
	let savedId = $state('manual');
	let savedValues = $state<Record<string, string>>({});
	let provider = $state('manual');
	let values = $state<Record<string, string>>({});
	let set = $state<Record<string, boolean>>({});
	let secretsKey = $state(true);
	let tested = $state<Saved['tested'] | null>(null);
	let result = $state<{ ok: boolean; message: string } | null>(null);
	let loaded = $state(false);
	let message = $state('');
	let ok = $state('');
	let busy = $state(false);

	// The API describes providers in English; a key here says it in the staff language.
	const say = (key: string, text = '') => (has(`invoicing.${key}`) ? t(`invoicing.${key}`) : text);
	const nameOf = (p: Provider) => say(`p.${p.id}.name`, p.name);
	const current = $derived(providers.find((p) => p.id === provider));
	const missing = $derived(
		(current?.fields ?? [])
			.filter((f) => f.required && !(values[f.key] ?? '').trim() && !(f.secret && set[f.key] && provider === savedId))
			.map((f) => say(`f.${f.key}.label`, f.label))
	);
	const dirty = $derived(
		provider !== savedId ||
			(current?.fields ?? []).some((f) => (f.secret ? (values[f.key] ?? '') !== '' : (values[f.key] ?? '') !== (savedValues[f.key] ?? '')))
	);

	// every box needs a string: a bound field cannot start as undefined
	const boxes = (id: string, base: Record<string, string>) => Object.fromEntries((providers.find((p) => p.id === id)?.fields ?? []).map((f) => [f.key, base[f.key] || (f.options?.[0] ?? '')]));

	async function load() {
		try {
			message = '';
			const s = await api.get<Saved>('/api/invoice-provider');
			providers = s.providers;
			savedId = provider = s.provider;
			savedValues = s.values;
			values = boxes(s.provider, s.values);
			set = s.set;
			secretsKey = s.secretsKey;
			tested = s.provider === 'manual' || !s.tested.at ? null : s.tested;
			loaded = true;
		} catch (e) {
			message = errorText(e);
		}
	}
	$effect(() => {
		load();
	});

	function choose(id: string) {
		provider = id;
		values = boxes(id, id === savedId ? savedValues : {});
		result = null;
		ok = '';
	}

	async function save(event?: SubmitEvent) {
		event?.preventDefault();
		message = ok = '';
		busy = true;
		try {
			await api.put('/api/invoice-provider', { provider, values });
			result = null;
			await load();
			ok = t('invoicing.saved');
		} catch (e) {
			message = errorText(e);
		} finally {
			busy = false;
		}
	}

	async function test() {
		message = ok = '';
		busy = true;
		try {
			result = await api.post<{ ok: boolean; message: string }>('/api/invoice-provider/test');
		} catch (e) {
			message = errorText(e);
		} finally {
			busy = false;
		}
	}
</script>

<svelte:head><title>{t('invoicing.title')} · {t('app.name')}</title></svelte:head>

<PageHeader title={t('invoicing.title')} note={t('invoicing.note')} />
<LoadState {loaded} {message} what={t('invoicing.title')} onretry={load} />
{#if loaded && message}<p class="notice danger" role="alert">{message}</p>{/if}

{#if loaded}
	{#if !secretsKey}<p class="notice" role="note">{t('invoicing.noKey')}</p>{/if}
	<Section title={t('invoicing.how')}>
		<div class="choices" role="radiogroup" aria-label={t('invoicing.how')}>
			{#each providers as p (p.id)}
				<label class="choice" class:on={provider === p.id}>
					<input type="radio" name="provider" value={p.id} checked={provider === p.id} onchange={() => choose(p.id)} />
					<span><strong>{nameOf(p)}</strong><br /><span class="muted">{say(`p.${p.id}.summary`, p.summary)}</span></span>
				</label>
			{/each}
		</div>
		<p class="muted">{t('invoicing.others')}</p>
	</Section>

	{#if current}
		<Section title={current.fields.length ? t('invoicing.connect', { name: nameOf(current) }) : t('invoicing.noConnect', { name: nameOf(current) })}>
			{#if current.fields.length === 0}
				<p class="muted">{t('invoicing.manualNote')}</p>
			{/if}
			<form class="stack" onsubmit={save}>
				{#if current.fields.length}
					<div class="fields">
						{#each current.fields as f (f.key)}
							<div class="f">
								{#if f.options}
									<Select label={say(`f.${f.key}.label`, f.label)} options={f.options.map((o) => ({ id: o, label: say(`o.${o}`, o) }))} value={values[f.key] ?? ''} onchange={(id) => (values[f.key] = id)} />
								{:else}
									<Field
										label={say(`f.${f.key}.label`, f.label)}
										type={f.secret ? 'password' : 'text'}
										autocomplete="off"
										bind:value={values[f.key]}
										placeholder={f.secret && set[f.key] && provider === savedId ? t('invoicing.kept') : undefined}
									/>
								{/if}
								{#if f.help}<p class="muted help">{say(`f.${f.key}.help`, f.help)}</p>{/if}
							</div>
						{/each}
					</div>
				{/if}
				<div class="row">
					<Button type="submit" disabled={busy || !dirty || missing.length > 0} reason={!dirty ? t('invoicing.noChanges') : missing.length ? t('invoicing.fillIn', { fields: missing.join(', ') }) : undefined}>{t('invoicing.saveConnection')}</Button>
					{#if provider !== 'manual'}
						<Button variant="secondary" disabled={busy || dirty || provider !== savedId} onclick={test}>{t('invoicing.test')}</Button>
					{/if}
				</div>
				{#if provider !== 'manual' && dirty}<p class="muted">{t('invoicing.saveFirst')}</p>{/if}
				{#if ok && !dirty}<p class="notice success" role="status">{ok}</p>{/if}
				{#if result}
					<p role="status" class="notice" class:success={result.ok} class:danger={!result.ok}>
						{result.ok ? t('invoicing.testOk') : t('invoicing.testFailed', { reason: result.message })}
					</p>
				{:else if provider !== 'manual' && provider === savedId}
					<p class="muted">
						{#if !tested}{t('invoicing.untested')}{:else if tested.ok}{t('invoicing.lastOk')}{:else}{t('invoicing.lastFailed', { reason: tested.message })}{/if}
					</p>
				{/if}
				{#if current.voidNote}<p class="muted">{t('invoicing.void', { note: say(`p.${current.id}.void`, current.voidNote) })}</p>{/if}
			</form>
		</Section>
	{/if}
{/if}

<style>
	p {
		margin: 0;
	}
	.choices {
		display: grid;
		grid-template-columns: repeat(auto-fit, minmax(min(var(--card-min), 100%), 1fr));
		gap: var(--gap-related);
	}
	.choice {
		display: flex;
		gap: var(--gap-related);
		padding: var(--space-3);
		border: var(--border-width) solid var(--color-border);
		border-radius: var(--radius-md);
		cursor: pointer;
	}
	.choice.on {
		border-color: var(--color-focus);
	}
	.muted {
		color: var(--color-text-muted);
	}
	.fields {
		display: flex;
		flex-direction: column;
		gap: var(--gap-group);
		max-inline-size: var(--panel-width);
	}
	.help {
		margin-block-start: var(--gap-tight);
	}
	.row {

		align-items: flex-start;
		display: flex;
		flex-wrap: wrap;
		gap: var(--gap-related);
	}
	/* the list of missing boxes must not stretch the button */
	.row :global(.reasoned) {
		max-inline-size: var(--card-min);
		align-items: flex-start;
	}
	.stack {
		display: flex;
		flex-direction: column;
		gap: var(--gap-related);
	}
	@media (width < 640px) {
		.row {
			flex-direction: column;
			align-items: stretch;
		}
		.row :global(.reasoned) {
			display: flex;
			max-inline-size: none;
		}
		.row :global(.button) {
			inline-size: 100%;
		}
	}
</style>
