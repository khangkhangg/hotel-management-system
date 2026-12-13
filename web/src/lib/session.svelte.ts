import { api, resetApi, setProperty } from './api.ts';
import { adoptLocale } from './i18n.ts';
import type { Role } from './nav.ts';
import { forgetMeals } from './meals/offline.ts';

export type Me = {
	user: { id: string; name: string; email: string; locale?: string };
	organization: { id: string; name: string };
	memberships: { propertyId: string; propertyName: string; role: Role }[];
	viewAs: string;
	kiosk?: boolean;
};
export type Property = { id: string; name: string; currency: string; today: string; timeZone: string; longStay?: boolean };

const remembered = (key: string): string | null => {
	try {
		return localStorage.getItem(key);
	} catch {
		return null;
	}
};
const remember = (key: string, value: string) => {
	try {
		localStorage.setItem(key, value);
	} catch {
		/* storage blocked: the choice lasts until the page closes */
	}
};

class SessionStore {
	current = $state<Me | null>(null);
	properties = $state<Property[]>([]);
	activeProperty = $state<string | null>(null);

	/** The person's real role: owner if they own the organization, else their role at the active property. */
	get role(): Role | null {
		const memberships = this.current?.memberships ?? [];
		if (memberships.some((m) => m.role === 'owner')) return 'owner';
		return (memberships.find((m) => m.propertyId === this.activeProperty) ?? memberships[0])?.role ?? null;
	}

	/** The role whose screens are shown: the one an owner is viewing as, otherwise their own. */
	get effectiveRole(): Role | null {
		return (this.current?.viewAs as Role) || this.role;
	}

	get viewingAs(): Role | null {
		return (this.current?.viewAs as Role) || null;
	}

	/** The date now at the active property: a hotel day is a date in the property's time zone, not the browser's. */
	get today(): string {
		return this.properties.find((p) => p.id === this.activeProperty)?.today ?? new Date().toISOString().slice(0, 10);
	}

	/** The active property's IANA time zone, for the bar clock. Empty until the properties load. */
	get timeZone(): string {
		return this.properties.find((p) => p.id === this.activeProperty)?.timeZone ?? '';
	}

	/** The active property sells a long stay plan. */
	get longStay(): boolean {
		return !!this.properties.find((p) => p.id === this.activeProperty)?.longStay;
	}

	get currency(): string {
		return this.properties.find((p) => p.id === this.activeProperty)?.currency ?? 'USD';
	}

	get propertyName(): string {
		return this.properties.find((p) => p.id === this.activeProperty)?.name ?? this.current?.organization.name ?? '';
	}

	/** Where to send someone whose request came back 401: the note only fits a person who was signed in here before (a reload keeps the mark). */
	get signInPath(): string {
		return remembered('hadSession') ? '/sign-in?expired=1' : '/sign-in';
	}

	async load() {
		const me = await api.get<Me>('/api/me');
		adoptLocale(me.user.locale);
		remember('hadSession', '1');
		const properties = await api.get<Property[]>('/api/properties');
		const saved = remembered(`property:${me.user.id}`);
		this.current = me;
		this.properties = properties;
		this.selectProperty(properties.find((p) => p.id === saved)?.id ?? properties[0]?.id ?? null);
	}

	selectProperty(id: string | null) {
		this.activeProperty = id;
		setProperty(id);
		if (id && this.current) remember(`property:${this.current.user.id}`, id);
	}

	/** Owners only: look at the app as another role. An empty role goes back to the owner view. */
	async setViewAs(role: Role | '') {
		await api.post('/api/view-as', { role });
		if (this.current) this.current.viewAs = role;
	}

	/** The person chose to sign out, so the next sign-in page shows no expiry note. */
	leave() {
		remember('hadSession', '');
		this.clear();
	}

	clear() {
		this.current = null;
		this.properties = [];
		this.activeProperty = null;
		resetApi();
		forgetMeals();
	}
}

export const session = new SessionStore();
