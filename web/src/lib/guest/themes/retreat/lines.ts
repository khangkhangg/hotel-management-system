/** The words in at most 3 lines, with the longest line as short as it can be. */
export function threeLines(text: string): string[] {
	const words = text.split(/\s+/).filter(Boolean);
	if (words.length <= 2) return [words.join(' ')]; // two lines would leave a wide gap at the indent
	if (words.length <= 3) return words;
	let best: string[] = [];
	let score = Infinity;
	for (let i = 1; i < words.length - 1; i++) {
		for (let j = i + 1; j < words.length; j++) {
			const lines = [words.slice(0, i), words.slice(i, j), words.slice(j)].map((l) => l.join(' '));
			const longest = Math.max(...lines.map((l) => l.length));
			if (longest < score) [best, score] = [lines, longest];
		}
	}
	return best;
}
