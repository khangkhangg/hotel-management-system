<script lang="ts">
	import { api } from '#lib/api.ts';
	import { formatWhen } from '#lib/format.ts';
	import { t } from '#lib/i18n.ts';
	import Section from '#lib/ui/Section.svelte';

	// Guests whose last message has no answer yet. Reading it does not answer it, so it stays here until the desk replies. Answering them is the front desk's job, so they show where the desk works.
	type Thread = { reservationId: string; guest: string; last: string; lastSender: string; lastAt: string };
	const SHOWN = 3;
	let waiting = $state<Thread[]>([]);
	$effect(() => {
		api.get<Thread[]>('/api/messages')
			.then((l) => (waiting = l.filter((x) => x.lastSender === 'guest')))
			.catch(() => (waiting = []));
	});
</script>

{#if waiting.length}
	<Section title={t('messages.waitingTitle', { count: waiting.length })}>
		<ul>
			{#each waiting.slice(0, SHOWN) as th (th.reservationId)}
				<li>
					<a href="/messages?reservation={encodeURIComponent(th.reservationId)}"><span class="who"><strong>{th.guest}</strong><span class="said">{th.last}</span></span><span class="when">{formatWhen(th.lastAt)}</span></a>
				</li>
			{/each}
		</ul>
		{#if waiting.length > SHOWN}<a class="more" href="/messages">{t('messages.seeAll', { count: waiting.length })}</a>{/if}
	</Section>
{/if}

<style>
	ul {
		list-style: none;
		margin: 0;
		padding: 0;
		display: flex;
		flex-direction: column;
		gap: var(--space-1);
	}
	li a {
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: var(--gap-related);
		padding: var(--space-2) var(--space-3);
		border-radius: var(--radius-md);
		color: var(--color-text);
		text-decoration: none;
	}
	.who {
		display: flex;
		flex-direction: column;
		min-inline-size: 0;
	}
	.said {
		color: var(--color-text-muted);
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
	}
	.when {
		flex: none;
		color: var(--color-text-muted);
		font: var(--font-caption);
	}
	.more {
		color: var(--color-action-ink);
		font: var(--font-control);
	}
	@media (hover: hover) {
		li a:hover {
			background: var(--color-button-quiet-bg-hover);
		}
	}
	li a:focus-visible {
		outline: var(--border-width-strong) solid var(--color-focus);
		outline-offset: var(--border-width-strong);
	}
</style>
