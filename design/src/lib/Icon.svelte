<svelte:options namespace="svg" />

<script lang="ts">
	// Lucide (https://lucide.dev), ISC License, ../../LICENSE-lucide.txt.
	let { name }: { name: string } = $props();
</script>

{#if name === 'foundations'}
	<path d="M12 22a1 1 0 0 1 0-20 10 9 0 0 1 10 9 5 5 0 0 1-5 5h-2.250a1.750 1.750 0 0 0-1.400 2.800l.300.400a1.750 1.750 0 0 1-1.400 2.800z" />
{:else if name === 'controls'}
	<circle cx="9" cy="12" r="3" /><rect width="20" height="14" x="2" y="5" rx="7" />
{:else if name === 'lists'}
	<path d="M8 6h13M8 12h13M8 18h13M3 6h.01M3 12h.01M3 18h.01" />
{:else if name === 'figures'}
	<path d="M5 21v-6M12 21V3M19 21V9" />
{:else if name === 'messages'}
	<path d="M21 15a2 2 0 0 1-2 2H7l-4 4V5a2 2 0 0 1 2-2h14a2 2 0 0 1 2 2z" />
{/if}
