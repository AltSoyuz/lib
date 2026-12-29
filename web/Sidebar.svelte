<script lang="ts" module>
	import { browser } from '$app/environment';

	const KEY = 'kit.sidebar';

	function stored(): boolean {
		try {
			return localStorage.getItem(KEY) === 'collapsed';
		} catch {
			return false;
		}
	}

	// Whether the desktop sidebar is folded to its strip. The browser keeps the choice; <html data-sidebar> carries it to the CSS.
	export const sidebar = $state({ collapsed: browser ? stored() : false });

	function apply() {
		document.documentElement.dataset.sidebar = sidebar.collapsed ? 'collapsed' : 'expanded';
		try {
			localStorage.setItem(KEY, sidebar.collapsed ? 'collapsed' : 'expanded');
		} catch {
			// A private window keeps the choice for the page only.
		}
	}

	if (browser) apply();

	export function toggleSidebar() {
		sidebar.collapsed = !sidebar.collapsed;
		apply();
	}
</script>

<script lang="ts">
	import type { Snippet } from 'svelte';
	import { page } from '$app/state';
	import { currentItem, type NavGroup } from './nav';
	import { text } from './text';

	// The navigation from 1024px: every page, by group; folded, a strip of icons. Needs .tabbed on the shell.
	// icon renders the paths of a 24x24 icon, given its name.
	let { brand, groups, icon }: { brand: { name: string; logo: string }; groups: NavGroup[]; icon: Snippet<[string]> } = $props();

	const here = $derived(currentItem(groups.flatMap((g) => g.items), page.url.pathname));
	const toggle = $derived(sidebar.collapsed ? text.showSidebar : text.hideSidebar);

	// Cmd or Ctrl and \ show and hide the sidebar, the View menu command of a Mac app; only where there is a sidebar.
	function onkeydown(e: KeyboardEvent) {
		if (e.key !== '\\' || !(e.metaKey || e.ctrlKey) || e.altKey || e.shiftKey) return;
		if (!matchMedia('(min-width: 1024px)').matches) return;
		e.preventDefault();
		toggleSidebar();
	}
</script>

<svelte:window {onkeydown} />

<nav class={{ folded: sidebar.collapsed }} id="kit-sidebar" aria-label={text.navigation}>
	<div class="head">
		<span class="brand"><img src={brand.logo} alt="" width="28" height="28" />{brand.name}</span>
		<button type="button" aria-label={toggle} title={toggle} aria-expanded={!sidebar.collapsed} aria-controls="kit-sidebar" onclick={toggleSidebar}>
			<svg viewBox="0 0 24 24" aria-hidden="true"><rect x="3.5" y="5" width="17" height="14" rx="3" /><path d="M9.5 5v14" /></svg>
		</button>
	</div>
	{#each groups as group, i (i)}
		{#if group.label}<p>{group.label}</p>{/if}
		<ul aria-label={group.label}>
			{#each group.items as item (item.href)}
				<li>
					<a href={item.href} aria-current={item === here ? 'page' : undefined} title={sidebar.collapsed ? item.label : undefined}>
						<svg viewBox="0 0 24 24" aria-hidden="true">{@render icon(item.icon)}</svg>
						<span>{item.label}</span>
					</a>
				</li>
			{/each}
		</ul>
	{/each}
</nav>

<style>
	nav {
		display: none;
	}

	@media (min-width: 1024px) {
		nav {
			position: fixed;
			z-index: 30;
			top: 0;
			bottom: 0;
			left: 0;
			display: block;
			width: var(--rail-width);
			padding: var(--space-3) var(--space-2);
			overflow: hidden auto;
			border-right: 1px solid var(--separator);
			background: var(--sidebar);
			scrollbar-width: none;
		}

		.head {
			display: flex;
			align-items: center;
			justify-content: space-between;
			min-height: 44px;
			padding: 0 var(--space-1) 0 var(--space-3);
		}

		.brand {
			display: flex;
			align-items: center;
			gap: var(--space-2);
			font-weight: 600;
		}

		button {
			flex: none;
			width: 32px;
			min-height: 32px;
			padding: 0;
			border-radius: var(--radius-pill);
			color: var(--muted-foreground);
		}

		p {
			margin: var(--space-4) 0 var(--space-1);
			padding: 0 var(--space-3);
			color: var(--muted-foreground);
			font-size: var(--text-footnote);
			font-weight: 500;
		}

		.head + ul {
			margin-top: var(--space-4);
		}

		ul {
			margin: 0;
			padding: 0;
			list-style: none;
		}

		a {
			display: flex;
			align-items: center;
			gap: 10px;
			height: 36px;
			margin-bottom: 2px;
			padding: 0 var(--space-3);
			border-radius: var(--radius-pill);
			color: var(--foreground);
			font-size: var(--text-callout);
			text-decoration: none;
			white-space: nowrap;
		}

		a:focus-visible {
			outline-offset: -2px;
		}

		svg {
			flex: none;
			width: 16px;
			height: 16px;
			fill: none;
			stroke: currentColor;
			stroke-width: 2;
			stroke-linecap: round;
			stroke-linejoin: round;
		}

		@media (hover: hover) {
			:is(a, button):hover {
				opacity: 1;
				background: var(--fill);
			}
		}

		/* The current place: violet that fades to the right, its icon in full color. */
		a[aria-current] {
			background: linear-gradient(to right, var(--here), var(--here-end));
			font-weight: 500;
		}

		a[aria-current] svg {
			color: var(--tint);
		}

		/* Folded, the names stay for a screen reader and a line stands for the name of a group. */
		.folded {
			padding: var(--space-3) var(--space-2);
		}

		.folded .head {
			justify-content: center;
			padding: 0;
		}

		.folded .brand {
			display: none;
		}

		.folded p {
			height: 1px;
			margin: var(--space-2) var(--space-2);
			padding: 0;
			overflow: hidden;
			background: var(--separator);
			color: transparent;
		}

		.folded a {
			justify-content: center;
			padding: 0;
		}

		.folded a span {
			position: absolute;
			width: 1px;
			height: 1px;
			overflow: hidden;
			clip-path: inset(50%);
		}

		@media (prefers-reduced-motion: no-preference) {
			nav {
				transition: width 0.2s ease;
			}
		}
	}
</style>
