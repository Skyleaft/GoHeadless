import { cubicOut, quintOut } from 'svelte/easing';

/**
 * Shared motion presets for GoHeadless CMS Design System.
 * Keeps `svelte/transition` and `svelte/animate` consistent across components.
 */
export const MOTION = {
	fast: 140,
	base: 200,
	slow: 280,
	easeOut: cubicOut,
	easeEmphasis: quintOut
} as const;
