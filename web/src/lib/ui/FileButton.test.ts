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
