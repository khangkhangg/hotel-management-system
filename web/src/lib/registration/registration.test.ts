import { describe, expect, it } from 'vitest';
import { emptyRegistration, missingField, photoUrl, registrationBody } from './registration.ts';

describe('stay registration', () => {
	it('needs name, birth date, sex, nationality and document number', () => {
		const full = { ...emptyRegistration('Anna Meyer'), dateOfBirth: '1990-04-02', sex: 'female', nationality: 'DE', documentNumber: 'C01X00T47' };
		expect(missingField(full)).toBe(false);
		for (const key of ['fullName', 'dateOfBirth', 'sex', 'nationality', 'documentNumber'] as const) expect(missingField({ ...full, [key]: '' })).toBe(true);
		expect(missingField({ ...full, nationality: '  ' })).toBe(true);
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
