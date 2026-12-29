<script lang="ts">
	import { onMount } from 'svelte';
	import { errorText } from '../api';
	import { fetchOpens, type OpensReport } from './admin';

	// How much each page is opened (Config.Pages), the most used by the members first, then the pages not opened.
	// counted says whose opens the app counts (its countOpens): a page the others use is not one to remove.
	let { counted = 'signed-in accounts only' }: { counted?: string } = $props();

	let report = $state<OpensReport | null>(null);
	let error = $state<string | null>(null);

	let opened = $derived(report?.pages.filter((p) => p.member_opens + p.admin_opens > 0) ?? []);
	let idle = $derived(report?.pages.filter((p) => p.member_opens + p.admin_opens === 0) ?? []);

	const plural = (n: number, word: string) => `${n} ${word}${n === 1 ? '' : 's'}`;
	const line = (who: string, days: number, opens: number) => (opens ? `${who} ${plural(days, 'day')}, ${plural(opens, 'open')}` : '');
	const longDate = (day: string) => new Date(`${day}T12:00:00`).toLocaleDateString('en-GB', { day: 'numeric', month: 'long', year: 'numeric' });

	onMount(async () => {
		try {
			report = await fetchOpens();
		} catch (e) {
			error = errorText(e);
		}
	});
</script>

{#if error}
	<p class="banner error" role="alert">{error}</p>
{:else if report}
	<section class="section">
		<h2>Pages opened in {report.days} days</h2>
		{#if opened.length}
			<ul class="list">
				{#each opened as p (p.page)}
					<li class="cell">
						<span class="content">
							<span class="title">{p.page}</span>
							<span class="subtitle">
								{[line('Members', p.member_days, p.member_opens), line('Admins', p.admin_days, p.admin_opens)].filter(Boolean).join(' · ')}
							</span>
						</span>
					</li>
				{/each}
			</ul>
		{/if}
		<p class="footer">
			{report.since ? `Counted since ${longDate(report.since)}: ${counted}, never which account.` : 'Nothing counted yet.'}
		</p>
	</section>
	{#if report.since && idle.length}
		<section class="section">
			<h2>Not opened in {report.days} days ({idle.length})</h2>
			<ul class="list">
				{#each idle as p (p.page)}
					<li class="cell"><span class="content">{p.page}</span></li>
				{/each}
			</ul>
			<p class="footer">Counted: {counted}. A page someone else uses is listed here too.</p>
		</section>
	{/if}
{/if}
