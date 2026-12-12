import { fireEvent, render, screen } from '@testing-library/svelte';
import { expect, test, vi } from 'vitest';
import { applyLocale, loadLocale } from '#lib/i18n.ts';
import Page from './+page.svelte';

vi.mock('#lib/api.ts', () => ({
	api: { get: vi.fn(async () => ({ provider: 'manual', values: {}, set: {}, providers: [{ id: 'manual', name: 'Manual', summary: 'Staff make the invoice.', fields: [] }, { id: 'custom', name: 'Custom endpoint', summary: 'Your system.', fields: [{ key: 'url', label: 'Address', secret: false, required: true }] }], secretsKey: true, tested: null })), put: vi.fn(), post: vi.fn() },
	errorText: (e: unknown) => String(e)
}));

test('the manual provider has nothing to connect, so its card is not titled "Connect Manual"', async () => {
	render(Page);
	await screen.findByText(/^Staff make the invoice/ , { selector: 'span, p, div' });
	expect(screen.queryByRole('heading', { name: 'Connect Manual' })).toBeNull();
	expect(screen.getByRole('heading', { name: 'Manual invoices' })).toBeInTheDocument();
});

test('a grey save button says why', async () => {
	render(Page);
	const save = await screen.findByRole('button', { name: 'Save connection' });
	expect(save).toBeDisabled();
	expect(save).toHaveAccessibleDescription('Nothing to save. These are already the saved settings.');
	await fireEvent.click(screen.getByRole('radio', { name: /Custom endpoint/ }));
	expect(save).toBeDisabled();
	expect(save).toHaveAccessibleDescription('Fill in: Endpoint address');
	await fireEvent.input(screen.getByLabelText('Endpoint address'), { target: { value: 'https://a.test' } });
	expect(screen.getByRole('button', { name: 'Save connection' })).toBeEnabled(); // a new element: the reason's wrapper is gone
});

test('provider names and descriptions follow the staff language', async () => {
	await loadLocale('vi');
	applyLocale('vi');
	render(Page);
	expect(await screen.findByRole('radio', { name: /Điểm cuối tùy chỉnh/ })).toBeInTheDocument();
	expect(screen.getByRole('heading', { name: 'Hóa đơn Thủ công' })).toBeInTheDocument();
	applyLocale('en');
});
