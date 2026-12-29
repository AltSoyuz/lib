<script lang="ts">
	import '$lib/kit/app.css';
	import Icon from '$lib/Icon.svelte';
	import Shell from '$lib/kit/Shell.svelte';
	import Sidebar from '$lib/kit/Sidebar.svelte';
	import TabBar from '$lib/kit/TabBar.svelte';
	import type { NavGroup } from '$lib/kit/nav';
	import { initTheme } from '$lib/kit/theme.svelte';

	let { children } = $props();

	// The key the inline script of app.html reads too.
	initTheme('design.theme');

	const groups: NavGroup[] = [
		{ label: 'Base', items: [{ href: '/', label: 'Tokens', icon: 'foundations' }] },
		{
			label: 'Components',
			items: [
				{ href: '/controls', label: 'Controls', icon: 'controls' },
				{ href: '/lists', label: 'Lists', icon: 'lists' },
				{ href: '/figures', label: 'Figures', icon: 'figures' },
				{ href: '/messages', label: 'Messages', icon: 'messages' }
			]
		}
	];
	const tabs = groups.flatMap((g) => g.items);
</script>

{#snippet icon(name: string)}<Icon {name} />{/snippet}

<Shell tabbed>
	{@render children()}
	{#snippet floating()}
		<Sidebar brand={{ name: 'Design system', logo: '/logo.svg' }} {groups} {icon} />
		<TabBar {tabs} {icon} />
	{/snippet}
</Shell>
