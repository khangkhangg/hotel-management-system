import { render, screen } from '@testing-library/svelte';
import userEvent from '@testing-library/user-event';
import { expect, test, vi } from 'vitest';
import PhotoViewer from './PhotoViewer.svelte';

const t = (key: string, p: Record<string, unknown> = {}) => key + (p.n ? ` ${p.n}/${p.total}` : '');
const photos = [
	{ src: '/a.jpg', caption: 'Lobby' },
	{ src: '/b.jpg', caption: 'Pool' }
];

test('the viewer shows one photo, moves with Previous and Next, and stops at the ends', async () => {
	render(PhotoViewer, { photos, start: 0, t, onclose: vi.fn() });
	expect(screen.getByText('Lobby')).toBeInTheDocument();
	expect(screen.getByText('guest.photoOf 1/2')).toBeInTheDocument();
	const prev = screen.getByRole('button', { name: 'guest.previous' });
	const next = screen.getByRole('button', { name: 'guest.nextPhoto' });
	expect(prev).toBeDisabled();
	await userEvent.click(next);
	expect(screen.getByText('Pool')).toBeInTheDocument();
	expect(next).toBeDisabled();
	await userEvent.click(prev);
	expect(screen.getByText('Lobby')).toBeInTheDocument();
});
