import { afterEach, expect, test } from 'vitest';
import { applyLocale } from './i18n.ts';
import { roleName } from './nav.ts';

afterEach(() => applyLocale('en'));

test('a role is named in the staff language, and an unknown role is shown readable', () => {
	expect(roleName('front_desk')).toBe('Front desk');
	applyLocale('vi');
	expect(roleName('front_desk')).toBe('Lễ tân');
	expect(roleName('night_auditor')).toBe('night auditor');
});
