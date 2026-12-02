// A logo under 0.6 as wide as it is high is tall, one over 1.6 is wide, the rest are square-ish.
export function shapeOf(img: { naturalWidth: number; naturalHeight: number }): 'tall' | 'wide' | 'square' {
	const r = img.naturalWidth / (img.naturalHeight || 1);
	return r < 0.6 ? 'tall' : r > 1.6 ? 'wide' : 'square';
}
