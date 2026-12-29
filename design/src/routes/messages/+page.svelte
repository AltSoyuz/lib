<script lang="ts">
	import Sheet from '$lib/kit/Sheet.svelte';
	import TitleBar from '$lib/kit/TitleBar.svelte';

	let open = $state(false);
	let title = $state('');
</script>

<TitleBar title="Messages" subtitle="Say what happened and what to do, where it happened." />

<section class="section">
	<h2>Banners</h2>
	<div class="banner"><p>A new version is available.</p><button type="button" class="tinted">Reload</button></div>
	<div class="banner tint"><p>The office is closed on Friday.</p></div>
	<div class="banner warning"><p>Two receipts are missing for November.</p></div>
	<p class="banner error" role="alert">Cannot reach the server. Check your connection and try again.</p>
</section>

<section class="section">
	<h2>Sheet</h2>
	<button type="button" class="filled" onclick={() => (open = true)}>New task</button>
	<p class="footer">To create or edit without leaving the page. One sheet at a time.</p>
</section>

<Sheet title="New task" bind:open onsave={async () => { open = false; }}>
	<section class="section">
		<ul class="list">
			<li><label class="cell field"><span>Title</span><input bind:value={title} placeholder="Required" /></label></li>
			<li><label class="cell field"><span>Date</span><input type="date" value="2026-12-29" /></label></li>
		</ul>
	</section>
</Sheet>
