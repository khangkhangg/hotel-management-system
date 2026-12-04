import { describe, expect, test } from 'vitest';
import en from '../../messages/en.json' with { type: 'json' };
import vi from '../../messages/staff.vi.json' with { type: 'json' };
import es from '../../messages/staff.es.json' with { type: 'json' };
import zh from '../../messages/staff.zh-Hans.json' with { type: 'json' };
import pt from '../../messages/staff.pt.json' with { type: 'json' };

// Every word on the sign-in page, the demo door and the code step.
const keys = Object.keys(en).filter((k) => /^(signIn|code)\./.test(k)).concat(['shell.language', 'shell.demoBanner', 'common.close', 'error.invalid_credentials', 'error.too_many_attempts', 'error.google_not_invited', 'error.google_failed', 'error.no_access', 'error.email_failed', 'error.too_many_codes', 'error.code_wrong', 'error.code_expired', 'error.code_cancelled', 'error.unknown']);
// Same word in the other language is fine for these.
const same = new Set<string>(['signIn.email']); // Vietnamese writes Email as Email

describe.each([['vi', vi], ['es', es], ['zh-Hans', zh], ['pt', pt]] as const)('sign-in words in %s', (_code, words) => {
	const w = words as Record<string, string>;
	test('every key is translated, not missing or left in English', () => {
		const e = en as Record<string, string>;
		const bad = keys.filter((k) => !same.has(k) && (w[k] === undefined || w[k] === e[k]));
		expect(bad).toEqual([]);
	});
	test('keeps the same {placeholders} as English', () => {
		const e = en as Record<string, string>;
		const ph = (s: string) => (s.match(/\{\w+\}/g) ?? []).sort().join();
		expect(keys.filter((k) => w[k] !== undefined && ph(w[k]) !== ph(e[k]))).toEqual([]);
	});
});

test('every demo role has a one-line description in English and the staff languages', () => {
	for (const r of ['owner', 'manager', 'front_desk', 'revenue', 'housekeeping', 'kitchen'])
		for (const w of [en, vi, es, zh, pt]) expect((w as Record<string, string>)[`signIn.about.${r}`], r).toBeTruthy();
});
