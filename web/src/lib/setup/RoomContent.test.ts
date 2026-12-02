import { render, screen, fireEvent, within, waitFor } from '@testing-library/svelte';
import { beforeEach, expect, test, vi } from 'vitest';
import { ApiError } from '#lib/api.ts';
import RoomContent from './RoomContent.svelte';

const get = vi.hoisted(() => vi.fn());
const put = vi.hoisted(() => vi.fn());
const post = vi.hoisted(() => vi.fn());
const del = vi.hoisted(() => vi.fn());
vi.mock('#lib/api.ts', async (original) => ({ ...(await original<typeof import('#lib/api.ts')>()), api: { get, put, post, delete: del } }));

type Photo = { id: string; caption: string; width: number; height: number };
const photo = (id: string): Photo => ({ id, caption: `Caption ${id}`, width: 800, height: 600 });
const room = (id: string, name: string, more: object = {}) => ({ id, name, beds: '1 king bed', sizeM2: 24, photos: [] as Photo[], descriptions: {} as Record<string, string>, auto: [] as string[], ...more });
const deluxe = () => room('r1', 'Deluxe', { photos: [photo('p1'), photo('p2')], descriptions: { en: 'Quiet', es: 'Tranquila', fr: 'Calme' }, auto: ['es'] });

beforeEach(() => {
	get.mockReset();
	put.mockReset().mockResolvedValue(undefined);
	post.mockReset().mockResolvedValue({ id: 'new' });
	del.mockReset().mockResolvedValue(undefined);
});

async function open(r = deluxe()) {
	get.mockResolvedValue([r]);
	render(RoomContent, { slug: 'inn' });
	await fireEvent.click(await screen.findByRole('button', { name: `Edit ${r.name}` }));
	return within(await screen.findByRole('dialog', { name: r.name }));
}
// jsdom has no createImageBitmap, and the files here are under the limit, so shrinkPhoto passes them on.
const textbox =(panel: ReturnType<typeof within>) => panel.getByLabelText('Description, up to 300 characters') as HTMLTextAreaElement;
const type = (panel: ReturnType<typeof within>, value: string) => fireEvent.input(textbox(panel), { target: { value } });
const save = (panel: ReturnType<typeof within>) => fireEvent.click(panel.getByRole('button', { name: 'Save room' }));
const png = new File(['x'], 'view.png', { type: 'image/png' });

test('rows without photos come first and show the languages written', async () => {
	get.mockResolvedValue([deluxe(), room('r2', 'Suite')]);
	render(RoomContent, { slug: 'inn' });
	await screen.findByText('Suite');
	const rows = screen.getAllByRole('row').slice(1);
	expect(rows[0]).toHaveTextContent('Suite');
	expect(rows[0]).toHaveTextContent('No photo');
	expect(rows[0]).toHaveTextContent('0 photos');
	expect(rows[1]).toHaveTextContent('2 photos');
	expect(rows[1]).toHaveTextContent('Description in 3 of 10 languages');
	expect(rows[1]).toHaveTextContent('1 king bed');
	expect(rows[1].querySelector('img')).toHaveAttribute('src', '/api/public/inn/photos/p1?w=400');
	expect(screen.getByRole('link', { name: 'Rooms' })).toHaveAttribute('href', '/rooms'); // where beds, size and amenities are set
	expect(screen.queryByRole('searchbox')).toBeNull();
});

test('10 room types get a search box that filters by name', async () => {
	get.mockResolvedValue(Array.from({ length: 10 }, (_, i) => room(`r${i}`, `Room ${i}`)));
	render(RoomContent, { slug: 'inn' });
	const search = await screen.findByRole('searchbox');
	await fireEvent.input(search, { target: { value: 'room 7' } });
	await waitFor(() => expect(screen.getAllByRole('row')).toHaveLength(2));
	await fireEvent.input(search, { target: { value: 'zzz' } });
	await screen.findByText('No room type matches');
});

test('no room types asks for one first, with its link', async () => {
	get.mockResolvedValue([]);
	render(RoomContent, { slug: 'inn' });
	await screen.findByRole('heading', { name: 'Add a room type first' });
	expect(screen.getByRole('link', { name: 'Add a room type' })).toHaveAttribute('href', '/rooms');
});

test('a list that did not load can be tried again', async () => {
	get.mockRejectedValueOnce(new ApiError(500, 'internal', 'Something went wrong.')).mockResolvedValue([deluxe()]);
	render(RoomContent, { slug: 'inn' });
	await fireEvent.click(await screen.findByRole('button', { name: 'Try again' }));
	await screen.findByText('Deluxe');
});

test('at 6 photos Add is gone and says to remove one', async () => {
	const panel = await open(room('r1', 'Deluxe', { photos: [1, 2, 3, 4, 5, 6].map((n) => photo(`p${n}`)) }));
	expect(panel.getByRole('heading', { name: 'Photos (6 of 6)' })).toBeInTheDocument();
	expect(panel.queryByLabelText('Add a photo')).toBeNull();
	expect(panel.getByText('Remove one to add another')).toBeInTheDocument();
});

