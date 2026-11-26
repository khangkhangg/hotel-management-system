import { readBase64 } from '#lib/file.ts';

/** The fields of a stay registration that a person types. The room and dates come from the stay. */
export type Registration = {
	fullName: string;
	dateOfBirth: string;
	sex: string;
	nationality: string;
	documentType: string;
	documentNumber: string;
	documentExpiry: string;
	visaType: string;
	visaExpiry: string;
	entryDate: string;
	portOfEntry: string;
	purposeOfStay: string;
	arrivalTime: string;
	requests: string;
	signedName: string;
	documentPhoto: string;
};

export const emptyRegistration = (name = ''): Registration => ({
	fullName: name, dateOfBirth: '', sex: '', nationality: '', documentType: 'passport', documentNumber: '', documentExpiry: '',
	visaType: '', visaExpiry: '', entryDate: '', portOfEntry: '', purposeOfStay: '', arrivalTime: '', requests: '', signedName: '', documentPhoto: ''
});

/** Only the typed fields go back to the server, which refuses any other. */
export const registrationBody = (r: Registration): Registration =>
	Object.fromEntries(Object.keys(emptyRegistration()).map((k) => [k, r[k as keyof Registration]])) as Registration;

/** True when a field the record cannot do without is empty. */
export const missingField = (r: Registration) => !r.fullName.trim() || !r.dateOfBirth || !r.sex || !r.nationality.trim() || !r.documentNumber.trim();

export const maxPhotoBytes = 2 << 20;

/** The chosen picture as a data URL, or null when it is not a png or jpeg under 2 MB. */
export async function photoUrl(file: File): Promise<string | null> {
	if (!['image/png', 'image/jpeg'].includes(file.type) || file.size > maxPhotoBytes) return null;
	return `data:${file.type};base64,${await readBase64(file)}`;
}
