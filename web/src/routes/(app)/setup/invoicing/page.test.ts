import { render, screen } from '@testing-library/svelte';
import { expect, test, vi } from 'vitest';
import Page from './+page.svelte';

vi.mock('#lib/api.ts', () => ({
	api: { get: vi.fn(async () => ({ provider: 'manual', values: {}, set: {}, providers: [{ id: 'manual', name: 'Manual', summary: 'Staff make the invoice.', fields: [] }, { id: 'custom', name: 'Custom endpoint', summary: 'Your system.', fields: [{ key: 'url', label: 'Address', secret: false, required: true }] }], secretsKey: true, tested: null })), put: vi.fn(), post: vi.fn() },
	errorText: (e: unknown) => String(e)
}));

test('the manual provider has nothing to connect, so its card is not titled "Connect Manual"', async () => {
	render(Page);
	await screen.findByText('Staff make the invoice.', { selector: 'span, p, div' });
	expect(screen.queryByRole('heading', { name: 'Connect Manual' })).toBeNull();
	expect(screen.getByRole('heading', { name: 'Manual invoices' })).toBeInTheDocument();
});
