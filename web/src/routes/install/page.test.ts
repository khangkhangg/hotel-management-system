import { render, screen, fireEvent, waitFor } from '@testing-library/svelte';
import { afterEach, beforeEach, expect, test, vi } from 'vitest';
import Page from './+page.svelte';

const IOS = 'Mozilla/5.0 (iPhone; CPU iPhone OS 17_0 like Mac OS X) AppleWebKit/605.1.15 Mobile/15E148 Safari/604.1';
const WIN = 'Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 Chrome/120.0 Safari/537.36';

let standalone = false;
const setUa = (ua: string) => Object.defineProperty(navigator, 'userAgent', { value: ua, configurable: true });

beforeEach(() => {
	standalone = false;
	Object.defineProperty(navigator, 'serviceWorker', { value: {}, configurable: true });
	window.matchMedia = ((q: string) => ({ matches: standalone && q.includes('standalone'), addEventListener() {}, removeEventListener() {} })) as never;
});
afterEach(() => Reflect.deleteProperty(navigator, 'serviceWorker'));

test('an iPhone gets the Add to Home Screen steps', async () => {
	setUa(IOS);
	render(Page);
	expect(await screen.findByText(/Add to Home Screen/)).toBeInTheDocument();
	expect(screen.queryByRole('button', { name: 'Install now' })).toBeNull();
});

test('the person can pick another device', async () => {
	setUa(IOS);
	render(Page);
	await fireEvent.click(await screen.findByRole('button', { name: 'Computer' }));
	expect(screen.getByText(/install icon/)).toBeInTheDocument();
});

test('a browser that offers install shows one button that opens its prompt', async () => {
	setUa(WIN);
	render(Page);
	const prompt = vi.fn().mockResolvedValue(undefined);
	const ev = Object.assign(new Event('beforeinstallprompt', { cancelable: true }), { prompt });
	window.dispatchEvent(ev);
	await fireEvent.click(await screen.findByRole('button', { name: 'Install now' }));
	expect(ev.defaultPrevented).toBe(true);
	await waitFor(() => expect(prompt).toHaveBeenCalled());
});

test('already installed says so and hides the steps', async () => {
	standalone = true;
	setUa(IOS);
	render(Page);
	expect(await screen.findByText('The app is already installed')).toBeInTheDocument();
	expect(screen.queryByText(/Add to Home Screen/)).toBeNull();
});

test('a browser without service workers gets the unsupported state', async () => {
	Reflect.deleteProperty(navigator, 'serviceWorker');
	setUa(WIN);
	render(Page);
	expect(await screen.findByText('This browser cannot install the app')).toBeInTheDocument();
});

test('the kiosk block follows the chosen device', async () => {
	setUa(IOS);
	render(Page);
	expect(await screen.findByText(/Guided Access/)).toBeInTheDocument();
	await fireEvent.click(screen.getByRole('button', { name: 'Android' }));
	expect(screen.getByText(/Pin this app/)).toBeInTheDocument();
});
