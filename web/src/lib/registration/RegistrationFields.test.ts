import { render } from '@testing-library/svelte';
import { expect, test } from 'vitest';
import { emptyRegistration, genericForm } from './registration.ts';
import RegistrationFields from './RegistrationFields.svelte';

test('the document photo uses the app file button, not the browser file control', () => {
	const value = emptyRegistration();
	const { container } = render(RegistrationFields, { value, t: (k: string) => k, onerror: () => {}, form: genericForm } as never);
	const file = container.querySelector<HTMLInputElement>('input[type="file"]')!;
	expect(file.hidden).toBe(true);
	expect(container.querySelector('button')!.textContent).toContain('reg.photo');
});
