import { render, screen, fireEvent } from '@testing-library/svelte';
import { expect, test, vi } from 'vitest';
import { session } from '#lib/session.svelte.ts';
import InvoiceBlock from './InvoiceBlock.svelte';

const get = vi.hoisted(() => vi.fn());
vi.mock('#lib/api.ts', async (original) => ({ ...(await original<object>()), api: { get, post: vi.fn() } }));

function as(role: string) {
	session.current = { user: { id: 'u', name: 'U', email: 'u@x' }, organization: { id: 'o', name: 'O' }, memberships: [{ propertyId: 'p', propertyName: 'P', role }], viewAs: '' } as never;
	session.activeProperty = 'p';
}

test('with no seller details the desk is told before any form opens, and who can set them', async () => {
	as('front_desk');
	get.mockImplementation(async (path: string) => (path.includes('/invoice-settings') ? { vatPercent: 8, provider: 'manual', legalName: '', taxCode: '', address: '' } : { invoice: null }));
	render(InvoiceBlock, { folioId: 'f1', balance: 0, total: 5000, currency: 'USD', guestName: 'Kara' });
	await fireEvent.click(await screen.findByRole('button', { name: 'Issue invoice' }));
	expect((await screen.findAllByText(/Seller details are not set. Ask the owner/)).length).toBeGreaterThan(0);
	expect(document.querySelector('dialog[open], [role=dialog][open]')).toBeNull();
});
