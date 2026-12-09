import { render, screen, fireEvent, within } from '@testing-library/svelte';
import { expect, test, vi } from 'vitest';
import Page from './+page.svelte';

const get = vi.hoisted(() => vi.fn());
const del = vi.hoisted(() => vi.fn());
const put = vi.hoisted(() => vi.fn());
vi.mock('#lib/api.ts', () => ({ api: { get, delete: del, put, post: vi.fn() }, errorText: (e: unknown) => String(e) }));

const site = { slug: 'inn', catalog: ['wifi', 'pool'], texts: { en: { description: 'A quiet hotel' }, es: { description: 'Un hotel' } }, amenities: ['wifi'], photos: [{ id: 'p1', caption: 'Lobby', cover: false }], auto: { es: ['description'] } };

test('each language is a row with its state, and Edit opens a panel that saves it', async () => {
	get.mockResolvedValue(site);
	put.mockReset();
	put.mockResolvedValue({});
	render(Page);
	const rows = await screen.findAllByRole('listitem');
	const row = (name: string) => rows.find((r) => within(r).queryByText(name, { exact: true, selector: 'bdi' }))!;
	expect(within(row('English')).getByText('Written')).toBeInTheDocument();
	expect(within(row('Español')).getByText('Machine draft')).toBeInTheDocument();
	expect(within(row('Français')).getByText('Not written')).toBeInTheDocument();
	await fireEvent.click(within(row('Español')).getByRole('button', { name: 'Edit Español' }));
	const panel = await screen.findByRole('dialog', { name: 'Text in Español' });
	expect(within(panel).getByText(/A translation service wrote some of these texts/)).toBeInTheDocument();
	await fireEvent.input(within(panel).getByLabelText('About the hotel'), { target: { value: 'Un hotel tranquilo' } });
	await fireEvent.click(within(panel).getByRole('button', { name: 'Save' }));
	expect(put).toHaveBeenCalledWith('/api/site/texts/es/description', { body: 'Un hotel tranquilo' });
});

test('the checklist link to the policies opens the text editor straight away', async () => {
	get.mockResolvedValue(site);
	history.replaceState(null, '', '/setup/site-content#policies');
	render(Page);
	expect(await screen.findByRole('dialog', { name: 'Text in English' })).toBeInTheDocument();
	history.replaceState(null, '', '/');
});

test('a photo caption is edited in a panel', async () => {
	get.mockResolvedValue(site);
	put.mockReset();
	put.mockResolvedValue({});
	render(Page);
	await fireEvent.click(await screen.findByRole('button', { name: 'Edit caption' }));
	const panel = await screen.findByRole('dialog', { name: 'Photo caption' });
	await fireEvent.input(within(panel).getByLabelText('Caption'), { target: { value: 'Lobby at night' } });
	await fireEvent.click(within(panel).getByRole('button', { name: 'Save' }));
	expect(put).toHaveBeenCalledWith('/api/site/photos/p1', { caption: 'Lobby at night' });
});

test('the amenities are edited in a panel', async () => {
	get.mockResolvedValue(site);
	put.mockReset();
	put.mockResolvedValue({});
	render(Page);
	await fireEvent.click(await screen.findByRole('button', { name: 'Edit amenities' }));
	const panel = await screen.findByRole('dialog', { name: 'Amenities' });
	await fireEvent.click(within(panel).getByLabelText('Pool'));
	await fireEvent.click(within(panel).getByRole('button', { name: 'Save' }));
	expect(put).toHaveBeenCalledWith('/api/site/amenities', { codes: ['wifi', 'pool'] });
});

test('removing a photo asks first and names the effect', async () => {
	get.mockResolvedValue({ slug: 'inn', catalog: [], texts: {}, amenities: [], photos: [{ id: 'p1', caption: 'Lobby' }], auto: {} });
	del.mockResolvedValue({});
	render(Page);
	await fireEvent.click(await screen.findByRole('button', { name: 'Remove' }));
	expect(del).not.toHaveBeenCalled();
	const dialog = await screen.findByRole('dialog', { name: 'Remove this photo?' });
	await fireEvent.click(within(dialog).getByRole('button', { name: 'Remove photo' }));
	expect(del).toHaveBeenCalledWith('/api/site/photos/p1');
});

test('keeping the photo leaves it in place', async () => {
	get.mockResolvedValue({ slug: 'inn', catalog: [], texts: {}, amenities: [], photos: [{ id: 'p1', caption: 'Lobby' }], auto: {} });
	del.mockClear();
	render(Page);
	await fireEvent.click(await screen.findByRole('button', { name: 'Remove' }));
	await fireEvent.click(within(await screen.findByRole('dialog')).getByRole('button', { name: 'Keep photo' }));
	expect(del).not.toHaveBeenCalled();
});

test('a policy is edited in the panel and the acceptance setting is saved', async () => {
	get.mockResolvedValue({ ...site, policyAck: true });
	put.mockReset();
	put.mockResolvedValue({});
	render(Page);
	await fireEvent.click(await screen.findByRole('button', { name: 'Edit English' }));
	const panel = await screen.findByRole('dialog', { name: 'Text in English' });
	await fireEvent.input(within(panel).getByLabelText('Pets'), { target: { value: 'No pets' } });
	await fireEvent.click(within(panel).getByRole('button', { name: 'Save' }));
	expect(put).toHaveBeenCalledWith('/api/site/texts/en/pets', { body: 'No pets' });
	expect(put).toHaveBeenCalledTimes(1);
	await fireEvent.click(await screen.findByRole('switch', { name: 'Guests must tick that they read the hotel policies' }));
	expect(put).toHaveBeenCalledWith('/api/site/policy-ack', { required: false });
});

test('the tagline field stops at the length the server accepts and counts', async () => {
	get.mockResolvedValue(site);
	render(Page);
	await fireEvent.click(await screen.findByRole('button', { name: 'Edit English' }));
	expect(await screen.findByLabelText('One-line tagline')).toHaveAttribute('maxlength', '120');
});

test('every language row has the same short Edit button, so the badges line up; the language stays in its name', async () => {
	get.mockReset();
	put.mockResolvedValue({});
	get.mockResolvedValue(site);
	render(Page);
	const button = await screen.findByRole('button', { name: 'Edit Español' });
	expect(button.querySelector('.visually-hidden')?.textContent).toBe('Español');
	expect(button.textContent?.replace('Español', '').trim()).toBe('Edit');
});

test('the caption field and photo picker come before the photo list, and photos have alt text', async () => {
	get.mockResolvedValue(site);
	render(Page);
	const caption = (await screen.findAllByLabelText('Caption'))[0];
	const list = document.querySelector('ul.gallery')!;
	expect(caption.compareDocumentPosition(list) & Node.DOCUMENT_POSITION_FOLLOWING).toBeTruthy();
	expect(list.querySelector('img')!.getAttribute('alt')).toBeTruthy();
});
