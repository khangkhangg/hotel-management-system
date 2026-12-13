<script lang="ts">
	import { t } from '#lib/i18n.ts';
	type Props = {
		label: string;
		type?: 'text' | 'date' | 'email' | 'tel' | 'time' | 'number' | 'password' | 'search' | 'month';
		value?: string;
		placeholder?: string;
		autocomplete?: AutoFill;
		inputmode?: 'numeric' | 'decimal' | 'text' | 'email' | 'tel' | 'search';
		error?: string;
	/** A password field with a Show and Hide button. */
	reveal?: boolean;
	/** A short word after the text, such as a currency code. */
	unit?: string;
	onblur?: () => void;
	/** A time field uses the browser's own time picker (guest forms) instead of the 24-hour text box. */
	native?: boolean;
	/** Rewrites the text as it is typed, such as grouping the digits of an amount. */
	format?: (text: string) => string;
	/** A character limit: sets maxlength and shows a live counter from 80 percent. */
	maxlength?: number;
	/** Shows a multi-line box of this many rows instead of one line. */
	rows?: number;
};
let { label, type = 'text', value = $bindable(), placeholder, autocomplete, inputmode, error, reveal = false, unit, onblur, rows, format, maxlength, native = false }: Props = $props();
	let shown = $state(false);
	const id = $props.id();
	// The browser counts UTF-16 units, so it is never looser than the server, which counts characters. Names typed decomposed count 3 per letter; phones usually send composed text.
	const near = $derived(maxlength !== undefined && String(value ?? '').length >= maxlength * 0.8);
	const describedby = $derived([error ? `${id}-error` : '', near ? `${id}-count` : ''].filter(Boolean).join(' ') || undefined);
</script>

<div class="field">
	<label for={id}>{label}</label>
	<div class="control">
	{#if rows}
		<textarea {id} {rows} {value} {placeholder} {maxlength} aria-describedby={describedby} oninput={(event) => (value = event.currentTarget.value)}></textarea>
	{:else}
	<input
		{id}
		type={(reveal && shown) || (type === 'time' && !native) ? 'text' : type}
			pattern={type === 'time' && !native ? '([01][0-9]|2[0-3]):[0-5][0-9]' : undefined}
		dir={reveal || ['email', 'tel', 'number'].includes(type) ? 'ltr' : undefined}
		{value}
		placeholder={type === 'time' && !native ? 'HH:MM' : placeholder}
		{autocomplete}
		inputmode={type === 'time' && !native ? 'numeric' : inputmode}
		aria-invalid={error ? 'true' : undefined}
		aria-describedby={describedby}
			maxlength={type === 'time' && !native ? 5 : maxlength}
		oninput={(event) => {
			const el = event.currentTarget;
			if (!format) return void (value = el.value);
			// keep the caret after the same number of digits it followed before
			const kept = el.value.slice(0, el.selectionStart ?? el.value.length).replace(/\D/g, '').length;
			const atEnd = el.selectionStart === el.value.length;
			const before = String(value ?? '');
			// How many digits follow each separator.
				const tails = (s: string) => s.split(/[.,]/).map((_, i, parts) => parts.slice(i).join('').length).slice(1);
			const next = format(el.value);
			const last = tails(el.value).at(-1);
				if (last !== undefined && !tails(next).includes(last) && !/^\d{1,3}([.,]\d{3})+$/.test(el.value)) {
				let a = 0;
				while (a < el.value.length && before[a] === el.value[a]) a++;
				let b = 0;
				while (b < Math.min(before.length, el.value.length) - a && before.at(-1 - b) === el.value.at(-1 - b)) b++;
				// Dropping a typed separator would join the digits, so the text stays for the parser to refuse.
				if (/[.,]/.test(el.value.slice(a, el.value.length - b)) || format(before) !== before) return void (value = el.value);
			}
			value = el.value = next;
			let at = el.value.length;
			if (!atEnd) for (let seen = (at = 0); at < el.value.length && seen < kept; at++) if (/\d/.test(el.value[at])) seen++;
			el.setSelectionRange(at, at);
		}}
		{onblur}
	/>
	{/if}
	{#if unit}<span class="unit" aria-hidden="true">{unit}</span>{/if}
		{#if reveal}<button type="button" class="reveal" onclick={() => (shown = !shown)}>{shown ? t('signIn.hide') : t('signIn.show')}</button>{/if}
	</div>
	{#if near}<p id="{id}-count" class="count" aria-live="polite">{t('field.count', { n: String(String(value ?? '').length), max: String(maxlength) })}</p>{/if}
	{#if error}<p id="{id}-error" class="error">{error}</p>{/if}
</div>

<style>
	.field {
		display: flex;
		flex-direction: column;
		gap: var(--gap-tight);
	}
	label {
		font: var(--font-label);
		color: var(--color-text-subtle);
	}
	textarea {
		box-sizing: border-box;
		inline-size: 100%;
		padding: var(--space-2) var(--space-3);
		border: var(--border-width) solid var(--color-border-input);
		border-radius: var(--radius-control);
		background: var(--color-surface);
		color: var(--color-text);
		font: var(--font-input);
		resize: vertical;
	}
	textarea:focus-visible {
		outline: var(--border-width-strong) solid var(--color-focus);
		outline-offset: var(--border-width-strong);
	}
	input {
		box-sizing: border-box;
		inline-size: 100%;
		block-size: var(--control-height);
		padding-inline: var(--space-3);
		border: var(--border-width) solid var(--color-border-input);
		border-radius: var(--radius-control);
		background: var(--color-surface);
		color: var(--color-text);
		font: var(--font-input);
	}
	input[aria-invalid='true'] {
		border-color: var(--color-status-danger-dot);
	}
	input:focus-visible {
		outline: var(--border-width-strong) solid var(--color-focus);
		outline-offset: var(--border-width-strong);
	}
	.count {
		margin: 0;
		font: var(--font-caption);
		color: var(--color-text-subtle);
		text-align: end;
	}
	.error {
		margin: 0;
		font: var(--font-caption);
		color: var(--color-status-danger-fg);
	}
	.control {
		position: relative;
		display: flex;
	}
	.unit {
		position: absolute;
		inset-block: 0;
		inset-inline-end: var(--space-3);
		display: flex;
		align-items: center;
		color: var(--color-text-subtle);
		font: var(--font-caption);
		pointer-events: none;
	}
	input:has(+ .unit) {
		padding-inline-end: calc(var(--space-3) * 2 + 3ch);
	}
	input:has(+ .reveal) {
		padding-inline-end: calc(var(--control-height) + var(--space-3));
	}
	.reveal {
		position: absolute;
		inset-block: 0;
		inset-inline-end: 0;
		min-inline-size: var(--control-height);
		padding-inline: var(--space-3);
		border: 0;
		background: none;
		color: var(--color-action-ink);
		font: var(--font-label);
		cursor: pointer;
	}
	.reveal:focus-visible {
		outline: var(--border-width-strong) solid var(--color-focus);
		outline-offset: calc(-1 * var(--border-width-strong));
	}
</style>
