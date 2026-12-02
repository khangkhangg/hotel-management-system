import { fireEvent, render } from '@testing-library/svelte';
import { expect, test, vi } from 'vitest';
import { createBooking } from '../booking.svelte.ts';
import Crest from '../themes/busy/Crest.svelte';
import { full } from '../themes/fixtures.ts';
import Logo from './Logo.svelte';

vi.mock('$app/state', () => ({ page: { params: { slug: 'a1' }, url: new URL('http://x/book/a1'), data: {} } }));

const withLogo = () => createBooking(() => ({ ...full.info, site: { ...full.info.site, logo: 'lg1' } }), 'a1', { preview: false });
async function loaded(component: typeof Logo | typeof Crest, w: number, h: number) {
	const { container } = render(component, { b: withLogo() });
	const img = container.querySelector('img')!;
	Object.defineProperty(img, 'naturalWidth', { value: w });
	Object.defineProperty(img, 'naturalHeight', { value: h });
	await fireEvent.load(img);
	return container;
}

test('a tall logo is padded onto a neutral chip, a wide or square one is not', async () => {
	expect((await loaded(Logo, 96, 512)).querySelector('img.tall')).not.toBeNull();
	expect((await loaded(Logo, 512, 96)).querySelector('img.tall')).toBeNull();
	expect((await loaded(Logo, 256, 256)).querySelector('img.tall')).toBeNull();
});

test('the busy crest widens for a wide logo and keeps its arch for the rest', async () => {
	expect((await loaded(Crest, 512, 96)).querySelector('.crest.wide')).not.toBeNull();
	expect((await loaded(Crest, 256, 256)).querySelector('.crest.wide')).toBeNull();
	expect((await loaded(Crest, 96, 512)).querySelector('img.tall')).not.toBeNull();
});
