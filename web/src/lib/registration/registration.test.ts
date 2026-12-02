import { describe, expect, it } from 'vitest';
import { emptyRegistration, genericForm, missingField, photoUrl, registrationBody, type RegistrationForm } from './registration.ts';

describe('stay registration', () => {
	it('needs name, birth date, sex, nationality and document number', () => {
		const full = { ...emptyRegistration('Anna Meyer'), dateOfBirth: '1990-04-02', sex: 'female', nationality: 'DE', documentNumber: 'C01X00T47' };
		expect(missingField(full)).toBe('');
		for (const key of ['fullName', 'dateOfBirth', 'sex', 'nationality', 'documentNumber'] as const) expect(missingField({ ...full, [key]: '' })).toBe(key);
		expect(missingField({ ...full, nationality: '  ' })).toBe('nationality');
	});

	it('a Vietnamese ID card needs no entry date, a passport still does', () => {
		const vn = { ...genericForm, country: 'VN', required: [...genericForm.required, 'entryDate', 'portOfEntry'] };
		const card = { ...emptyRegistration('Anna Meyer'), dateOfBirth: '1990-04-02', sex: 'female', nationality: 'DE', documentNumber: 'C1', documentType: 'id_card' } as const;
		expect(missingField(card, vn)).toBe('');
		expect(missingField({ ...card, documentType: 'passport' }, vn)).toBe('entryDate');
	});

	it('sends only the fields the server knows, so the room and status it returned are not sent back', () => {
		const body = registrationBody({ ...emptyRegistration('Anna'), room: '101', status: 'verified' } as never);
		expect(Object.keys(body)).toEqual(Object.keys(emptyRegistration()));
	});

	it('takes only a png or jpeg picture under 2 MB', async () => {
		const file = (type: string, size: number) => new File([new Uint8Array(size)], 'x', { type });
		expect(await photoUrl(file('image/png', 4))).toMatch(/^data:image\/png;base64,/);
		expect(await photoUrl(file('image/gif', 4))).toBeNull();
		expect(await photoUrl(file('image/jpeg', (2 << 20) + 1))).toBeNull();
	});
});

describe('country form', () => {
	const full = { ...emptyRegistration('Anna'), dateOfBirth: '1990-04-02', sex: 'female', nationality: 'DE', documentNumber: 'C01X00T47' };
	const india: RegistrationForm = { country: 'IN', fields: genericForm.fields, required: [...genericForm.required, 'visaType', 'entryDate'], documents: ['passport', 'other'] };

	it('names the first field the country needs and the person left empty', () => {
		expect(missingField(full, india)).toBe('visaType');
		expect(missingField({ ...full, visaType: 'e-visa' }, india)).toBe('entryDate');
		expect(missingField({ ...full, visaType: 'e-visa', entryDate: '2026-12-09' }, india)).toBe('');
	});

	it('refuses a document the country does not take', () => {
		expect(missingField({ ...full, visaType: 'x', entryDate: 'y', documentType: 'id_card' }, india)).toBe('documentType');
	});
});
