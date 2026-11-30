import { redirect } from '@sveltejs/kit';

// The Arrivals screen is part of Today now (docs/target-model.md 4.1).
export const load = () => redirect(307, '/today');
