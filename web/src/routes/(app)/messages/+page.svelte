<script lang="ts">
	import { api, errorText } from '#lib/api.ts';
	import { t } from '#lib/i18n.ts';
	import { countOf, fields, insertField, languageName, rowState, type Automatic, type Rule, type Sent, type Template, type TemplateDetail } from '#lib/messages/messages.ts';
	import { formatWhen } from '#lib/format.ts';
	import { session } from '#lib/session.svelte.ts';
	import { connection } from '#lib/shell/connection.svelte.ts';
	import Button from '#lib/ui/Button.svelte';
	import DataTable from '#lib/ui/DataTable.svelte';
	import Dialog from '#lib/ui/Dialog.svelte';
	import EmptyState from '#lib/ui/EmptyState.svelte';
	import Field from '#lib/ui/Field.svelte';
	import LoadState from '#lib/ui/LoadState.svelte';
	import PageHeader from '#lib/ui/PageHeader.svelte';
	import Segmented from '#lib/ui/Segmented.svelte';
	import SidePanel from '#lib/ui/SidePanel.svelte';
	import StatusBadge from '#lib/ui/StatusBadge.svelte';
	import Switch from '#lib/ui/Switch.svelte';
	import { toasts } from '#lib/ui/toast.svelte.ts';

	let tab = $state<'automatic' | 'templates' | 'sent'>('automatic');
	let auto = $state<Automatic | null>(null);
	let templates = $state<Template[]>([]);
	let sent = $state<Sent[]>([]);
	let loaded = $state(false);
	let message = $state('');
	let busy = $state(false);
	let problem = $state('');

	const offline = $derived(!connection.online);
	const canEdit = $derived(!!auto?.canEdit && !offline);
	const country = $derived(auto?.country ?? '');
	const names = (codes: string[]) => codes.map((c) => languageName(c, country)).join(', ');
	const kindName = (k: string) => t(`msgs.kind.${k}`);
	const when = (r: Rule) => t(`msgs.when.${r.kind}`, { days: r.days });

	async function load() {
		try {
			message = '';
			[auto, templates, sent] = await Promise.all([api.get<Automatic>('/api/messages/automatic'), api.get<Template[]>('/api/messages/templates'), api.get<Sent[]>('/api/messages/sent')]);
			loaded = true;
		} catch (e) {
			loaded = false;
			message = errorText(e);
		}
	}
	// Reload when the person switches property.
	$effect(() => {
		void session.activeProperty;
		load();
	});

	async function run(f: () => Promise<unknown>, done: string) {
		busy = true;
		problem = '';
		try {
			await f();
			toasts.show(done);
			await load();
			return true;
		} catch (e) {
			problem = errorText(e);
			return false;
		} finally {
			busy = false;
		}
	}

	// Switching on asks first, because guests start getting the message.
	let confirming = $state<Rule | null>(null);
	let confirmOpen = $state(false);
	const toggle = (r: Rule, on: boolean) => {
		if (on) {
			confirming = r;
			confirmOpen = true;
		} else void run(() => api.put(`/api/messages/automatic/${r.kind}`, { enabled: false }), t('msgs.switchedOff'));
	};

	// The rule panel.
	let rule = $state<Rule | null>(null);
	let rulePanel = $state(false);
	let channel = $state<string>('email');
	let days = $state('');
	const openRule = (r: Rule) => {
		rule = r;
		channel = r.channel;
		days = String(r.days);
		problem = '';
		rulePanel = true;
	};
	const ruleDirty = $derived(!!rule && (channel !== rule.channel || (rule.timed && days !== String(rule.days))));
	async function saveRule() {
		if (!rule) return;
		const body: Record<string, unknown> = { channel };
		if (rule.timed) body.days = Number(days);
		if (await run(() => api.put(`/api/messages/automatic/${rule!.kind}`, body), t('msgs.saved'))) rulePanel = false;
	}

	// The template panel.
	let tpl = $state<TemplateDetail | null>(null);
	let tplPanel = $state(false);
	let lang = $state('en');
	let subject = $state('');
	let body = $state('');
	let area = $state<HTMLTextAreaElement>();
	const current = $derived(tpl?.texts.find((x) => x.language === lang));
	const shown = (x?: { body: string; pendingBody: string }) => (x ? x.pendingBody || x.body : '');
	const dirty = $derived(subject !== (current?.subject ?? '') || body !== shown(current));
	const langs = $derived(tpl ? [...tpl.languages, ...tpl.texts.map((x) => x.language).filter((l) => !tpl!.languages.includes(l))] : []);
	function pick(l: string, from = tpl) {
		lang = l;
		const x = from?.texts.find((y) => y.language === l);
		subject = x?.subject ?? '';
		body = shown(x);
	}
	async function openTemplate(id: string, l = 'en') {
		problem = '';
		try {
			tpl = await api.get<TemplateDetail>(`/api/messages/templates/${id}`);
			pick(l, tpl);
			rulePanel = false;
			tplPanel = true;
		} catch (e) {
			toasts.show(errorText(e));
		}
	}
	async function afterText(done: string) {
		const id = tpl!.id;
		if (await run(async () => {}, done)) tpl = await api.get<TemplateDetail>(`/api/messages/templates/${id}`);
		pick(lang, tpl);
	}
	const saveText = async () => {
		const id = tpl!.id;
		try {
			busy = true;
			problem = '';
			await api.put(`/api/messages/templates/${id}/texts/${lang}`, { subject, body });
		} catch (e) {
			problem = errorText(e);
			busy = false;
			return;
		}
		busy = false;
		await afterText(t('msgs.template.saved'));
	};
	const check = async () => {
		const id = tpl!.id;
		try {
			busy = true;
			problem = '';
			await api.post(`/api/messages/templates/${id}/texts/${lang}/check`);
		} catch (e) {
			problem = errorText(e);
			busy = false;
			return;
		}
		busy = false;
		await afterText(t('msgs.template.checked'));
	};
	const approve = async () => {
		const id = tpl!.id;
		try {
			busy = true;
			await api.post(`/api/messages/templates/${id}/whatsapp-approved`);
		} catch (e) {
			problem = errorText(e);
			busy = false;
			return;
		}
		busy = false;
		await afterText(t('msgs.saved'));
	};
	function insert(f: string) {
		const r = insertField(body, f, area?.selectionStart ?? body.length);
		body = r.body;
		queueMicrotask(() => {
			area?.focus();
			area?.setSelectionRange(r.caret, r.caret);
		});
	}

	// New template.
	let newPanel = $state(false);
	let newName = $state('');
	async function create() {
		let id = '';
		const ok = await run(async () => {
			id = (await api.post<{ id: string }>('/api/messages/templates', { name: newName })).id;
		}, t('msgs.templates.created'));
		if (ok) {
			newPanel = false;
			newName = '';
			await openTemplate(id);
		}
	}

	const sections = $derived([
		{ id: 'automatic', label: t('msgs.tab.automatic', { n: auto?.items.length ?? 0 }) },
		{ id: 'templates', label: t('msgs.tab.templates', { n: templates.length }) },
		{ id: 'sent', label: t('msgs.tab.sent') }
	]);
	const tone = { sent: 'success', bounced: 'danger', no_email: 'warning' } as const;
	const who = (by: string, at: string | null) => (at ? t('msgs.changedBy', { by, when: formatWhen(at) }) : '');
