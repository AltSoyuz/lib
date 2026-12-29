<script lang="ts">
	import type { Snippet } from 'svelte';
	import { afterNavigate } from '$app/navigation';
	import { page } from '$app/state';
	import { currentItem, type NavItem } from './nav';
	import { text } from './text';

	// The navigation below 1024px, five tabs at most: a floating capsule. Needs .tabbed on the shell.
	// A tab opens where it was left, the current one goes up to its first page, as on iOS.
	let { tabs, icon }: { tabs: NavItem[]; icon: Snippet<[string]> } = $props();

	const current = $derived(currentItem(tabs, page.url.pathname));
	let left = $state<Record<string, string>>({});

	afterNavigate(({ from }) => {
		// SvelteKit gives the first page of a visit a from whose url is null, whatever its type says.
		const tab = from?.url && currentItem(tabs, from.url.pathname);
		if (tab) left[tab.href] = from.url.pathname + from.url.search;
	});
</script>

<nav aria-label={text.tabs}>
	{#each tabs as tab (tab.href)}
		<a href={tab === current ? tab.href : (left[tab.href] ?? tab.href)} aria-current={tab === current ? 'page' : undefined}>
			<svg viewBox="0 0 24 24" aria-hidden="true">{@render icon(tab.icon)}</svg>
			<span>{tab.label}</span>
		</a>
	{/each}
</nav>

<style>
	nav {
		position: fixed;
		z-index: 10;
		right: max(var(--space-4), var(--safe-right));
		bottom: var(--tabbar-inset);
		left: max(var(--space-4), var(--safe-left));
		display: flex;
		gap: 2px;
		max-width: 480px;
		height: var(--tabbar-capsule);
		margin: 0 auto;
		padding: var(--space-1);
		border: var(--hairline) solid var(--glass-edge);
		border-radius: var(--radius-pill);
		background: var(--glass);
		box-shadow: var(--glass-shadow);
		-webkit-backdrop-filter: var(--glass-blur);
		backdrop-filter: var(--glass-blur);
	}

	a {
		display: flex;
		flex: 1 1 0;
		flex-direction: column;
		align-items: center;
		justify-content: center;
		gap: 1px;
		border-radius: var(--radius-pill);
		color: var(--foreground);
		font-size: 11px;
		font-weight: 500;
		line-height: 13px;
		white-space: nowrap;
		text-decoration: none;
		touch-action: manipulation;
		transition:
			background-color 0.2s,
			transform 0.15s;
	}

	a[aria-current] {
		background: var(--fill);
		color: var(--tint);
		font-weight: 600;
	}

	a:active {
		transform: scale(0.94);
	}

	a:focus-visible {
		outline-offset: -2px;
	}

	svg {
		width: 25px;
		height: 25px;
		fill: none;
		stroke: currentColor;
		stroke-width: 1.7;
		stroke-linecap: round;
		stroke-linejoin: round;
	}

	@media (min-width: 1024px) {
		nav {
			display: none;
		}
	}
</style>
