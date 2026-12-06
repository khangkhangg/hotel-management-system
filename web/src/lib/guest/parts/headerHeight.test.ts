import { expect, test, vi } from 'vitest';
import { headerHeight } from './headerHeight.ts';

test('the header height is written to the root and follows resizes', () => {
	let fire: () => void = () => {};
	vi.stubGlobal('ResizeObserver', class { constructor(cb: () => void) { fire = cb; } observe() {} disconnect() {} });
	const root = document.createElement('div');
	const header = document.createElement('header');
	Object.defineProperty(header, 'offsetHeight', { value: 74, configurable: true });
	const action = headerHeight(header, root);
	expect(root.style.getPropertyValue('--guest-header-h')).toBe('74px');
	Object.defineProperty(header, 'offsetHeight', { value: 99, configurable: true });
	fire();
	expect(root.style.getPropertyValue('--guest-header-h')).toBe('99px');
	action.destroy();
	expect(root.style.getPropertyValue('--guest-header-h')).toBe('');
});
