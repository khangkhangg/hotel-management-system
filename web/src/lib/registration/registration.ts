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

/** The form of the hotel's country, as the API sends it: what to show, what is needed and which documents it takes. */
export type RegistrationForm = { country: string; fields: string[]; required: string[]; documents: string[] };

/** The form of a hotel whose country has no pack: every field, the basics needed. */
export const genericForm: RegistrationForm = {
	country: '',
	fields: Object.keys(emptyRegistration()),
	required: ['fullName', 'dateOfBirth', 'sex', 'nationality', 'documentType', 'documentNumber'],
	documents: ['passport', 'id_card', 'other']
};

/** The first needed field that is empty, or a document the country does not take. An empty string when the record can be sent. */
export const missingField = (r: Registration, form: RegistrationForm = genericForm): string =>
	// shortcut: only Vietnam has this exception, add a per-country table when a second country needs one
	form.required.find((k) => !(form.country === 'VN' && r.documentType === 'id_card' && (k === 'entryDate' || k === 'portOfEntry')) && !String(r[k as keyof Registration] ?? '').trim()) ??
	(form.documents.includes(r.documentType) ? '' : 'documentType');

export const maxPhotoBytes = 2 << 20;

/** The chosen picture as a data URL, or null when it is not a png or jpeg under 2 MB. */
export async function photoUrl(file: File): Promise<string | null> {
	if (!['image/png', 'image/jpeg'].includes(file.type) || file.size > maxPhotoBytes) return null;
	return `data:${file.type};base64,${await readBase64(file)}`;
}
