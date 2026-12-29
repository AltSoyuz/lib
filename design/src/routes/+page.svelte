<script lang="ts">
	import Appearance from '$lib/kit/Appearance.svelte';
	import TitleBar from '$lib/kit/TitleBar.svelte';

	const surfaces = [
		['background', 'The page'],
		['card', 'A figure, a form, a banner'],
		['card-pressed', 'A row or a tile under the finger'],
		['sheet', 'A sheet'],
		['sheet-card', 'A card in a sheet'],
		['sidebar', 'The sidebar'],
		['fill', 'A switch, a search field, a chip'],
		['tint-soft', 'A secondary action, a highlight'],
		['separator', 'A line, the edge of a card or a field']
	];
	const inks = [
		['foreground', 'Text'],
		['muted-foreground', 'What explains: a subtitle, a label, a note'],
		['tint', 'What can be tapped'],
		['destructive', 'What removes or locks, and an error']
	];
	const marks = [
		['primary', 'The one main action, under white text'],
		['chart-1', 'A chart'],
		['positive', 'An amount that comes in'],
		['negative', 'An amount that goes out']
	];
	const texts = [
		['large-title', 'Large title', 700],
		['title2', 'Section', 600],
		['title3', 'Title in a card', 600],
		['body', 'Body', 400],
		['callout', 'Entry of the sidebar', 400],
		['subhead', 'Subtitle, label', 400],
		['footnote', 'Note under a list', 400],
		['caption', 'Caption', 400]
	];
	const corners = [
		['radius-sm', 'Mark'],
		['radius', 'Field, row'],
		['radius-lg', 'Card'],
		['radius-xl', 'Sheet'],
		['radius-pill', 'Button']
	];
	const spaces = ['space-1', 'space-2', 'space-3', 'space-4', 'space-5', 'space-6'];
</script>

<TitleBar title="Tokens" subtitle="Every value has a name, and the name says what it is for." />

{#snippet swatches(title: string, list: string[][])}
	<section class="section">
		<h2>{title}</h2>
		<ul class="list">
			{#each list as [name, use] (name)}
				<li class="cell">
					<span class="swatch" style:background="var(--{name})"></span>
					<span class="content"><span class="title mono">--{name}</span><span class="subtitle">{use}</span></span>
				</li>
			{/each}
		</ul>
	</section>
{/snippet}

<Appearance />
{@render swatches('Surfaces', surfaces)}

<section class="section">
	<h2>Text</h2>
	<ul class="list">
		{#each inks as [name, use] (name)}
			<li class="cell">
				<span class="letters" style:color="var(--{name})">Aa</span>
				<span class="content"><span class="title mono">--{name}</span><span class="subtitle">{use}</span></span>
			</li>
		{/each}
	</ul>
</section>

{@render swatches('Marks', marks)}

<section class="section">
	<h2>Type</h2>
	<ul class="list">
		{#each texts as [name, use, weight] (name)}
			<li class="cell">
				<span class="content" style:font-size="var(--text-{name})" style:font-weight={weight}>{use}</span>
				<span class="value mono">--text-{name}</span>
			</li>
		{/each}
	</ul>
</section>

<section class="section">
	<h2>Corners</h2>
	<ul class="shapes">
		{#each corners as [name, use] (name)}
			<li><span class="corner" style:border-radius="var(--{name})"></span>{use}<span class="muted mono">--{name}</span></li>
		{/each}
	</ul>
</section>

<section class="section">
	<h2>Space</h2>
	<ul class="list">
		{#each spaces as name (name)}
			<li class="cell"><span class="content"><span class="space" style:width="var(--{name})"></span></span><span class="value mono">--{name}</span></li>
		{/each}
	</ul>
</section>

<style>
	.mono {
		font-family: var(--font-mono);
		font-size: var(--text-subhead);
	}

	.swatch {
		flex: none;
		width: 36px;
		height: 36px;
		border-radius: var(--radius-sm);
		box-shadow: 0 0 0 1px var(--separator);
	}

	.letters {
		flex: none;
		width: 36px;
		font-size: var(--text-title3);
		font-weight: 600;
		text-align: center;
	}

	.shapes {
		display: grid;
		grid-template-columns: repeat(auto-fill, minmax(7.5rem, 1fr));
		gap: var(--space-4);
		margin: 0;
		padding: 0;
		list-style: none;
	}

	.shapes li {
		display: flex;
		flex-direction: column;
		gap: 2px;
	}

	.shapes .mono {
		font-size: var(--text-caption);
	}

	.corner {
		height: 96px;
		margin-bottom: var(--space-1);
		background: var(--tint-soft);
	}

	.space {
		display: block;
		height: 12px;
		background: var(--chart-1);
	}
</style>