</script>

<svelte:head><title>{t('msgs.title')} · {t('app.name')}</title></svelte:head>

<PageHeader title={t('msgs.title')} note={t('msgs.note')} />

{#if offline}<p class="notice" role="status">{t('msgs.offline')}</p>{/if}

<LoadState {loaded} {message} what={t('msgs.title')} onretry={load} />

{#if loaded && auto}
	<div class="stack">
		<Segmented options={sections} bind:value={tab} />
		{#if auto && !auto.canEdit}<p class="hint">{t('msgs.readOnly')}</p>{/if}

		{#if tab === 'automatic'}
			<p class="hint">{t('msgs.languages', { list: names(auto.languages) })}</p>
			<ul class="rows" aria-label={t('msgs.tab.automatic', { n: auto.items.length })}>
				{#each auto.items as r (r.kind)}
					{@const state = rowState(r)}
					<li class="row">
						<div class="what">
							<strong>{kindName(r.kind)}</strong>
							<span class="hint">{when(r)}</span>
							<span class="hint">{r.sent + r.bounced ? t('msgs.stat', { sent: r.sent, bounced: r.bounced }) : t('msgs.stat.none')}</span>
								{#if countOf(r)}{@const c = countOf(r)!}<span class="hint">{t(c.key, { n: c.n })}</span>{/if}
							<span class="badges">
								<StatusBadge tone="neutral">{t(`msgs.channel.${r.channel}`)}</StatusBadge>
								{#if r.whatsapp === 'pending'}<StatusBadge tone="warning">{t('msgs.whatsapp.pending')}</StatusBadge>{/if}
							</span>
						</div>
						<div class="actions">
							{#if state === 'always'}
								<StatusBadge tone="success">{t('msgs.state.always')}</StatusBadge>
							{:else}
								<Switch label={kindName(r.kind)} checked={r.enabled} on={t('msgs.state.on')} off={t('msgs.state.off')} disabled={!canEdit || busy || state === 'locked'} onchange={(v) => toggle(r, v)} />
							{/if}
							<Button variant="secondary" onclick={() => openRule(r)}>{auto.canEdit ? t('msgs.edit') : t('msgs.view')}</Button>
						</div>
						{#if state === 'locked'}
							<p class="reason" role="note">{auto.canEdit ? t('msgs.lock', { list: names(r.missing) }) : t('msgs.lock.view', { list: names(r.missing) })}</p>
						{/if}
					</li>
				{/each}
			</ul>
		{:else if tab === 'templates'}
			{#if auto.canEdit}<div class="bar"><Button variant="secondary" disabled={offline} onclick={() => ((newName = ''), (problem = ''), (newPanel = true))}>{t('msgs.templates.new')}</Button></div>{/if}
			<DataTable
				label={t('msgs.templates.label')}
				rows={templates}
				rowKey={(x) => x.id}
				onopen={(x) => openTemplate(x.id)}
				columns={[
					{ id: 'name', label: t('msgs.col.template'), value: (x) => x.name, priority: 'main' },
					{ id: 'sent', label: t('msgs.col.sent'), value: (x) => String(x.sent), align: 'end' },
					{ id: 'used', label: t('msgs.col.usedIn'), value: (x) => (x.ruleKind ? t('msgs.usedIn.automatic', { name: kindName(x.ruleKind) }) : t('msgs.usedIn.custom')), priority: 'detail' },
					{ id: 'langs', label: t('msgs.col.languages'), value: (x) => t('msgs.checkedCount', { n: x.languages.filter((l) => l.checked).length, total: auto!.languages.length }) },
					{ id: 'changed', label: t('msgs.col.changed'), value: (x) => who(x.updatedBy, x.updatedAt), priority: 'detail' }
				]}
			/>
		{:else if sent.length === 0}
			<EmptyState title={t('msgs.sent.emptyTitle')} text={t('msgs.sent.emptyText')}>
				{#snippet action()}<Button variant="secondary" onclick={() => (tab = 'automatic')}>{t('msgs.sent.emptyAction')}</Button>{/snippet}
			</EmptyState>
		{:else}
			<DataTable
				label={t('msgs.sent.label')}
				rows={sent}
				rowKey={(x) => x.id}
				columns={[
					{ id: 'guest', label: t('msgs.col.guest'), value: (x) => x.guest, priority: 'main' },
					{ id: 'kind', label: t('msgs.col.message'), value: (x) => kindName(x.kind) },
					{ id: 'at', label: t('msgs.col.when'), value: (x) => formatWhen(x.sentAt) },
					{ id: 'status', label: t('msgs.col.result'), value: (x) => t(`msgs.sent.status.${x.status}`), priority: 'status' }
				]}
			>
				{#snippet cell(row, col)}
					{#if col.id === 'status'}<StatusBadge tone={tone[row.status]}>{col.value(row)}</StatusBadge>{:else}{col.value(row)}{/if}
				{/snippet}
			</DataTable>
		{/if}
	</div>
{/if}

<Dialog title={t('msgs.confirm.title', { name: confirming ? kindName(confirming.kind) : '' })} bind:open={confirmOpen}>
	<p>{confirming ? t(`msgs.effect.${confirming.kind}`) : ''}</p>
	{#snippet actions()}
		<Button variant="quiet" onclick={() => (confirmOpen = false)}>{t('msgs.confirm.cancel')}</Button>
		<Button
			disabled={busy}
			onclick={() => {
				confirmOpen = false;
				const k = confirming?.kind;
				if (k) void run(() => api.put(`/api/messages/automatic/${k}`, { enabled: true }), t('msgs.switchedOn'));
			}}>{t('msgs.confirm.on')}</Button
		>
	{/snippet}
</Dialog>

<SidePanel title={rule ? t(auto?.canEdit ? 'msgs.edit.title' : 'msgs.view.title', { name: kindName(rule.kind) }) : ''} bind:open={rulePanel} dirty={ruleDirty} onclose={() => (rule = null)}>
	{#if rule}
		{#if problem}<p class="notice danger" role="alert">{problem}</p>{/if}
		<p class="hint">{when(rule)}</p>
		<div class="field">
			<span class="label" id="channel-label">{t('msgs.channel')}</span>
			{#if canEdit}
				<Segmented
					options={[
						{ id: 'email', label: t('msgs.channel.email') },
						{ id: 'whatsapp', label: t('msgs.channel.whatsapp') }
					]}
					bind:value={channel}
				/>
			{:else}
				<StatusBadge tone="neutral">{t(`msgs.channel.${channel}`)}</StatusBadge>
			{/if}
		</div>
		{#if rule.whatsapp === 'pending' || (channel === 'whatsapp' && rule.channel !== 'whatsapp')}<p class="notice" role="status">{t('msgs.whatsapp.pending')}</p>{/if}
		{#if rule.timed && canEdit}
			<Field label={t('msgs.timing')} type="number" inputmode="numeric" bind:value={days} />
			<p class="hint">{t('msgs.timing.hint')}</p>
		{/if}
		<h3>{t('msgs.words')}</h3>
		<p class="hint">{t('msgs.languages', { list: names(auto?.languages ?? []) })}</p>
		<Button variant="secondary" onclick={() => openTemplate(templates.find((x) => x.ruleKind === rule!.kind)?.id ?? '')}>{t('msgs.words.open')}</Button>
	{/if}
	{#snippet actions()}
		{#if auto?.canEdit}<Button disabled={busy || !ruleDirty || !canEdit} onclick={saveRule}>{t('msgs.save')}</Button>{/if}
	{/snippet}
</SidePanel>

<SidePanel title={tpl?.name ?? ''} wide bind:open={tplPanel} {dirty} onclose={() => (tpl = null)}>
	{#if tpl}
		{#if problem}<p class="notice danger" role="alert">{problem}</p>{/if}
		{#if tpl.whatsapp === 'pending'}
			<p class="notice" role="status">{t('msgs.whatsapp.pending')}</p>
			{#if auto?.canEdit}<Button variant="secondary" disabled={busy || offline} onclick={approve}>{t('msgs.whatsapp.approve')}</Button>{/if}
		{/if}
		<div class="field">
			<span class="label">{t('msgs.template.language')}</span>
			<Segmented options={langs.map((l) => ({ id: l, label: languageName(l, country) }))} value={lang} onchange={(l) => pick(l)} />
		</div>
		{#if current}
			<p class="hint">{current.checked ? t('msgs.template.checkedBy', { name: current.checkedBy, when: formatWhen(current.checkedAt ?? '') }) : t('msgs.template.notChecked')}</p>
			{#if current.pendingBody}<p class="hint">{t('msgs.template.going', { body: current.body })}</p>{/if}
		{:else}
			<p class="hint">{t('msgs.template.none')}</p>
		{/if}
		{#if canEdit}
			<Field label={t('msgs.template.subject')} bind:value={subject} />
		{/if}
		<label class="area"><span>{t('msgs.template.body')}</span><textarea rows="7" maxlength="2000" bind:this={area} bind:value={body} disabled={!canEdit}></textarea></label>
		{#if auto?.canEdit}
			<div class="insert" role="group" aria-label={t('msgs.template.insert')}>
				<span class="label">{t('msgs.template.insert')}</span>
				{#each fields as f (f)}<button type="button" onclick={() => insert(f)} disabled={!canEdit}>{`{${f}}`}</button>{/each}
			</div>
		{/if}
	{/if}
	{#snippet actions()}
		{#if auto?.canEdit}
			{#if current && !current.checked && !dirty}<Button variant="secondary" disabled={busy || !canEdit} onclick={check}>{t('msgs.template.check')}</Button>{/if}
			<Button disabled={busy || !dirty || !body.trim() || !canEdit} onclick={saveText}>{t('msgs.template.save')}</Button>
		{/if}
	{/snippet}
</SidePanel>

<SidePanel title={t('msgs.templates.new')} bind:open={newPanel} dirty={!!newName} onclose={() => (newName = '')}>
	{#if problem}<p class="notice danger" role="alert">{problem}</p>{/if}
	<Field label={t('msgs.templates.name')} bind:value={newName} />
	{#snippet actions()}
		<Button disabled={busy || !newName.trim() || offline} onclick={create}>{t('msgs.templates.create')}</Button>
	{/snippet}
</SidePanel>

<style>
	.stack {
		display: flex;
		flex-direction: column;
		gap: var(--gap-group);
		max-inline-size: var(--page-width);
	}
	.rows {
		list-style: none;
		margin: 0;
		padding: 0;
		display: flex;
		flex-direction: column;
		gap: var(--gap-related);
	}
	.row {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		justify-content: space-between;
		gap: var(--gap-related);
		padding: var(--space-4);
		border: var(--border-width) solid var(--color-border);
		border-radius: var(--radius-card);
		background: var(--color-surface);
	}
	.what {
		display: flex;
		flex-direction: column;
		gap: var(--space-1);
		min-inline-size: 0;
	}
	.badges,
	.actions,
	.insert,
	.bar {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: var(--gap-related);
	}
	.reason {
		flex-basis: 100%;
		margin: 0;
		color: var(--color-text-muted);
		font: var(--font-caption);
	}
	.hint,
	.label {
		margin: 0;
		color: var(--color-text-muted);
		font: var(--font-caption);
	}
	.field,
	.area {
		display: flex;
		flex-direction: column;
		gap: var(--space-1);
		font: var(--font-label);
	}
	h3 {
		margin: 0;
		font: var(--font-heading);
	}
	textarea {
		inline-size: 100%;
		box-sizing: border-box;
		padding: var(--space-3);
		border: var(--border-width) solid var(--color-border);
		border-radius: var(--radius-control);
		font: var(--font-input);
		color: var(--color-text);
		background: var(--color-surface);
		resize: vertical;
	}
	textarea:focus-visible,
	.insert button:focus-visible {
		outline: var(--border-width-strong) solid var(--color-focus);
		outline-offset: var(--border-width-strong);
	}
	.insert button {
		min-block-size: var(--row-height);
		padding-inline: var(--space-3);
		border: var(--border-width) solid var(--color-border);
		border-radius: var(--radius-full);
		background: var(--color-surface);
		color: var(--color-text);
		font: var(--font-label);
		cursor: pointer;
	}
</style>
