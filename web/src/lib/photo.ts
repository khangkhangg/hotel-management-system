const MAX_BYTES = 2 * 1024 * 1024; // the server's photo limit
const MAX_SIDE = 2048;

/** A phone photo over the limit is redrawn smaller as a JPEG. Anything the browser cannot read is passed on unchanged. */
export async function shrinkPhoto(file: File): Promise<Blob> {
	if (file.size <= MAX_BYTES) return file;
	try {
		const image = await createImageBitmap(file);
		const scale = Math.min(1, MAX_SIDE / Math.max(image.width, image.height));
		const canvas = document.createElement('canvas');
		canvas.width = Math.round(image.width * scale);
		canvas.height = Math.round(image.height * scale);
		const draw = canvas.getContext('2d')!;
		draw.fillStyle = 'white'; // a see-through PNG would turn black as a JPEG
		draw.fillRect(0, 0, canvas.width, canvas.height);
		draw.drawImage(image, 0, 0, canvas.width, canvas.height);
		image.close();
		return await new Promise((done) => canvas.toBlob((out) => done(out ?? file), 'image/jpeg', 0.85));
	} catch {
		return file;
	}
}
