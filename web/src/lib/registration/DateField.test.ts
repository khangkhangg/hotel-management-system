import { render, screen } from '@testing-library/svelte';
import userEvent from '@testing-library/user-event';
import { expect, test, vi } from 'vitest';
import DateFieldHost from './DateFieldHost.test.svelte';

const t = (key: string) => key;

test('three words-and-numbers selects build an ISO date, with the month named in the guest language', async () => {
	const onvalue = vi.fn();
	render(DateFieldHost, { label: 'Birth', locale: 'vi', from: 1990, to: 1992, t, onvalue });
	const month = screen.getByLabelText('reg.month');
	expect([...(month as HTMLSelectElement).options].some((o) => /tháng/i.test(o.text))).toBe(true);
	await userEvent.selectOptions(screen.getByLabelText('reg.year'), '1991');
	await userEvent.selectOptions(month, '2');
	expect(onvalue).toHaveBeenLastCalledWith('');
	await userEvent.selectOptions(screen.getByLabelText('reg.day'), '9');
	expect(onvalue).toHaveBeenLastCalledWith('1991-02-09');
});

test('a day the month does not have gives no date', async () => {
	const onvalue = vi.fn();
	render(DateFieldHost, { label: 'Birth', locale: 'en', from: 1990, to: 1992, t, onvalue });
	await userEvent.selectOptions(screen.getByLabelText('reg.year'), '1991');
	await userEvent.selectOptions(screen.getByLabelText('reg.month'), '2');
	await userEvent.selectOptions(screen.getByLabelText('reg.day'), '30');
	expect(onvalue).toHaveBeenLastCalledWith('');
});

test('an empty date shows what each select is for', () => {
	render(DateFieldHost, { label: 'Birth', locale: 'en', from: 1990, to: 1992, t, onvalue: vi.fn() });
	for (const name of ['reg.day', 'reg.month', 'reg.year']) expect((screen.getByLabelText(name) as HTMLSelectElement).options[0].text).toBe(name);
});
