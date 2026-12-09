<script lang="ts">
	import DateField from './DateField.svelte';
	let { onvalue, ...rest }: { onvalue: (v: string) => void; label: string; locale: string; from: number; to: number; t: (k: string) => string } = $props();
	let value = $state('');
	$effect(() => onvalue(value));
</script>

<DateField bind:value {...rest} />
