<script lang="ts">
	import { stepKey } from '#lib/channelSteps.ts';
	import { api, errorText } from '#lib/api.ts';
	import { copyText } from '#lib/clipboard.ts';
	import { t } from '#lib/i18n.ts';
	import { toasts } from '#lib/ui/toast.svelte.ts';
	import ChannelRow from '#lib/prices/ChannelRow.svelte';
	import Button from '#lib/ui/Button.svelte';
	import Checkbox from '#lib/ui/Checkbox.svelte';
	import Dialog from '#lib/ui/Dialog.svelte';
	import FormGrid from '#lib/ui/FormGrid.svelte';
	import Field from '#lib/ui/Field.svelte';
	import IcalImport from './IcalImport.svelte';
	import LoadState from '#lib/ui/LoadState.svelte';
	import PageHeader from '#lib/ui/PageHeader.svelte';
	import Section from '#lib/ui/Section.svelte';
	import SidePanel from '#lib/ui/SidePanel.svelte';
	import Select from '#lib/ui/Select.svelte';
	import { session } from '#lib/session.svelte.ts';
	import StatusBadge from '#lib/ui/StatusBadge.svelte';

	type Profile = { id: string; mode: string; name: string; recommended: boolean; fields: string[]; steps: string[]; reaches: string[]; verified: boolean; secretHint: string; bookings: boolean; access: string; connectable: boolean; markets: string[]; kind: string; connect: string; commission: string };
	type Link = { roomTypeId: string; name: string; token: string; rooms: { roomId: string; number: string; token: string }[] };
	type Connection = { mode: string; provider: string; externalHotelId: string; baseUrl: string; hasSecret: boolean; enabled: boolean };
	type Map = { ratePlanId: string; externalRoomId: string; externalRateId: string };
	type Plan = { id: string; name: string; roomTypeId: string };
	type Remote = { RoomID: string; RoomName: string; RateID: string; RateName: string };
	type Suggestion = { planId: string; roomId: string; rateId: string };

	let profiles = $state<Profile[]>([]);
	let provider = $state('');
	let hotelId = $state('');
	let baseUrl = $state('');
	let secretSetting = $state('');
	let enabled = $state(false);
	let saved = $state(false);
	let plans = $state<Plan[]>([]);
	let codes = $state<Record<string, { room: string; rate: string }>>({});
	let remote = $state<Remote[]>([]);
	let listed = $state(false);
	let suggested = $state(0);
	let tested = $state<{ ok: boolean; message?: string } | null>(null);
	let message = $state('');
	let open2 = $state(false);
	let open3 = $state(false);
	let open4 = $state(false);
	const anyOpen = $derived(open2 || open3 || open4);
	let loaded = $state(false);
	let ok = $state('');
	let busy = $state(false);
	let linkMessage = $state('');
	// A new link stops the old one, so replacing a working link asks first.
	let replacing = $state<{ body: { roomTypeId: string } | { roomId: string }; name: string } | null>(null);
	let replaceOpen = $state(false);
	function askLink(body: { roomTypeId: string } | { roomId: string }, name: string, has: string) {
		if (!has) return makeLink(body);
		replacing = { body, name };
		replaceOpen = true;
	}

	const profile = $derived(profiles.find((p) => p.id === provider));
	let picked = $state<string | null>(null);
	let links = $state<Link[]>([]);
	// The hotel has no country field, so its country comes from its time zone. Unknown zones show everything.
	const zones: Record<string, string> = { 'Asia/Ho_Chi_Minh': 'VN', 'Asia/Saigon': 'VN', 'Asia/Singapore': 'SG', 'Asia/Bangkok': 'TH', 'Asia/Tokyo': 'JP', 'Asia/Taipei': 'TW', 'America/Mexico_City': 'MX', 'Asia/Jakarta': 'ID', 'Asia/Kolkata': 'IN', 'Asia/Seoul': 'KR', 'Asia/Shanghai': 'CN', 'America/Sao_Paulo': 'BR' };
	const zoneCountry = (z: string) => zones[z] ?? (z.startsWith('Europe/') ? 'EU' : /^America\/(New_York|Chicago|Denver|Los_Angeles|Phoenix)$/.test(z) ? 'US' : '');
	const market = $derived(picked ?? zoneCountry(session.timeZone));
	const countries = ['VN', 'SG', 'TH', 'ID', 'JP', 'KR', 'CN', 'TW', 'IN', 'MX', 'BR', 'US', 'EU'];
	const here = (p: Profile) => market !== '' && p.markets.includes(market);
	const inMarket = (p: Profile) => market === '' || here(p) || p.markets.includes('ALL');
	const shown = $derived(profiles.filter((p) => p.connectable && inMarket(p)).sort((a, b) => Number(here(b)) - Number(here(a))));
	// Step 1 is done once a connection is saved, step 2 once the test passed, step 3 once any plan is matched, step 4 once it is on.
	const done = $derived([saved, saved && !!tested?.ok, saved && Object.values(codes).some((c) => c.room), saved && enabled && Object.values(codes).some((c) => c.room)]);
	const stepsDone = $derived(done.filter(Boolean).length);
	const offered = (p: Profile) => !p.connectable && p.kind !== 'calendar';
	const sites = $derived(profiles.filter((p) => offered(p) && p.kind !== 'channel_manager' && inMarket(p)));
	const partners = $derived(profiles.filter((p) => offered(p) && p.kind === 'channel_manager' && inMarket(p)));
	const others = $derived(profiles.filter((p) => offered(p) && !inMarket(p)));
	const connectLabel = (p: Profile) => t(`channels.connect.${p.kind === 'channel_manager' && p.connect === 'ask' ? 'join' : p.connect}`);
	const pairs = $derived(remote.map((r) => ({ id: `${r.RoomID}|${r.RateID}`, label: `${r.RoomName} · ${r.RateName}` })));

	async function copyLink(l: Link) {
		const ok = await copyText(`${location.origin}/api/ical/${l.token}.ics`, document.getElementById(`ical-${l.roomTypeId}`));
		toasts.show(t(ok ? 'channels.copied' : 'channels.copyFailed', { name: l.name }));
	}

	async function load() {
		try {
			message = '';
			profiles = await api.get<Profile[]>('/api/channel/providers');
			provider = profiles[0]?.id ?? '';
			const c = await api.get<{ connection: Connection | null; maps: Map[] }>('/api/channel');
			// Long stay plans are not sold on booking sites.
			links = await api.get<Link[]>('/api/channel/ical');
		plans = (await api.get<(Plan & { monthlyRent?: number })[]>('/api/rate-plans')).filter((p) => !p.monthlyRent);
			codes = Object.fromEntries(plans.map((p) => [p.id, { room: '', rate: '' }]));
			for (const m of c.maps) codes[m.ratePlanId] = { room: m.externalRoomId, rate: m.externalRateId };
			if (c.connection) {
				({ provider, enabled } = c.connection);
				hotelId = c.connection.externalHotelId;
				baseUrl = c.connection.baseUrl;
				saved = true;
				// The test result is not stored, but a run that worked proves the connection.
				if ((await api.get<{ state?: string }>('/api/channel/status'))?.state === 'ok') tested = { ok: true };
			}
			loaded = true;
		} catch (e) {
			message = errorText(e);
		}
	}

	$effect(() => {
		load();
	});

	async function save(event?: SubmitEvent) {
		event?.preventDefault();
		message = ok = '';
		tested = null;
		try {
			await api.put('/api/channel', { mode: profile?.mode, provider, externalHotelId: hotelId, baseUrl, secretSetting, enabled });
			secretSetting = '';
			saved = true;
			ok = t('channels.saved');
			open2 = open4 = false;
		} catch (e) {
			message = errorText(e);
		}
	}

	async function test() {
		message = ok = '';
		busy = true;
		try {
			tested = await api.post<{ ok: boolean; message?: string }>('/api/channel/test');
		} catch (e) {
			message = errorText(e);
		}
		busy = false;
	}

	async function findMatches() {
		message = ok = '';
		busy = true;
		try {
			const r = await api.get<{ remote: Remote[]; suggestions: Suggestion[]; listed: boolean }>('/api/channel/remote');
			remote = r.remote;
			listed = r.listed;
			suggested = r.suggestions.length;
			for (const s of r.suggestions) codes[s.planId] = { room: s.roomId, rate: s.rateId };
			ok = r.listed ? t('channels.found', { found: r.remote.length, matched: r.suggestions.length }) : t('channels.cannotList');
		} catch (e) {
			message = errorText(e);
		}
		busy = false;
	}

	function pick(p: Plan, id: string) {
		const [room, rate] = id.split('|');
		codes[p.id] = { room, rate };
	}

	async function saveMatches() {
		message = ok = '';
		busy = true;
		try {
			for (const p of plans) {
				if (codes[p.id].room.trim()) await api.put('/api/channel/map', { ratePlanId: p.id, externalRoomId: codes[p.id].room, externalRateId: codes[p.id].rate });
			}
			ok = t('channels.matchesSaved');
			open3 = false;
		} catch (e) {
			message = errorText(e);
		}
		busy = false;
	}

	async function makeLink(body: { roomTypeId: string } | { roomId: string }) {
		message = ok = linkMessage = '';
		busy = true;
		try {
			await api.post('/api/channel/ical', body);
			links = await api.get<Link[]>('/api/channel/ical');
			ok = t('channels.linkMade');
		} catch (e) {
			linkMessage = errorText(e);
		}
		busy = false;
	}

	async function syncNow() {
		message = ok = '';
		busy = true;
		try {
			const r = await api.post<{ pushed: number; pulled: number }>('/api/channel/sync');
			ok = t('channels.synced', { pushed: r.pushed, pulled: r.pulled });
		} catch (e) {
			message = errorText(e);
		}
		busy = false;
	}
	// The catalogue sends commission text in English; the numbers are read out and set in the chosen language.
	const comm = (c: string) => {
		const m = /(\d+)% to (\d+)%/.exec(c);
		const key = /pay per click/.test(c) ? (m ? 'clickOrRange' : 'click') : m ? 'range' : '';
		return key ? t(`channels.comm.${key}`, { a: m?.[1] ?? '', b: m?.[2] ?? '' }) : c;
	};
	const stepText = (s: string, name: string) => { const k = stepKey(s, name); return k ? t(k.key, { name }) : s; };
	const pname = (p: { id: string; name: string }) => (t(`channels.provider.${p.id}`) === `channels.provider.${p.id}` ? p.name : t(`channels.provider.${p.id}`));
