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
export const missingFields = (r: Registration, form: RegistrationForm = genericForm): string[] => [
	// shortcut: only Vietnam has this exception, add a per-country table when a second country needs one
	...form.required.filter((k) => !(form.country === 'VN' && r.documentType === 'id_card' && (k === 'entryDate' || k === 'portOfEntry')) && !String(r[k as keyof Registration] ?? '').trim()),
	...(form.documents.includes(r.documentType) ? [] : ['documentType'])
];
export const missingField = (r: Registration, form: RegistrationForm = genericForm): string => missingFields(r, form)[0] ?? '';

export const maxPhotoBytes = 2 << 20;

/** A phone photo scaled to at most 1600 px on its long side, as a jpeg, or null when the browser cannot draw it. */
async function shrink(file: File): Promise<Blob | null> {
	try {
		const bmp = await createImageBitmap(file);
		const k = Math.min(1, 1600 / Math.max(bmp.width, bmp.height));
		const canvas = document.createElement('canvas');
		canvas.width = Math.round(bmp.width * k);
		canvas.height = Math.round(bmp.height * k);
		canvas.getContext('2d')?.drawImage(bmp, 0, 0, canvas.width, canvas.height);
		bmp.close();
		return await new Promise((done) => canvas.toBlob(done, 'image/jpeg', 0.8));
	} catch {
		return null;
	}
}

/** The chosen picture as a data URL, or null when it is not a png or jpeg or cannot be brought under 2 MB. A big photo is shrunk first. */
export async function photoUrl(file: File): Promise<string | null> {
	if (!['image/png', 'image/jpeg'].includes(file.type)) return null;
	const small = file.size > maxPhotoBytes ? await shrink(file) : file;
	if (!small || small.size > maxPhotoBytes) return null;
	return `data:${small.type};base64,${await readBase64(small)}`;
}
