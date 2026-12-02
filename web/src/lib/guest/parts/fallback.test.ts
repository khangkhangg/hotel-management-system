import { render } from '@testing-library/svelte';
import { expect, test, vi } from 'vitest';
import { createBooking } from '../booking.svelte.ts';
import { full } from '../themes/fixtures.ts';
import Policies from './about/Policies.svelte';

vi.mock('$app/state', () => ({ page: { params: { slug: 'a1' }, url: new URL('http://x/book/a1') } }));

test('owner text the hotel has not translated says so, and names the language it is shown in', () => {
	const info = { ...full.info, defaultLocale: 'en', site: { ...full.info.site, auto: {}, texts: { en: { checkIn: 'Free until 2 days before.' } } } };
	const b = createBooking(() => info, 'a1', { preview: false });
	b.locale = 'fr';
	const { container } = render(Policies, { b });
	expect(container.textContent).toContain('Free until 2 days before.');
	expect(container.textContent).toContain('Le texte de l’hôtel n’est pas encore traduit');
	b.locale = 'en';
});
