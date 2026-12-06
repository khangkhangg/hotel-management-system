import { fireEvent, render, screen } from '@testing-library/svelte';
import { expect, test, vi } from 'vitest';
import FileButton from './FileButton.svelte';

test('is a button that opens the file picker and hands over the chosen file', async () => {
	const onfile = vi.fn();
	const { container } = render(FileButton, { label: 'Choose a logo', accept: 'image/png', onfile });
	const input = container.querySelector('input[type=file]') as HTMLInputElement;
	const click = vi.spyOn(input, 'click');
	await fireEvent.click(screen.getByRole('button', { name: 'Choose a logo' }));
	expect(click).toHaveBeenCalled();
	const file = new File(['x'], 'a.png', { type: 'image/png' });
	await fireEvent.change(input, { target: { files: [file] } });
	expect(onfile).toHaveBeenCalledWith(file);
});

test('does nothing while disabled', () => {
	render(FileButton, { label: 'Choose', onfile: vi.fn(), disabled: true });
	expect(screen.getByRole('button', { name: 'Choose' })).toBeDisabled();
});

// The kitchen's photo pickers showed the browser's own "Choose File / No file chosen" control.
test('the meals screens pick photos with FileButton, not a native file input', async () => {
	const { readdirSync, readFileSync } = await import('node:fs');
	const bare = readdirSync('src/lib/meals').filter((f) => f.endsWith('.svelte') && /type="file"/.test(readFileSync(`src/lib/meals/${f}`, 'utf8')));
	expect(bare).toEqual([]);
});
