<script lang="ts">
	import { text } from './text';
	import { setTheme, theme, type ThemeChoice } from './theme.svelte';

	// The theme of this device, a section of an app's account sheet or settings page.
	const choices: ThemeChoice[] = ['system', 'light', 'dark'];
</script>

<section class="section">
	<h2>{text.appearance}</h2>
	<div class="segmented" role="group" aria-label={text.appearance}>
		{#each choices as c (c)}
			<button type="button" aria-pressed={theme.choice === c} onclick={() => setTheme(c)}>{text.themes[c]}</button>
		{/each}
	</div>
</section>
