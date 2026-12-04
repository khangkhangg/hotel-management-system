import type { LayoutServerLoad } from './$types';

// The error page has no hotel data, but it still needs the guest's language to pick its words.
export const load: LayoutServerLoad = ({ locals }) => ({ lang: locals.guestLang });
