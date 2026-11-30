<script>
	import { onMount } from 'svelte';
	import { page } from '$app/stores';
	import HeadTitle from '$lib/components/HeadTitle.svelte';
	import Headline from '$lib/components/Headline.svelte';
	import TabBar from '$lib/components/TabBar.svelte';
	import DeleteAlert from '$lib/components/modal/DeleteAlert.svelte';
	import { API } from '$lib/api/api.js';
	import { addToast } from '$lib/store/toast';
	import { buildRows, loadCampaignEvents } from '$lib/utils/captures.js';

	const api = API.instance;
	const campaignID = $page.params.id;
	const LINKS_PAGE_SIZE = 25;

	const tabs = [
		{ id: 'credentials', label: 'Captured credentials' },
		{ id: 'links', label: 'Recipient links' }
	];

	let tab = 'credentials';
	let campaignName = '';
	let rows = [];
	let isLoading = true;
	let errorMessage = '';

	// captured credentials

	const loadCaptures = async () => {
		rows = buildRows(await loadCampaignEvents(api, campaignID));
	};

	let pendingDelete = null;
	let isDeleteVisible = false;
	let isDeleting = false;

	const askDelete = (row) => {
		pendingDelete = row;
		isDeleteVisible = true;
	};

	const confirmDelete = async () => {
		const row = pendingDelete;
		if (!row) {
			return { success: false, error: 'Nothing selected' };
		}
		isDeleting = true;
		try {
			for (const eventID of row.eventIDs) {
				const res = await api.campaign.deleteEvent(eventID);
				if (!res.success) {
					throw res.error;
				}
			}
			addToast('Submission deleted', 'Success');
			return { success: true };
		} catch (e) {
			console.error('failed to delete captured submission', e);
			return { success: false, error: typeof e === 'string' ? e : 'Failed to delete submission' };
		} finally {
			isDeleting = false;
			pendingDelete = null;
			await loadCaptures().catch((e) => console.error('failed to reload captures', e));
		}
	};

	const formatTime = (iso) => (iso ? new Date(iso).toLocaleString() : '');

	// recipient links, loaded when the tab is first opened

	let recipients = null;
	let linksLoading = false;
	let linksError = '';
	let urlByRecipient = {};
	let linkSearch = '';
	let linkPage = 1;

	const loadRecipients = async () => {
		linksLoading = true;
		linksError = '';
		try {
			const all = [];
			for (let page = 1; ; page++) {
				const res = await api.campaign.getAllCampaignRecipients(campaignID, {
					page,
					perPage: 500
				});
				if (!res.success) {
					throw res.error;
				}
				const batch = res.data.rows ?? [];
				for (const row of batch) {
					if (row.recipient?.email) {
						all.push({ id: row.id, email: row.recipient.email });
					}
				}
				if (batch.length < 500) {
					break;
				}
			}
			recipients = all;
		} catch (e) {
			console.error('failed to load recipients', e);
			linksError = 'Could not load recipients. Check the browser console for details.';
		} finally {
			linksLoading = false;
		}
	};

	const loadVisibleUrls = async (list) => {
		const missing = list.filter((r) => !urlByRecipient[r.id]);
		if (missing.length === 0) {
			return;
		}
		try {
			const loaded = await Promise.all(
				missing.map(async (r) => {
					const res = await api.campaign.getURL(r.id);
					if (!res.success) {
						throw res.error;
					}
					return [r.id, res.data];
				})
			);
			urlByRecipient = { ...urlByRecipient, ...Object.fromEntries(loaded) };
		} catch (e) {
			console.error('failed to load recipient links', e);
			linksError = 'Could not load some links. Check the browser console for details.';
		}
	};

	const copyLink = async (url) => {
		try {
			await navigator.clipboard.writeText(url);
			addToast('Link copied', 'Success');
		} catch (e) {
			addToast('Could not copy link', 'Error');
		}
	};

	const selectTab = (id) => {
		tab = id;
		if (id === 'links' && recipients === null && !linksLoading) {
			loadRecipients();
		}
	};

	$: searchText = linkSearch.trim().toLowerCase();
	$: filteredRecipients = (recipients ?? []).filter((r) => r.email.toLowerCase().includes(searchText));
	$: pageCount = Math.max(1, Math.ceil(filteredRecipients.length / LINKS_PAGE_SIZE));
	$: if (linkPage > pageCount) linkPage = pageCount;
	$: visibleRecipients = filteredRecipients.slice(
		(linkPage - 1) * LINKS_PAGE_SIZE,
		linkPage * LINKS_PAGE_SIZE
	);
	$: {
		linkSearch;
		linkPage = 1;
	}
	$: loadVisibleUrls(visibleRecipients);

	onMount(async () => {
		try {
			const campaignRes = await api.campaign.getByID(campaignID);
			if (!campaignRes.success) {
				throw campaignRes.error;
			}
			campaignName = campaignRes.data.name;
			await loadCaptures();
		} catch (e) {
			console.error('failed to load campaign results', e);
			errorMessage = 'Could not load results. Check the browser console for details.';
		} finally {
			isLoading = false;
		}
	});
