import { render, screen } from '@testing-library/svelte';
import { expect, test, vi } from 'vitest';
import Page from './+page.svelte';

const entry = (actor: object, i: number) => ({ id: String(i), at: '2026-11-22T08:30:00Z', actor, viewAs: '', action: 'alert.opened', target: { type: 'alert', id: 'a', label: 'unpaid_arrival' }, before: null, after: { text: 'Room 101 has not paid' }, reason: '' });
vi.mock('#lib/api.ts', () => ({
	api: { get: vi.fn(async (p: string) => (p.startsWith('/api/activity') ? { items: [entry({ id: null, name: '', role: 'system:alerts' }, 1), entry({ id: 'u', name: 'Linh', role: 'owner' }, 2)], nextCursor: null } : [])) },
	errorText: (e: unknown) => String(e)
}));

test('a system row has no empty gap where the role of a person would be, and the text is a sentence', async () => {
	render(Page);
	const rows = await screen.findAllByRole('button', { name: /raised an alert: Room 101 has not paid/ });
	expect(rows).toHaveLength(2);
	expect(rows[0].querySelector('.meta')!.children).toHaveLength(1);
	expect(rows[1].querySelector('.meta')!.children).toHaveLength(2);
});
