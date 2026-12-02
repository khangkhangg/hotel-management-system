import { expect, test } from 'vitest';
import { readBase64 } from './file.ts';

test('a Blob, such as a shrunk photo, reads as base64 without being passed off as a File', async () => {
	expect(await readBase64(new Blob(['hi'], { type: 'text/plain' }))).toBe('aGk=');
});
