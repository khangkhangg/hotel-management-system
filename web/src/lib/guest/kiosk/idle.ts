// A shared screen clears itself: 60 quiet seconds bring a 30 second warning, then a reset.
export const warnAfter = 60_000;
export const resetAfter = 30_000;

/**
 * Any touch, key or input restarts the 60 seconds. An iPad may pause timers while the camera is open or the
 * screen sleeps, so coming back shows the warning first and gives the guest the full 30 seconds, instead of
 * wiping a form at once.
 */
export function watchIdle(onWarn: () => void, onReset: () => void, now: () => number = Date.now) {
	let last = now();
	let warned = false;
	let timer: ReturnType<typeof setTimeout> | undefined;
	const arm = (ms: number, f: () => void) => {
		clearTimeout(timer);
		timer = setTimeout(f, ms);
	};
	const warn = () => {
		warned = true;
		onWarn();
		arm(resetAfter, onReset);
	};
	const restart = () => {
		warned = false;
		last = now();
		arm(warnAfter, warn);
	};
	const touch = () => {
		if (!warned) restart(); // while the warning shows, only its buttons count
	};
	const resume = () => {
		if (document.visibilityState === 'hidden') return;
		if (warned) arm(resetAfter, onReset);
		else if (now() - last >= warnAfter) warn();
	};

	const touches = ['pointerdown', 'keydown', 'input'];
	for (const e of touches) document.addEventListener(e, touch, true);
	document.addEventListener('visibilitychange', resume);
	window.addEventListener('pageshow', resume);
	restart();
	return {
		/** "I need more time": back to a full 60 seconds, as often as it is pressed. */
		more: restart,
		stop() {
			clearTimeout(timer);
			for (const e of touches) document.removeEventListener(e, touch, true);
			document.removeEventListener('visibilitychange', resume);
			window.removeEventListener('pageshow', resume);
		}
	};
}
