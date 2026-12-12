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

test('each field named as invalid is marked and says so', () => {
	const { container } = render(RegistrationFields, { value: emptyRegistration(), t: (k: string) => k, onerror: () => {}, form: genericForm, locale: 'en', invalid: ['fullName', 'dateOfBirth', 'sex'] } as never);
	expect(container.querySelector('input[autocomplete="name"]')!.getAttribute('aria-invalid')).toBe('true');
	expect(container.querySelectorAll('.error')).toHaveLength(3);
});
