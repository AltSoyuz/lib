<script lang="ts">
	import Icon from '$lib/Icon.svelte';
	import Bars from '$lib/kit/Bars.svelte';
	import TitleBar from '$lib/kit/TitleBar.svelte';

	let late = $state(false);
	const months = ['Jul', 'Aug', 'Sep', 'Oct', 'Nov', 'Dec'];
</script>

<TitleBar title="Figures" subtitle="A number first, its detail one tap away." />

<section class="section">
	<h2>Tiles</h2>
	<ul class="tiles" aria-label="Waiting">
		<li class="wide">
			<a class="tile" href="/lists">
				<span class="label"><svg viewBox="0 0 24 24" aria-hidden="true"><Icon name="lists" /></svg>To do</span>
				<span class="value">4</span>
				<span class="hint">Call the plumber, today, before the end of the afternoon</span>
			</a>
		</li>
		<li>
			<button type="button" class="tile" aria-pressed={late} onclick={() => (late = !late)}>
				<span class="label">Late</span><span class="value">1</span>
			</button>
		</li>
		<li><div class="tile"><span class="label">To pay</span><span class="value none">0</span></div></li>
	</ul>
	<p class="footer">A tile opens a page, filters the one it is on, or only shows. A zero is grey: it asks for nothing.</p>
</section>

<section class="section">
	<h2>One series</h2>
	<div class="list"><Bars label="Hours" labels={months} series={[{ name: 'Hours', values: [12, 18, 9, 0, 22, 16] }]} /></div>
</section>

<section class="section">
	<h2>In and out</h2>
	<div class="list">
		<Bars
			label="Flows"
			labels={months}
			series={[
				{ name: 'In', values: [2400, 2400, 2650, 2400, 2400, 3100], tone: 'positive' },
				{ name: 'Out', values: [1900, 2300, 1700, 1850, 2100, 2800], tone: 'negative' }
			]}
			format={(v) => `${v} €`}
		/>
	</div>
</section>
