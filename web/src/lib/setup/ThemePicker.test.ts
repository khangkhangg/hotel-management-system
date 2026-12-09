import { render, screen, fireEvent, within } from '@testing-library/svelte';
import type { ComponentProps } from 'svelte';
import { beforeEach, expect, test, vi } from 'vitest';
import ThemePicker from './ThemePicker.svelte';
import { toasts } from '#lib/ui/toast.svelte.ts';

const get = vi.hoisted(() => vi.fn());
const put = vi.hoisted(() => vi.fn());
const phone = vi.hoisted(() => ({ current: false }));
vi.mock('#lib/api.ts', () => ({ api: { get, put }, errorText: (e: unknown) => String(e) }));
vi.mock('#lib/guest/themes/index.ts', () => ({ themes: { classic: {}, elegant: {}, retreat: {} } }));
vi.mock('#lib/guest/narrow.ts', () => ({ below: () => phone }));

const full = {
	slug: 'inn',
	theme: 'classic',
	texts: { en: { description: 'Quiet', tagline: 'By the river' } },
	photos: [{ id: 'p1', cover: true }]
};
const bare = { slug: 'inn', theme: 'classic', texts: {}, photos: [] };
const show = (site: ComponentProps<typeof ThemePicker>['site'] = full, version = 'a') =>render(ThemePicker, { site, version });
const frame = () => screen.getByTitle(/^Preview of /) as HTMLIFrameElement;
const address = () => frame().getAttribute('src');

beforeEach(() => {
	phone.current = false;
	toasts.clear();
	get.mockReset().mockResolvedValue([]);
	put.mockReset().mockResolvedValue(undefined);
});

test('lists only the built themes, with the live one chosen', () => {
	show();
	expect(screen.getByText('Live now: Classic')).toBeInTheDocument();
	expect(screen.getAllByRole('radio').map((r) => (r as HTMLInputElement).value)).toEqual(['classic', 'elegant', 'retreat']);
	expect(screen.getByRole('radio', { name: /Classic/ })).toBeChecked();
	expect(screen.queryByRole('button', { name: 'Use this theme' })).toBeNull();
});

test('choosing a row changes only the preview address and sends nothing', async () => {
	show();
	expect(address()).toBe('/book/inn?preview=1&theme=classic&lang=en');
	await fireEvent.click(screen.getByRole('radio', { name: /Retreat/ }));
	expect(address()).toBe('/book/inn?preview=1&theme=retreat&lang=en');
	await fireEvent.change(screen.getByLabelText('Preview language'), { target: { value: 'ar' } });
	expect(address()).toBe('/book/inn?preview=1&theme=retreat&lang=ar');
	expect(screen.getByRole('link', { name: 'Open in a new tab' })).toHaveAttribute('href', address());
	expect(put).not.toHaveBeenCalled();
});

test('the preview is 390px for Phone and 1280px for Desktop', async () => {
	show();
	expect(frame().style.width).toBe('390px');
	await fireEvent.click(screen.getByRole('button', { name: 'Desktop' }));
	expect(frame().style.width).toBe('1280px');
});

test('Use this theme saves, and Undo saves the old name', async () => {
	show();
	await fireEvent.click(screen.getByRole('radio', { name: /Retreat/ }));
	await fireEvent.click(screen.getByRole('button', { name: 'Use this theme' }));
	expect(put).toHaveBeenCalledWith('/api/site/theme', { theme: 'retreat' });
	expect(await screen.findByText('Live now: Retreat')).toBeInTheDocument();
	expect(screen.queryByRole('button', { name: 'Use this theme' })).toBeNull();
	expect(toasts.items[0].message).toBe('Theme changed to Retreat');
	expect(toasts.items[0].undo?.label).toBe('Undo');
	toasts.items[0].undo!.run();
	expect(put).toHaveBeenLastCalledWith('/api/site/theme', { theme: 'classic' });
	expect(await screen.findByText('Live now: Classic')).toBeInTheDocument();
	expect(screen.getByRole('radio', { name: /Classic/ })).toBeChecked();
});

test('a failed save keeps the choice and says so', async () => {
	put.mockRejectedValue(new Error('down'));
	show();
	await fireEvent.click(screen.getByRole('radio', { name: /Retreat/ }));
	await fireEvent.click(screen.getByRole('button', { name: 'Use this theme' }));
	expect(await screen.findByText('The theme was not saved. Try again.')).toBeInTheDocument();
	expect(screen.getByRole('radio', { name: /Retreat/ })).toBeChecked();
	expect(screen.getByText('Live now: Classic')).toBeInTheDocument();
});

test('a rate limit says to wait, not that the theme failed', async () => {
	put.mockRejectedValue(Object.assign(new Error('slow'), { status: 429, retryAfter: 600 }));
	show();
	await fireEvent.click(screen.getByRole('radio', { name: /Retreat/ }));
	await fireEvent.click(screen.getByRole('button', { name: 'Use this theme' }));
	expect(await screen.findByText('Too many changes just now. Wait 10 minutes, then save again.')).toBeInTheDocument();
});

test('shows at most 3 hints', async () => {
	get.mockResolvedValue([{ photos: [] }, { photos: [] }]);
	show(bare);
	await vi.waitFor(() =>
		expect(within(screen.getByRole('list')).getAllByRole('link').map((a) => a.textContent)).toEqual(['Add a cover photo', 'Add a description', '2 room types have no photo'])
	);
	expect(get).toHaveBeenCalledWith('/api/site/rooms');
});

test('gives no room hint when the rooms route is missing, and suggests Retreat for a cover photo', async () => {
	get.mockRejectedValue(new Error('404'));
	show();
	expect(screen.getByRole('radio', { name: /Retreat/ })).toHaveAccessibleName(/Suggested: you have a cover photo/);
	await Promise.resolve();
	expect(screen.queryByRole('list')).toBeNull();
});

test('a preview that did not load says so and can be tried again', async () => {
	show();
	const first = frame();
	await fireEvent.load(first);
	expect(screen.getByText('The preview did not load')).toBeInTheDocument();
	await fireEvent.click(screen.getByRole('button', { name: 'Try again' }));
	expect(screen.queryByText('The preview did not load')).toBeNull();
	expect(frame()).not.toBe(first);
});

test('a new version reloads the preview', async () => {
	const view = show();
	const first = frame();
	await view.rerender({ site: full, version: 'b' });
	expect(frame()).not.toBe(first);
});

test('on a phone Preview opens the page full screen with Back and Use this theme', async () => {
	phone.current = true;
	show();
	expect(screen.queryByTitle(/^Preview of /)).toBeNull();
	await fireEvent.click(screen.getByRole('radio', { name: /Retreat/ }));
	await fireEvent.click(screen.getByRole('button', { name: 'Preview' }));
	const dialog = screen.getByRole('dialog', { name: 'Preview of Retreat' });
	expect(within(dialog).getByTitle('Preview of Retreat')).toHaveAttribute('src', '/book/inn?preview=1&theme=retreat&lang=en');
	expect(within(dialog).getByRole('button', { name: 'Back' })).toBeInTheDocument();
	await fireEvent.click(within(dialog).getByRole('button', { name: 'Use this theme' }));
	expect(put).toHaveBeenCalledWith('/api/site/theme', { theme: 'retreat' });
	await vi.waitFor(() => expect(screen.queryByRole('dialog')).toBeNull());
});