</script>

<HeadTitle title={campaignName || 'Results'} />
<main class="pb-8">
	<Headline>{campaignName || 'Results'}</Headline>
	<div class="mt-2 flex flex-wrap gap-4 text-sm">
		<a href="/results/" class="text-cta-blue hover:underline dark:text-highlight-blue">Back to results</a>
		<a href="/campaign/{campaignID}" class="text-cta-blue hover:underline dark:text-highlight-blue"
			>Open campaign</a
		>
	</div>

	{#if isLoading}
		<p class="mt-4">Loading results...</p>
	{:else if errorMessage}
		<p class="mt-4 text-red-600">{errorMessage}</p>
	{:else}
		<TabBar items={tabs} active={tab} label="Result sections" on:select={(e) => selectTab(e.detail)} />

		{#if tab === 'credentials'}
			{#if rows.length === 0}
				<p>No captured logins or cookies yet.</p>
			{:else}
				<p class="mb-3 text-sm">{rows.length} submission(s)</p>
				<div class="overflow-x-auto">
					<table class="w-full text-left text-sm">
						<thead>
							<tr class="border-b">
								<th class="py-2 pr-4 font-semibold">Time</th>
								<th class="py-2 pr-4 font-semibold">Recipient</th>
								<th class="py-2 pr-4 font-semibold">Username</th>
								<th class="py-2 pr-4 font-semibold">Password</th>
								<th class="py-2 pr-4 font-semibold">Cookie</th>
								<th class="py-2 pr-4 font-semibold"></th>
							</tr>
						</thead>
						<tbody>
							{#each rows as row}
								<tr class="border-b align-top">
									<td class="whitespace-nowrap py-2 pr-4">{formatTime(row.time)}</td>
									<td class="break-all py-2 pr-4">{row.email || '-'}</td>
									<td class="break-all py-2 pr-4">{row.username || '-'}</td>
									<td class="break-all py-2 pr-4 font-mono">{row.password || '-'}</td>
									<td class="break-all py-2 pr-4 font-mono text-xs">{row.cookie || '-'}</td>
									<td class="py-2 pr-4">
										<button
											type="button"
											class="text-red-600 hover:underline disabled:opacity-50 dark:text-red-400"
											disabled={isDeleting}
											on:click={() => askDelete(row)}
										>
											Delete
										</button>
									</td>
								</tr>
							{/each}
						</tbody>
					</table>
				</div>
			{/if}
		{:else if recipients === null}
			<p class="mt-4 text-sm">{linksLoading ? 'Loading recipients...' : linksError}</p>
		{:else if recipients.length === 0}
			<p class="mt-4">No recipients on this campaign yet.</p>
		{:else}
			<div class="mb-4 flex flex-wrap items-center gap-3">
				<input
					type="search"
					placeholder="Search by email"
					bind:value={linkSearch}
					class="w-full max-w-xs rounded-md border border-gray-300 px-3 py-2 text-sm dark:border-gray-600 dark:bg-gray-900"
				/>
				<span class="text-sm">{filteredRecipients.length} recipient(s)</span>
			</div>

			<div class="overflow-x-auto">
				<table class="w-full text-left text-sm">
					<thead>
						<tr class="border-b">
							<th class="py-2 pr-4 font-semibold">Recipient</th>
							<th class="py-2 pr-4 font-semibold">Link</th>
							<th class="py-2 pr-4 font-semibold"></th>
						</tr>
					</thead>
					<tbody>
						{#each visibleRecipients as recipient (recipient.id)}
							<tr class="border-b align-top">
								<td class="break-all py-2 pr-4">{recipient.email}</td>
								<td class="break-all py-2 pr-4 font-mono text-xs">
									{urlByRecipient[recipient.id] ?? 'Loading...'}
								</td>
								<td class="py-2 pr-4">
									<button
										type="button"
										class="text-cta-blue hover:underline disabled:opacity-50 dark:text-highlight-blue"
										disabled={!urlByRecipient[recipient.id]}
										on:click={() => copyLink(urlByRecipient[recipient.id])}
									>
										Copy
									</button>
								</td>
							</tr>
						{/each}
					</tbody>
				</table>
			</div>

			<div class="mt-4 flex items-center gap-3 text-sm">
				<button
					type="button"
					class="rounded-md border px-3 py-1 disabled:opacity-50"
					disabled={linkPage <= 1}
					on:click={() => (linkPage -= 1)}
				>
					Previous
				</button>
				<span>Page {linkPage} of {pageCount}</span>
				<button
					type="button"
					class="rounded-md border px-3 py-1 disabled:opacity-50"
					disabled={linkPage >= pageCount}
					on:click={() => (linkPage += 1)}
				>
					Next
				</button>
			</div>
			{#if linksError}
				<p class="mt-2 text-sm text-red-600">{linksError}</p>
			{/if}
		{/if}
	{/if}
</main>

<DeleteAlert
	name={pendingDelete ? `submission from ${pendingDelete.email || 'recipient'}` : ''}
	onClick={confirmDelete}
	bind:isVisible={isDeleteVisible}
/>
