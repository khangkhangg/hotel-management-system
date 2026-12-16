import { render } from '@testing-library/svelte';
import { expect, test, vi } from 'vitest';
import Page from './+page.svelte';

vi.mock('$app/navigation', () => ({ goto: vi.fn() }));

test('the Money page draws a skeleton while it sends the person to the first Money tab', () => {
	const { container } = render(Page);
	expect(container.querySelector('.skeleton')).not.toBeNull();
});