</script>

{#snippet site(p: Profile)}
	<details class="partner">
		<summary>
			{pname(p)}
			<StatusBadge tone={p.connect === 'ask' ? 'neutral' : 'info'}>{connectLabel(p)}</StatusBadge>
			{#if p.commission}<span class="muted">{t('channels.commission', { c: comm(p.commission) })}</span>{/if}
		</summary>
		<ol class="steps">{#each p.steps as s}<li>{stepText(s, p.name)}</li>{/each}</ol>
	</details>
{/snippet}

{#snippet feedback()}
	{#if message}<p class="notice danger" role="alert">{message}</p>{/if}
	{#if ok}<p class="notice success" role="status">{ok}</p>{/if}
{/snippet}

<svelte:head><title>{t('channels.title')} · {t('app.name')}</title></svelte:head>

<PageHeader title={t('channels.title')} note={t('channels.note')} />
<LoadState {loaded} message={anyOpen ? '' : message} what={t('channels.title')} onretry={load} />
{#if ok && !anyOpen}<p class="notice success" role="status">{ok}</p>{/if}
<Dialog title={t('channels.replace.title', { name: replacing?.name ?? '' })} bind:open={replaceOpen}>
	<p class="muted">{t('channels.replace.help')}</p>
	{#snippet actions()}
		<Button variant="quiet" onclick={() => (replaceOpen = false)}>{t('common.cancel')}</Button>
		<Button onclick={() => { replaceOpen = false; if (replacing) makeLink(replacing.body); }}>{t('channels.replace.confirm')}</Button>
	{/snippet}
</Dialog>

{#if loaded}<p class="muted">{stepsDone > 0 && stepsDone < 4 ? t('channels.stepsNext', { n: stepsDone, next: t(`channels.step${done.indexOf(false) + 1}`, { name: pname(profile ?? { id: provider, name: '' }) }) }) : t('channels.stepsDone', { n: stepsDone })}</p>{/if}
{#key ok}<ChannelRow />{/key}

<Section title={t('channels.step1')}>
		<Select label={t('channels.market')} options={[{ id: '', label: t('channels.market.all') }, ...countries.map((c) => ({ id: c, label: t(`channels.market.${c}`) }))]} value={market} onchange={(id) => (picked = id)} />
	<h3 class="sub">{t('channels.startHere')}</h3>
		<div class="choices" role="radiogroup" aria-label={t('channels.step1')}>
		{#each shown as p (p.id)}
			<label class="choice" class:on={provider === p.id}>
				<input type="radio" name="provider" value={p.id} bind:group={provider} />
				<span>
					<strong>{pname(p)}</strong>
					{#if p.recommended}<StatusBadge tone="info">{t('channels.recommended')}</StatusBadge>{/if}
					<br />
					<span class="muted">{t(`channels.mode.${p.mode}`)}{p.reaches.length ? ` · ${p.reaches.join(', ')}` : ''}</span>
				</span>
			</label>
		{/each}
		</div>
		{#if sites.length}
			<h3 class="sub">{t('channels.sitesHere')}</h3>
			<p class="muted">{t('channels.sitesNote')}</p>
			{#each sites as p (p.id)}{@render site(p)}{/each}
		{/if}
		{#if partners.length}
			<h3 class="sub">{t('channels.managersHere')}</h3>
			<p class="muted">{t('channels.partnerNote')}</p>
			{#each partners as p (p.id)}{@render site(p)}{/each}
		{/if}
		{#if others.length}
			<details class="partners">
				<summary>{t('channels.otherMarkets')}</summary>
				{#each others as p (p.id)}{@render site(p)}{/each}
			</details>
		{/if}
	</Section>

{#if loaded}
	<Section fold title={t('channels.calendarTitle')}>
		<p class="muted">{t('channels.calendarNote')}</p>
		{#if linkMessage}<p class="notice danger" role="alert">{linkMessage}</p>{/if}
		{#each links as l (l.roomTypeId)}
			<div class="feed">
				<strong>{l.name}</strong>
				{#if l.token}<code class="link" id="ical-{l.roomTypeId}">{`${location.origin}/api/ical/${l.token}.ics`}</code>{/if}
				{#if l.token}<div><Button variant="secondary" onclick={() => copyLink(l)}>{t('channels.copy')}<span class="visually-hidden"> {t('channels.copyFor', { name: l.name })}</span></Button></div>{/if}
				<div><Button variant="secondary" disabled={busy} onclick={() => askLink({ roomTypeId: l.roomTypeId }, l.name, l.token)}>{l.token ? t('channels.newLink') : t('channels.makeLink')}</Button></div>
			</div>
			{#if l.rooms.length > 1}
				<details>
					<summary>{t('channels.roomLinksOpen', { n: l.rooms.length })}</summary>
					<p class="muted">{t('channels.roomLinks', { name: l.name })}</p>
					{#each l.rooms as room (room.roomId)}
						<div class="feed">
							<strong>{t('channels.roomNumber', { number: room.number })}</strong>
							{#if room.token}<code class="link">{`${location.origin}/api/ical/${room.token}.ics`}</code>{/if}
							<div><Button variant="secondary" disabled={busy} onclick={() => askLink({ roomId: room.roomId }, t('channels.roomNumber', { number: room.number }), room.token)}>{room.token ? t('channels.newLink') : t('channels.makeLink')}</Button></div>
						</div>
					{/each}
				</details>
			{/if}
		{/each}
		<IcalImport rooms={links} />
	</Section>
{/if}

{#if profile}
	<ol class="stepList" aria-label={t('channels.stepsLabel')}>
		{#each [{ title: t('channels.step2', { name: pname(profile) }), done: done[1], saved, can: true, go: () => (open2 = true) }, { title: t('channels.step3'), done: done[2], can: saved, go: () => (open3 = true) }, { title: t('channels.step4'), done: done[3], can: saved, go: () => (open4 = true) }] as st (st.title)}
			<li>
				<Button variant={st.can ? 'secondary' : 'quiet'} disabled={!st.can} reason={t('channels.stepNeeds')} onclick={st.go}>{st.title}</Button>
				<StatusBadge tone={st.done ? 'success' : st.saved ? 'warning' : 'neutral'}>{st.done ? t('channels.stepDone') : st.saved ? t('channels.stepUntested') : t('channels.stepTodo')}</StatusBadge>
			</li>
		{/each}
	</ol>
	<span id="channel-step2"></span>
	<SidePanel title={t('channels.step2', { name: pname(profile) })} bind:open={open2}>
		{@render feedback()}
		<form class="stack" onsubmit={save}>
		{#if !profile.verified}<p class="notice" role="note">{t('channels.unverified')}</p>{/if}
		{#if !profile.bookings}<p class="notice" role="note">{t('channels.noBookings')}</p>{/if}
		<ol class="steps">
			{#each profile.steps as s (s)}<li>{stepText(s, profile.name)}</li>{/each}
		</ol>
		<FormGrid>
		{#if profile.fields.includes('hotelId')}<Field label={t('channels.hotelId')} bind:value={hotelId} />{/if}
		{#if profile.fields.includes('baseUrl')}<Field label={t('channels.baseUrl')} placeholder="https://" bind:value={baseUrl} />{/if}
		{#if profile.fields.includes('secret')}
			<Field label={t('channels.secret')} bind:value={secretSetting} placeholder={saved ? t('channels.secretKept') : ''} />
			<p class="muted wide">{profile.secretHint} {t('channels.secretNote')}</p>
		{/if}
		</FormGrid>
		<div class="row">
			<Button type="submit">{t('common.save')}</Button>
			<Button variant="secondary" disabled={busy || !saved} onclick={test}>{t('channels.test')}</Button>
		</div>
		{#if tested}
			<p role="status" class="notice" class:success={tested.ok} class:danger={!tested.ok}>{tested.ok ? t('channels.testOk') : t('channels.testFailed', { reason: tested.message ?? '' })}</p>
		{/if}
	</form>
	</SidePanel>
{/if}

{#if saved}
	<span id="channel-step3"></span>
	<SidePanel title={t('channels.step3')} bind:open={open3}>
		{@render feedback()}
		<p class="muted">{t('channels.mappingNote')}</p>
		<div><Button variant="secondary" disabled={busy} onclick={findMatches}>{t('channels.findMatches')}</Button></div>
		{#each plans as p (p.id)}
			<div class="map">
				<strong>{pname(p)}</strong>
				{#if listed}
					<Select label={t('channels.theirs')} options={[{ id: '|', label: t('channels.none') }, ...pairs]} value={`${codes[p.id].room}|${codes[p.id].rate}`} onchange={(id) => pick(p, id)} />
				{:else}
					<Field label={t('channels.roomCode')} bind:value={codes[p.id].room} />
					<Field label={t('channels.rateCode')} bind:value={codes[p.id].rate} />
				{/if}
			</div>
		{/each}
		<div><Button disabled={busy} onclick={saveMatches}>{t('channels.saveMatches')}</Button></div>
	</SidePanel>

	<SidePanel title={t('channels.step4')} bind:open={open4}>
		{@render feedback()}
		<Checkbox label={t('channels.enabled')} bind:checked={enabled} />
		<div class="row">
			<Button disabled={busy} onclick={() => save()}>{t('common.save')}</Button>
			<Button variant="secondary" onclick={syncNow} disabled={busy || !enabled}>{t('channels.syncNow')}</Button>
			<Button variant="quiet" href="/setup/sync-log">{t('channels.openLog')}</Button>
		</div>
	</SidePanel>
{/if}

<style>
	.stepList {
		list-style: none;
		margin: 0;
		padding: 0;
		display: flex;
		flex-direction: column;
		padding-inline: var(--space-4);
		border: var(--border-width) solid var(--color-border);
		border-radius: var(--radius-card);
		background: var(--color-surface);
	}
	.stepList li + li {
		border-block-start: var(--border-width) solid var(--color-divider);
	}
	/* a long translated step wraps instead of pushing its badge off a 320px phone */
	.stepList :global(.reasoned) {
		min-inline-size: 0;
	}
	.stepList :global(.button) {
		min-inline-size: 0;
		white-space: normal;
		text-align: start;
	}
	.stepList :global(.button:disabled) {
		justify-content: flex-start;
		padding-inline: 0;
		border-color: transparent;
		background: transparent;
	}
	.stepList li {
		padding-block: var(--space-3);
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: var(--gap-related);
	}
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
	}
	.partner {
		padding: 0 var(--space-3) var(--space-3);
		border: var(--border-width) solid var(--color-border);
		border-radius: var(--radius-md);
	}
	summary {
		padding-block: var(--space-3);
	}
	.partner summary {
		cursor: pointer;
	}
	.choice.on {
		border-color: var(--color-focus);
	}
	.steps {
		margin: 0;
		padding-inline-start: var(--space-6);
		display: flex;
		flex-direction: column;
		gap: var(--space-2);
	}
	.map {
		display: grid;
		grid-template-columns: repeat(auto-fit, minmax(min(var(--card-min), 100%), 1fr));
		gap: var(--gap-related);
		align-items: end;
	}
	.feed {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: var(--gap-related);
		padding-block: var(--space-2);
	}
	.feed strong {
		min-inline-size: var(--label-width);
	}
	.feed code {
		flex: 1 1 var(--card-min);
		overflow-wrap: anywhere;
	}
	.row {
		display: flex;
		flex-wrap: wrap;
		gap: var(--gap-related);
	}
	.muted {
		color: var(--color-text-muted);
	}
	.partners > summary {
		font: var(--font-heading);
		cursor: pointer;
	}
	.sub {
		font: var(--font-heading);
		margin: 0;
	}

	.link {
		user-select: all;
		overflow-wrap: anywhere;
	}

	.stack {
		display: flex;
		flex-direction: column;
		gap: var(--gap-related);
	}
</style>
