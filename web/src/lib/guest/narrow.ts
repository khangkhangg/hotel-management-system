import { MediaQuery } from 'svelte/reactivity';

/** True below a breakpoint. The server and tests without matchMedia draw the wide layout. */
export const below = (px: 640 | 1024): { readonly current: boolean } =>
	typeof window !== 'undefined' && typeof window.matchMedia === 'function' ? new MediaQuery(`max-width: ${px - 1}px`) : { current: false };
