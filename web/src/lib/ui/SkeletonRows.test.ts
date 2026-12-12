import { render } from '@testing-library/svelte';
import { expect, test } from 'vitest';
import { loadLocale, setLocale } from '../i18n.ts';
import SkeletonRows from './SkeletonRows.svelte';
import StatTile from './StatTile.svelte';

test('the hidden loading words are in the chosen language, never English in Vietnamese', async () => {
	await loadLocale('vi');
	setLocale('vi');
	try {
		const a = render(SkeletonRows, {});
		const b = render(StatTile, { label: 'x', value: '1', loading: true });
		expect(a.container.querySelector('.visually-hidden')?.textContent).toBe('Đang tải');
		expect(b.container.querySelector('.visually-hidden')?.textContent).toBe('Đang tải');
	} finally {
		setLocale('en');
	}
});
