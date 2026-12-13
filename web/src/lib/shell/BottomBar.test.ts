import { render, screen, fireEvent } from '@testing-library/svelte';
import { expect, test, vi } from 'vitest';
import BottomBar from './BottomBar.svelte';
import { session } from '#lib/session.svelte.ts';

vi.mock('$app/state', () => ({ page: { url: new URL('http://x/today') } }));

test('the owner sheet starts with the nav groups, then the account rows', async () => {
	session.current = { user: { id: 'u', name: 'Linh Nguyen', email: 'l@x' }, organization: { id: 'o', name: 'S' }, memberships: [{ propertyId: '', propertyName: '', role: 'owner' }], viewAs: '' };
	render(BottomBar, { items: [], more: [{ id: 'hotel', label: 'Hotel', items: [] }, { id: 'people', label: 'People', items: [] }], user: 'Linh Nguyen', role: 'Owner', onsignout: vi.fn() });
	await fireEvent.click(screen.getByRole('button', { name: 'More' }));
	const sheet = screen.getByRole('dialog', { name: 'More' });
	expect(sheet).toHaveTextContent(/View as.*Language.*Help and shortcuts.*Sign out/s);
	expect(sheet.querySelector('h2')!.compareDocumentPosition(sheet.querySelector('.account')!) & Node.DOCUMENT_POSITION_FOLLOWING).toBeTruthy();
	expect(sheet.querySelectorAll('.account')).toHaveLength(1);
});

test('a count sits on the icon as a badge, not under the label', () => {
	render(BottomBar, {
		items: [{ id: 'inbox', href: '/inbox', label: 'Inbox', icon: 'inbox' }],
		more: [], user: '', role: 'front_desk', onsignout: vi.fn(), counts: { inbox: { text: '2' } }
	});
	const link = screen.getByRole('link', { name: /Inbox/ });
	expect(link.querySelector('.glyph .count')?.textContent).toBe('2');
	expect(link.querySelector('.label .count, :scope > .count')).toBeNull();
});

test('the sheet names the hotel above the operator line and has a close button you can see', async () => {
	session.current = { user: { id: 'u', name: 'Linh Nguyen', email: 'l@x' }, organization: { id: 'o', name: 'Hotel Riverside' }, memberships: [{ propertyId: '', propertyName: 'Hotel Riverside', role: 'owner' }], viewAs: '' } as never;
	render(BottomBar, { items: [], more: [{ id: 'hotel', label: 'Hotel', items: [] }], user: 'Linh Nguyen', role: 'Owner', onsignout: vi.fn() });
	await fireEvent.click(screen.getByRole('button', { name: 'More' }));
	const sheet = screen.getByRole('dialog', { name: 'More' });
	expect(sheet.querySelector('.sheethead')).toHaveTextContent(/Hotel Riverside.*by /s);
	const close = sheet.querySelector<HTMLButtonElement>('.sheethead button')!;
	await fireEvent.click(close);
	expect(screen.queryByRole('dialog', { name: 'More' })).toBeNull();
});

test('a long phone menu folds every group but the one holding the open screen', async () => {
	const screenItem = (id: string) => ({ id, href: `/${id}`, label: id, icon: 'inbox' as const });
	const more = [{ id: 'hotel', label: 'Hotel', items: [screenItem('today')] }, { id: 'admin', label: 'Admin', items: Array.from({ length: 11 }, (_, i) => screenItem(`s${i}`)) }];
	render(BottomBar, { items: [], more, user: '', role: 'owner', onsignout: vi.fn() });
	await fireEvent.click(screen.getByRole('button', { name: 'More' }));
	expect([...screen.getByRole('dialog').querySelectorAll('details')].map((d) => d.open)).toEqual([true, false]);
});

test('the phone sheet starts with the group holding Money open', async () => {
	const screenItem = (id: string) => ({ id, href: `/${id}`, label: id, icon: 'inbox' as const });
	const more = [{ id: 'admin', label: 'Admin', items: [screenItem('money')] }, { id: 'hotel', label: 'Hotel', items: Array.from({ length: 11 }, (_, i) => screenItem(`s${i}`)) }];
	render(BottomBar, { items: [], more, user: '', role: 'owner', onsignout: vi.fn() });
	await fireEvent.click(screen.getByRole('button', { name: 'More' }));
	expect([...screen.getByRole('dialog').querySelectorAll('details')].map((d) => d.open)).toEqual([true, false]);
});
