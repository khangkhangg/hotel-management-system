export type Device = 'ios' | 'android' | 'desktop';

/** iPadOS 13+ reports a Mac, so a Mac with a touch screen is an iPad. */
export const detectDevice = (ua: string, touchPoints = 0): Device =>
	/iPhone|iPad|iPod/.test(ua) || (/Macintosh/.test(ua) && touchPoints > 1)
		? 'ios'
		: /Android/.test(ua)
			? 'android'
			: 'desktop';

export const stepCount: Record<Device, number> = { ios: 3, android: 3, desktop: 2 };
