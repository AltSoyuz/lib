<script lang="ts">
	// The round + of a title bar that opens the creation of what the page lists.
	let { label, onclick }: { label: string; onclick: () => void } = $props();
</script>

<button type="button" class="glass round" aria-label={label} {onclick}>
	<svg viewBox="0 0 24 24" aria-hidden="true"><path d="M12 5v14M5 12h14" /></svg>
</button>

<style>
	svg {
		width: 22px;
		height: 22px;
		fill: none;
		stroke: currentColor;
		stroke-width: 2;
		stroke-linecap: round;
	}
</style>
