<script lang="ts">
	import { formatMoney } from '#lib/booking/money.ts';
	import Button from '#lib/ui/Button.svelte';
	import type { Kiosk } from './kiosk.svelte.ts';

	let { kiosk }: { kiosk: Kiosk } = $props();
	const due = $derived(kiosk.visit!.due!);
</script>

<section data-part="pay" aria-labelledby="k-pay">
	<h1 id="k-pay">{kiosk.t('guest.kiosk.pay.title')}</h1>
	<p>{kiosk.t('guest.kiosk.pay.due')}</p>
	<p data-part="amount"><bdi>{formatMoney(due.amount, due.currency, kiosk.locale)}</bdi></p>
	<p data-part="hint">{kiosk.t('guest.kiosk.pay.note')}</p>
	<div data-part="actions"><Button onclick={() => kiosk.finish(kiosk.paper)}>{kiosk.t('guest.kiosk.pay.desk')}</Button></div>
</section>
