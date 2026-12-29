<script lang="ts">
	import TitleBar from '$lib/kit/TitleBar.svelte';
</script>

<TitleBar title="Lists" subtitle="Most screens are a title, a list and what it opens." />

<section class="section">
	<h2>Rows that open a page</h2>
	<ul class="list">
		{#each [['Lease', 'Signed in March'], ['Insurance', 'Renewed every year'], ['Tax notice', 'Received in August']] as [title, note] (title)}
			<li><a class="cell chevron" href="/lists/item"><span class="content"><span class="title">{title}</span><span class="subtitle">{note}</span></span></a></li>
		{/each}
	</ul>
	<p class="footer">On a wide screen a list that is read stands on the page, without a card.</p>
</section>

<section class="section">
	<h2>Rows with a value</h2>
	<ul class="list">
		<li class="cell"><span class="content">Income</span><span class="value">2 400,00 €</span></li>
		<li class="cell"><span class="content">Expenses</span><span class="value">1 830,50 €</span></li>
	</ul>
</section>

<section class="section">
	<h2>A row with its action</h2>
	<ul class="list">
		<li class="with-action">
			<div class="cell"><span class="content"><span class="title">report.pdf</span><span class="subtitle">Not sent</span></span></div>
			<button type="button" class="tinted">Retry</button>
		</li>
	</ul>
</section>

<section class="section">
	<h2>Actions</h2>
	<ul class="list">
		<li><button type="button" class="cell tint">Add a page</button></li>
		<li><button type="button" class="cell destructive">Delete the document</button></li>
	</ul>
</section>

<section class="section">
	<h2>Nothing yet</h2>
	<div class="empty-text">
		<p class="empty-title">No document</p>
		<p>The ones you add show here.</p>
	</div>
</section>
