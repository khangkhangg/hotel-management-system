// Copies text; when the browser refuses, selects `fallback` so the person can press Ctrl+C. Returns whether it copied.
export async function copyText(text: string, fallback?: Element | null): Promise<boolean> {
	try {
		await navigator.clipboard.writeText(text);
		return true;
	} catch {
		if (fallback) getSelection()?.selectAllChildren(fallback);
		return false;
	}
}
