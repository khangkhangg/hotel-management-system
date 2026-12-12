import { render, screen, within } from '@testing-library/svelte';
import userEvent from '@testing-library/user-event';
import { expect, test, vi, beforeEach } from 'vitest';
import CheckInOnline from './CheckInOnline.svelte';

const { get, put } = vi.hoisted(() => ({ get: vi.fn(), put: vi.fn() }));
vi.mock('#lib/api.ts', () => ({ api: { get, put }, ApiError: class extends Error { code = ''; } }));

const t = (key: string, p: Record<string, unknown> = {}) => key + (p.count ? ` ${p.count}` : '');
beforeEach(() => {
	get.mockReset().mockResolvedValue({ status: '', people: 0, photoDays: 30, form: undefined });
	put.mockReset().mockResolvedValue(undefined);
	sessionStorage.clear();
});

test('the guest sees one closed row first, with no form fields', async () => {
	render(CheckInOnline, { token: 'tok', t });
	expect(await screen.findByRole('button', { name: /manage.checkin.title/ })).toBeInTheDocument();
	expect(screen.getByText('manage.checkin.hint')).toBeInTheDocument();
	expect(screen.queryByLabelText(/reg.fullName/)).toBeNull();
});

test('tapping the row opens the form with one Send button in the bottom bar, and passport data never goes to browser storage', async () => {
	render(CheckInOnline, { token: 'tok', t, locale: 'en' });
	await userEvent.click(await screen.findByRole('button', { name: /manage.checkin.title/ }));
	expect(document.querySelector('input[type=date]')).toBeNull();
	const name = await screen.findByLabelText(/reg.fullName/);
	await userEvent.type(name, 'Anna Meyer');
	await userEvent.type(screen.getByLabelText(/reg.documentNumber/), 'C01X00T47');
	expect(sessionStorage.length + localStorage.length).toBe(0);
	await userEvent.click(screen.getByRole('button', { name: 'manage.checkin.send' }));
	// the required fields are still empty, so nothing is sent and the form says what is missing
	expect(put).not.toHaveBeenCalled();
	expect(await screen.findByRole('alert')).toHaveTextContent('manage.checkin.missing');
	// the first empty required field takes the focus, so the message and the field are both on screen
	expect(within(screen.getByRole('group', { name: /reg.dateOfBirth/ })).getByLabelText('reg.day')).toHaveFocus();
});

test('the booking guest name is already in the form', async () => {
	render(CheckInOnline, { token: 'tok', t, name: 'Cy Dao' });
	await userEvent.click(await screen.findByRole('button', { name: /manage.checkin.title/ }));
	expect(await screen.findByLabelText(/reg.fullName/)).toHaveValue('Cy Dao');
});
