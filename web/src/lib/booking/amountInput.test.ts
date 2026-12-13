import { cleanup, fireEvent, render } from '@testing-library/svelte';
import { afterEach, expect, test } from 'vitest';
import Field from '#lib/ui/Field.svelte';
import { amountExample, liveAmount, liveQuantity, parseMoney, parseQuantity } from './money.ts';

afterEach(cleanup);

function field(format: (v: string) => string, value = '') {
	const view = render(Field, { props: { label: 'Amount', value, format } });
	const input = view.getByLabelText('Amount') as HTMLInputElement;
	return {
		input,
		put: (text: string) => fireEvent.input(input, { target: { value: text } }),
		type: async (keys: string) => { for (const k of keys) await fireEvent.input(input, { target: { value: input.value + k } }); }
	};
}
const vnd = (v: string) => liveAmount(v, 'VND');

test('a decimal part VND does not have is refused, never joined', async () => {
	for (const text of ['1500000,5', '1,5', '8874500,00', '1.5']) {
		for (const before of ['', '8,874,500']) {
			for (const way of ['put', 'type'] as const) {
				const f = field(vnd, way === 'put' ? before : '');
				await f[way](text);
				expect(parseMoney(f.input.value, 'VND'), `${way} ${text} over "${before}" shows ${f.input.value}`).toBeNull();
				cleanup();
			}
		}
	}
});

test('thousands separators keep working while typing, pasting and deleting', async () => {
	const f = field(vnd);
	await f.type('1500000');
	expect(f.input.value).toBe('1,500,000');
	await f.put('2.500.000');
	expect(f.input.value).toBe('2,500,000');
	await f.put('2,500,00');
	expect(f.input.value).toBe('250,000');
	await f.put('');
	await f.type('1,500');
	expect(f.input.value).toBe('1,500');
});

test('a minus sign or letters stay on screen and are refused', async () => {
	for (const text of ['-1', 'abc']) {
		const f = field(vnd);
		await f.type(text);
		expect(f.input.value).toBe(text);
		expect(parseMoney(f.input.value, 'VND')).toBeNull();
		cleanup();
	}
});

test('a comma that is no thousands separator is not dropped from a quantity', async () => {
	const f = field(liveQuantity);
	await f.type('1,5');
	expect(parseQuantity(f.input.value)).toBeNull();
});

test('the example amount is in the hotel currency', () => {
	expect(amountExample('VND')).toBe('500,000');
	expect(amountExample('USD')).toBe('12.50');
});
