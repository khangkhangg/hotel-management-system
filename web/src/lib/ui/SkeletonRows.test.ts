import { render } from '@testing-library/svelte';
import { afterEach, expect, test } from 'vitest';
import { loadLocale, setLocale } from '../i18n.ts';
import SkeletonRows from './SkeletonRows.svelte';

afterEach(() => setLocale('en'));

test('the hidden loading word follows the staff language', async () => {
	await loadLocale('es');
	setLocale('es');
	const { container } = render(SkeletonRows, { rows: 1 });
	expect(container.querySelector('.visually-hidden')?.textContent).toBe('Cargando');
});
