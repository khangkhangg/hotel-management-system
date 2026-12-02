<script lang="ts">
	// Reserved place on the stay page for the "Your room" card (wifi and door help). Another helper fills it in later with `token` and `t`: it shows nothing for now.
	type Props = { token: string; t: (key: string, params?: Record<string, string | number>) => string };
	const props: Props = $props();
</script>

<div data-room-card-slot hidden data-has-token={props.token ? 'yes' : 'no'}></div>
