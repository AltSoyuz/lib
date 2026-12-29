<script lang="ts">
	import { goto } from '$app/navigation';
	import TitleBar from '$lib/kit/TitleBar.svelte';
</script>

<TitleBar title="Lease" inline back={{ label: 'Lists', onclick: () => goto('/lists') }}>
	{#snippet trailing()}<button type="button" class="filled">Edit</button>{/snippet}
</TitleBar>

<section class="section">
	<h2>Facts</h2>
	<ul class="list">
		<li class="cell"><span class="content">Signed</span><span class="value">12 March</span></li>
		<li class="cell"><span class="content">Length</span><span class="value">3 years</span></li>
	</ul>
</section>
