/** The message for an error code, or the generic one when the page has no text for the code (never a raw key). */
export const errorText = (t: (key: string) => string, code: string): string => {
	const text = t(`guest.error.${code}`);
	return text === `guest.error.${code}` ? t('guest.error.generic') : text;
};
