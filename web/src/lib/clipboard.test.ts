import { afterEach, expect, test, vi } from 'vitest';
import { copyText } from './clipboard.ts';

afterEach(() => vi.unstubAllGlobals());

test('copies the text and reports it', async () => {
	const writeText = vi.fn().mockResolvedValue(undefined);
	vi.stubGlobal('navigator', { clipboard: { writeText } });
	expect(await copyText('https://x.test/a.ics')).toBe(true);
	expect(writeText).toHaveBeenCalledWith('https://x.test/a.ics');
});

test('selects the text for the person to copy when the clipboard refuses', async () => {
	vi.stubGlobal('navigator', { clipboard: { writeText: vi.fn().mockRejectedValue(new Error('denied')) } });
	const el = document.createElement('code');
	el.textContent = 'https://x.test/a.ics';
	document.body.append(el);
	expect(await copyText('https://x.test/a.ics', el)).toBe(false);
	expect(getSelection()?.toString()).toBe('https://x.test/a.ics');
});
