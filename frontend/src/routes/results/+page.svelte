<script>
	import { onMount } from 'svelte';
	import HeadTitle from '$lib/components/HeadTitle.svelte';
	import Headline from '$lib/components/Headline.svelte';
	import { API } from '$lib/api/api.js';
	import { buildRows, loadCampaignEvents } from '$lib/utils/captures.js';

	const api = API.instance;

	let summaries = [];
	let isLoading = true;
	let errorMessage = '';

	onMount(async () => {
		try {
			const campaignsRes = await api.campaign.getAll({ page: 1, perPage: 200 });
			if (!campaignsRes.success) {
				throw campaignsRes.error;
			}
			const found = [];
			for (const campaign of campaignsRes.data.rows ?? []) {
				const rows = buildRows(await loadCampaignEvents(api, campaign.id));
				found.push({
					campaign,
					submissions: rows.length,
					recipients: new Set(rows.map((row) => row.email)).size
				});
			}
			summaries = found;
		} catch (e) {
			console.error('failed to load results', e);
			errorMessage = 'Could not load results. Check the browser console for details.';
		} finally {
			isLoading = false;
		}
	});
</script>

<HeadTitle title="Results" />
<main class="pb-8">
	<Headline>Results</Headline>

	{#if isLoading}
		<p class="mt-4">Loading results...</p>
	{:else if errorMessage}
		<p class="mt-4 text-red-600">{errorMessage}</p>
	{:else if summaries.length === 0}
		<p class="mt-4">No campaigns yet.</p>
	{:else}
		<div class="mt-6 overflow-x-auto">
			<table class="w-full text-left text-sm">
				<thead>
					<tr class="border-b">
						<th class="py-2 pr-4 font-semibold">Campaign</th>
						<th class="py-2 pr-4 font-semibold">Submissions</th>
						<th class="py-2 pr-4 font-semibold">Recipients</th>
						<th class="py-2 pr-4 font-semibold"></th>
					</tr>
				</thead>
				<tbody>
					{#each summaries as summary (summary.campaign.id)}
						<tr class="border-b align-top">
							<td class="break-all py-2 pr-4">{summary.campaign.name}</td>
							<td class="py-2 pr-4">{summary.submissions}</td>
							<td class="py-2 pr-4">{summary.recipients}</td>
							<td class="py-2 pr-4">
								<a
									href="/results/{summary.campaign.id}/"
									class="text-cta-blue hover:underline dark:text-highlight-blue"
								>
									Open
								</a>
							</td>
						</tr>
					{/each}
				</tbody>
			</table>
		</div>
	{/if}
</main>
