import { fireEvent, render, screen } from '@testing-library/svelte';
import { afterEach, beforeEach, describe, expect, test, vi } from 'vitest';
import IdleWarning from './IdleWarning.svelte';
import { watchIdle } from './idle.ts';

beforeEach(() => vi.useFakeTimers());
afterEach(() => vi.useRealTimers());

function watch() {
	const warn = vi.fn();
	const reset = vi.fn();
	return { warn, reset, idle: watchIdle(warn, reset) };
}

describe('the idle timer', () => {
	test('warns after 60 seconds and resets at 90', () => {
		const { warn, reset, idle } = watch();
		vi.advanceTimersByTime(59_000);
		expect(warn).not.toHaveBeenCalled();
		vi.advanceTimersByTime(1_000);
		expect(warn).toHaveBeenCalledTimes(1);
		vi.advanceTimersByTime(29_000);
		expect(reset).not.toHaveBeenCalled();
		vi.advanceTimersByTime(1_000);
		expect(reset).toHaveBeenCalledTimes(1);
		idle.stop();
	});

	test('a touch, a key or typing restarts the 60 seconds', async () => {
		const { warn, idle } = watch();
		for (const event of ['pointerdown', 'keydown', 'input']) {
			vi.advanceTimersByTime(50_000);
			await fireEvent(document, new Event(event, { bubbles: true }));
		}
		vi.advanceTimersByTime(50_000);
		expect(warn).not.toHaveBeenCalled();
		idle.stop();
	});

	test('"I need more time" restarts it as often as it is pressed', () => {
		const { warn, reset, idle } = watch();
		for (let i = 0; i < 4; i++) {
			vi.advanceTimersByTime(60_000);
			expect(warn).toHaveBeenCalledTimes(i + 1);
			idle.more();
		}
		expect(reset).not.toHaveBeenCalled();
		idle.stop();
	});

	test('a return after 5 minutes away shows the warning and does not reset at once', async () => {
		const { warn, reset, idle } = watch();
		vi.setSystemTime(Date.now() + 5 * 60_000); // the iPad slept: no timer ran
		await fireEvent(document, new Event('visibilitychange'));
		expect(warn).toHaveBeenCalledTimes(1);
		expect(reset).not.toHaveBeenCalled();
		vi.advanceTimersByTime(29_000);
		expect(reset).not.toHaveBeenCalled();
		vi.advanceTimersByTime(2_000);
		expect(reset).toHaveBeenCalledTimes(1);
		idle.stop();
	});

	test('a late timer after sleep does not wipe a warning the guest has not seen', async () => {
		const { warn, reset, idle } = watch();
		vi.advanceTimersByTime(60_000); // warning shown
		vi.setSystemTime(Date.now() + 10 * 60_000); // then the tablet sleeps through the reset
		await fireEvent(document, new Event('visibilitychange'));
		expect(warn.mock.calls.length).toBeGreaterThanOrEqual(1);
		expect(reset).not.toHaveBeenCalled();
		idle.stop();
	});
});

describe('the warning', () => {
	test('is a focused dialog that screen readers announce, and counts down', async () => {
		const more = vi.fn();
		const now = vi.fn();
		render(IdleWarning, { t: (k: string, p?: Record<string, string | number>) => (k === 'guest.kiosk.idle.body' ? `clears in ${p?.seconds}` : k), onmore: more, onnow: now });
		const dialog = screen.getByRole('alertdialog');
		expect(dialog.contains(document.activeElement)).toBe(true);
		expect(dialog.textContent).toContain('clears in 30');
		await vi.advanceTimersByTimeAsync(5_000);
		expect(dialog.textContent).toContain('clears in 25');
		await fireEvent.click(screen.getByRole('button', { name: 'guest.kiosk.idle.more' }));
		expect(more).toHaveBeenCalled();
		await fireEvent.click(screen.getByRole('button', { name: 'guest.kiosk.idle.now' }));
		expect(now).toHaveBeenCalled();
	});
});
