import { onMount } from 'svelte';
import { page } from '$app/state';
import { request } from './api';
import { pageOf } from './pages';

// The day and the path of the last open sent: a new query on the same path is the same open (a search types one per letter).
let last = '';

// countOpens tells lib's backoffice (POST /api/v1/opens, Config.Pages) each page opened while counting() is true, and
// again the first time a day the app comes back to the front, as a phone does without moving between pages. Called
// once by the root layout's script. counting is false signed out, on a sign-in page, waiting for an admin and during a
// View as: the server refuses those. An open the server did not get is not counted.
export function countOpens(counting: () => boolean) {
	const count = () => {
		const route = page.route.id;
		const open = `${new Date().toDateString()} ${page.url.pathname}`;
		if (!route || !counting() || open === last) return;
		last = open;
		request('POST', '/api/v1/opens', { page: pageOf(route) }).catch((e) => console.warn('open not counted:', e));
	};
	$effect(count);
	onMount(() => {
		const resumed = () => {
			if (document.visibilityState === 'visible') count();
		};
		document.addEventListener('visibilitychange', resumed);
		return () => document.removeEventListener('visibilitychange', resumed);
	});
}
