import { api } from './api.ts';
import { homeFor, type Role } from './nav.ts';
import type { IconName } from './ui/Icon.svelte';

export type DemoRole = { role: Role; label: string; description: string };
type Client = { get: <T>(path: string) => Promise<T>; post: <T>(path: string, body?: unknown) => Promise<T> };

const icons: Record<string, IconName> = { owner: 'key', manager: 'dashboard', front_desk: 'door', revenue: 'chart', housekeeping: 'bed', kitchen: 'chef' };
export const roleIcon = (role: string): IconName => icons[role] ?? 'users';

/** The roles a visitor can try. Empty when demo mode is off, so the page shows nothing. */
export const demoRoles = async (client: Client = api): Promise<DemoRole[]> => {
	try {
		const roles = await client.get<DemoRole[]>('/api/demo/roles');
		return Array.isArray(roles) ? roles : [];
	} catch {
		return [];
	}
};

/** Starts a demo session as the role and answers with the page that role lands on. */
export const startDemo = async (role: Role, client: Client = api): Promise<string> => {
	await client.post('/api/demo/login', { role });
	return homeFor(role);
};
