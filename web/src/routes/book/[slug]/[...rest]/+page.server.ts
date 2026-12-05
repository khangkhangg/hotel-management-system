import { error } from '@sveltejs/kit';

// A mistyped guest address under a hotel gets the guest's own 404 page, not the staff shell. The server answers, so the status is a real 404.
export const ssr = true;
export const load = () => error(404, 'Not found');
