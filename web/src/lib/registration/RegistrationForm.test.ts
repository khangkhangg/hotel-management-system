import { render, screen, waitFor } from '@testing-library/svelte';
import { expect, test, vi } from 'vitest';
import RegistrationForm from './RegistrationForm.svelte';

const get = vi.hoisted(() => vi.fn());
vi.mock('#lib/api.ts', async (original) => ({ ...(await original<object>()), api: { get } }));

// The record that arrives replaces the form, so anything typed before it was wiped (date of birth, sex).
test('no field takes input before the record has loaded', async () => {
	let done: (r: unknown) => void = () => {};
	get.mockImplementation((url: string) => (url.endsWith('/registration') ? new Promise((r) => (done = r)) : Promise.reject(new Error('generic form'))));
	render(RegistrationForm, { id: 'r1', guestName: 'Ana Reyes', onsaved: () => {} });
	expect(screen.queryByLabelText(/Date of birth/)).toBeNull();
	expect(screen.queryByLabelText(/Sex/)).toBeNull();
	done({ people: [] });
	await waitFor(() => expect(screen.getByLabelText(/Date of birth/)).toBeInTheDocument());
	expect(screen.getByLabelText(/Sex/)).toBeInTheDocument();
});
