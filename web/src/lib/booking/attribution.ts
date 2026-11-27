// How the guest arrived. The API trims and caps these, so values go through as read.
export type Attribution = { source?: string; medium?: string; campaign?: string; referrer?: string };

const KEY = 'attribution';

function fromPage(): Attribution {
	const q = new URLSearchParams(location.search);
	const found: Attribution = {
		source: q.get('utm_source') ?? undefined,
		medium: q.get('utm_medium') ?? undefined,
		campaign: q.get('utm_campaign') ?? undefined
	};
	if (document.referrer && new URL(document.referrer).host !== location.host) {
		found.referrer = document.referrer;
	}
	return Object.fromEntries(Object.entries(found).filter(([, v]) => v)) as Attribution;
}

// The first page with a source wins for the visit. Blocked storage still returns the live value.
export function captureAttribution(): Attribution {
	try {
		const saved = sessionStorage.getItem(KEY);
		if (saved) return JSON.parse(saved);
	} catch {
		// blocked storage: fall through and read the page
	}
	const found = fromPage();
	if (Object.keys(found).length) {
		try {
			sessionStorage.setItem(KEY, JSON.stringify(found));
		} catch {
			// blocked storage
		}
	}
	return found;
}
