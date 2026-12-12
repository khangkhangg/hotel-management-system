<script lang="ts">
	import Button from './Button.svelte';
	import type { IconName } from './Icon.svelte';

	/** The app's own file button: the browser's file control stays hidden. */
	type Props = { label: string; icon?: IconName; accept?: string; capture?: 'user' | 'environment'; disabled?: boolean; onfile: (file: File) => void };
	let { label, accept, capture, icon, disabled = false, onfile }: Props = $props();
	let input: HTMLInputElement;
</script>

<Button variant="secondary" {icon} {disabled} onclick={() => input.click()}>{label}</Button>
<input
	bind:this={input}
	type="file"
	{accept} {capture} aria-label={label}
	hidden
	onchange={(event) => {
		const file = event.currentTarget.files?.[0];
		event.currentTarget.value = '';
		if (file) onfile(file);
	}}
/>
