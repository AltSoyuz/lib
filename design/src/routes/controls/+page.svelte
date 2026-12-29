<script lang="ts">
	import AddButton from '$lib/kit/AddButton.svelte';
	import TitleBar from '$lib/kit/TitleBar.svelte';

	let period = $state('Month');
	let filter = $state('All');
	let year = $state('2026');
	let name = $state('');
</script>

<TitleBar title="Controls" subtitle="One main action per screen; the rest is quieter.">
	{#snippet trailing()}<AddButton label="Add" onclick={() => {}} />{/snippet}
</TitleBar>

<section class="section">
	<h2>Buttons</h2>
	<div class="row">
		<button type="button" class="filled">Save</button>
		<button type="button" class="tinted">Duplicate</button>
		<button type="button" class="glass">Share</button>
		<button type="button">Cancel</button>
		<button type="button" class="destructive">Delete</button>
		<button type="button" class="filled destructive">Delete for good</button>
		<button type="button" class="filled" disabled>Saving…</button>
	</div>
	<p class="footer">Filled: the main action. Tinted: a second one. Glass: over content, in a bar. Plain: everything else.</p>
</section>

<section class="section">
	<h2>Switch between views</h2>
	<div class="segmented" role="group" aria-label="Period">
		{#each ['Week', 'Month', 'Year'] as p (p)}
			<button type="button" aria-pressed={period === p} onclick={() => (period = p)}>{p}</button>
		{/each}
	</div>
	<p class="footer">Up to four choices of one word; more is a row of chips.</p>
</section>

<section class="section">
	<h2>Filter</h2>
	<div class="chip-row" role="group" aria-label="Filter">
		{#each ['All', 'Draft', 'Sent', 'Paid'] as f (f)}
			<button type="button" aria-pressed={filter === f} onclick={() => (filter = f)}>{f}</button>
		{/each}
		<label class="picker">
			<span class="value">{year}</span>
			<select aria-label="Year" bind:value={year}>
				<option>2026</option>
				<option>2025</option>
			</select>
		</label>
	</div>
</section>

<section class="section">
	<h2>Search</h2>
	<input type="search" placeholder="Search the documents" aria-label="Search the documents" />
</section>

<section class="section">
	<h2>Form</h2>
	<ul class="list">
		<li><label class="cell field"><span>Name</span><input bind:value={name} placeholder="Required" /></label></li>
		<li>
			<label class="cell picker">
				<span class="content">Year</span>
				<span class="value">{year}</span>
				<select bind:value={year}>
					<option>2026</option>
					<option>2025</option>
				</select>
			</label>
		</li>
		<li><label class="cell field"><span>Date</span><input type="date" value="2026-12-29" /></label></li>
	</ul>
	<p class="footer">The fields of a form share one card. The note under it says what the labels cannot.</p>
</section>

<section class="section">
	<h2>Long text</h2>
	<ul class="list">
		<li><textarea aria-label="Notes" placeholder="Notes"></textarea></li>
	</ul>
</section>

<style>
	.row {
		display: flex;
		flex-wrap: wrap;
		gap: var(--space-3);
	}
</style>
