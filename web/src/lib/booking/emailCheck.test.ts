import { expect, test } from 'vitest';
import { emailLooksWrong } from './emailCheck.ts';

test('an empty email is fine because it is optional, a typed one needs an @ and a dot after it', () => {
	expect(emailLooksWrong('')).toBe(false);
	expect(emailLooksWrong('ana@example.com')).toBe(false);
	expect(emailLooksWrong('ana@example')).toBe(true);
	expect(emailLooksWrong('ana.example.com')).toBe(true);
	expect(emailLooksWrong('a b@example.com')).toBe(true);
});
