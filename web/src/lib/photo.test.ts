import { afterEach, expect, test, vi } from 'vitest';
import { shrinkPhoto } from './photo.ts';

afterEach(() => {
	vi.restoreAllMocks();
	vi.unstubAllGlobals();
});

const photo = (bytes: number) => new File([new Uint8Array(bytes)], 'p.jpg', { type: 'image/jpeg' });

test('a photo within 2 MB is sent as it is', async () => {
	const small = photo(1000);
	expect(await shrinkPhoto(small)).toBe(small);
});

test('a large photo is redrawn at 2048 pixels as a JPEG', async () => {
	vi.stubGlobal('createImageBitmap', vi.fn(async () => ({ width: 4000, height: 3000, close() {} })));
	const draw = vi.fn();
	vi.spyOn(HTMLCanvasElement.prototype, 'getContext').mockReturnValue({ drawImage: draw, fillRect() {} } as never);
	const out = new Blob(['x'], { type: 'image/jpeg' });
	vi.spyOn(HTMLCanvasElement.prototype, 'toBlob').mockImplementation((done) => done(out));
	expect(await shrinkPhoto(photo(3 << 20))).toBe(out);
	expect(draw).toHaveBeenCalledWith(expect.anything(), 0, 0, 2048, 1536);
});

test('a site photo is redrawn to at most 1200 pixels wide even when it is under 2 MB', async () => {
	vi.stubGlobal('createImageBitmap', vi.fn(async () => ({ width: 1600, height: 1000, close() {} })));
	const draw = vi.fn();
	vi.spyOn(HTMLCanvasElement.prototype, 'getContext').mockReturnValue({ drawImage: draw, fillRect() {} } as never);
	const out = new Blob(['x'], { type: 'image/jpeg' });
	vi.spyOn(HTMLCanvasElement.prototype, 'toBlob').mockImplementation((done) => done(out));
	expect(await shrinkPhoto(photo(1000), 1200)).toBe(out);
	expect(draw).toHaveBeenCalledWith(expect.anything(), 0, 0, 1200, 750);
});

test('a file the browser cannot read is passed on for the server to refuse', async () => {
	vi.stubGlobal('createImageBitmap', vi.fn(async () => Promise.reject(new Error('bad'))));
	const large = photo(3 << 20);
	expect(await shrinkPhoto(large)).toBe(large);
});
