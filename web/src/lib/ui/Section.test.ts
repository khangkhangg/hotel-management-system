import { render } from '@testing-library/svelte';
import { createRawSnippet } from 'svelte';
import { expect, test, vi } from 'vitest';
import Section from './Section.svelte';

const children = createRawSnippet(() => ({ render: () => '<p>body</p>' }));

test.each([[true, 1], [false, 0]])('a fold section is closed on a phone (%s)', (phone, folds) => {
	vi.stubGlobal('matchMedia', () => ({ matches: phone, addEventListener() {}, removeEventListener() {} }));
	const { container } = render(Section, { title: 'Weekly', fold: true, children });
	expect(container.querySelectorAll('details:not([open])')).toHaveLength(folds);
	vi.unstubAllGlobals();
});