test('a chosen photo uploads at once, with progress', async () => {
	let done!: (v: { id: string }) => void;
	post.mockReturnValue(new Promise((r) => (done = r)));
	const panel = await open();
	expect(panel.getByRole('button', { name: 'Add a photo' })).toBeInTheDocument(); // the app's own file button
	await fireEvent.change(document.querySelector('input[type=file]')!, { target: { files: [png] } });
	await panel.findByText('Uploading');
	await waitFor(() => expect(post).toHaveBeenCalledWith('/api/site/photos', { kind: 'room', roomTypeId: 'r1', caption: '', data: 'eA==' }));
	done({ id: 'new' });
	await panel.findByRole('heading', { name: 'Photos (3 of 6)' });
	expect(panel.queryByText('Uploading')).toBeNull();
});

test('a refused photo states the limit and keeps the others', async () => {
	post.mockRejectedValue(new ApiError(413, 'too_large', 'That file is too large.'));
	const panel = await open();
	await fireEvent.change(document.querySelector('input[type=file]')!, { target: { files: [png] } });
	expect(await panel.findByRole('alert')).toHaveTextContent('view.png was not added. Use a JPEG, PNG or WebP picture of up to 2 MB.');
	expect(panel.getByRole('heading', { name: 'Photos (2 of 6)' })).toBeInTheDocument();
});

test('Show first moves a photo to the front', async () => {
	const panel = await open();
	await fireEvent.click(panel.getByRole('button', { name: 'Show first' }));
	expect(put).toHaveBeenCalledWith('/api/site/photos/p2/cover', {});
	await waitFor(() => expect(panel.getAllByRole('img')[0]).toHaveAttribute('src', '/api/public/inn/photos/p2?w=400'));
});

test('removing a photo asks first', async () => {
	const panel = await open();
	await fireEvent.click(panel.getAllByRole('button', { name: 'Remove' })[0]);
	expect(del).not.toHaveBeenCalled();
	await fireEvent.click(await screen.findByRole('button', { name: 'Remove photo' }));
	expect(del).toHaveBeenCalledWith('/api/site/photos/p1');
	await panel.findByRole('heading', { name: 'Photos (1 of 6)' });
});

test('the language list shows each state, and Save room sends what changed', async () => {
	const panel = await open();
	expect(panel.getByRole('option', { name: 'English: written' })).toBeInTheDocument();
	expect(panel.getByRole('option', { name: 'Español: machine draft' })).toBeInTheDocument();
	expect(panel.getByRole('option', { name: 'Português: empty' })).toBeInTheDocument();
	expect(textbox(panel)).toHaveAttribute('maxlength', '300');
	await type(panel, 'Very quiet');
	await fireEvent.change(panel.getByLabelText('Language'), { target: { value: 'fr' } });
	expect(textbox(panel).value).toBe('Calme');
	await type(panel, '');
	await fireEvent.input(panel.getAllByLabelText('Caption')[1], { target: { value: 'Desk' } });
	await save(panel);
	await screen.findByText('Description in 2 of 10 languages');
	expect(put.mock.calls).toEqual([
		['/api/site/photos/p2', { caption: 'Desk' }],
		['/api/site/rooms/r1/texts/en', { body: 'Very quiet' }],
		['/api/site/rooms/r1/texts/fr', { body: '' }]
	]);
	expect(screen.queryByRole('dialog', { name: 'Deluxe' })).toBeNull();
});

test('closing with unsaved text asks first', async () => {
	const panel = await open();
	await type(panel, 'Changed');
	await fireEvent.click(panel.getByRole('button', { name: 'Close' }));
	expect(panel.getByText('Discard your changes?')).toBeInTheDocument();
	await fireEvent.click(panel.getByRole('button', { name: 'Keep editing' }));
	expect(textbox(panel).value).toBe('Changed');
});

test('a failed save keeps the text and shows an error', async () => {
	put.mockRejectedValue(new ApiError(500, 'internal', 'Something went wrong.'));
	const panel = await open();
	await type(panel, 'Changed');
	await save(panel);
	expect(await panel.findByRole('alert')).toHaveTextContent('The room was not saved. Try again.');
	expect(textbox(panel).value).toBe('Changed');
});

test('translating fills the empty languages and keeps unsaved text', async () => {
	post.mockResolvedValue({ created: 1 });
	const panel = await open();
	await type(panel, 'Unsaved');
	get.mockResolvedValue([{ ...deluxe(), descriptions: { ...deluxe().descriptions, pt: 'Calmo' }, auto: ['es', 'pt'] }]);
	await fireEvent.click(panel.getByRole('button', { name: 'Translate the empty languages' }));
	expect(post).toHaveBeenCalledWith('/api/site/rooms/r1/translate', { from: 'en' });
	await panel.findByText('Languages filled: 1');
	expect(textbox(panel).value).toBe('Unsaved');
	await fireEvent.change(panel.getByLabelText('Language'), { target: { value: 'pt' } });
	expect(textbox(panel).value).toBe('Calmo');
});

test.each([
	[503, 'translation_off', 'Automatic translation is not set up on this server.'],
	[502, 'translation_failed', 'The translation service did not answer. Nothing was changed.']
])('translation answering %i shows the reason', async (status, code, words) => {
	post.mockRejectedValue(new ApiError(status, code, 'server words'));
	const panel = await open();
	await fireEvent.click(panel.getByRole('button', { name: 'Translate the empty languages' }));
	expect(await panel.findByRole('alert')).toHaveTextContent(words);
});
