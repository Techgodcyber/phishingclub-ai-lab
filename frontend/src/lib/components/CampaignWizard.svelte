<script>
	import { onMount } from 'svelte';

	let step = 1;

	async function loadOptions() {
		loadingOptions = true;
		try {
			// Fetch templates
			const templatesResponse = await fetch('/api/ai-assistant/action', {
				method: 'POST',
				headers: { 'Content-Type': 'application/json' },
				body: JSON.stringify({ action: 'list_templates', params: {} })
			});
			const templatesData = await templatesResponse.json();
			if (templatesData.success && templatesData.data.templates) {
				templates = templatesData.data.templates;
				if (templates.length > 0) selectedTemplate = templates[0].id;
			}

			// Fetch recipient groups
			const groupsResponse = await fetch('/api/ai-assistant/action', {
				method: 'POST',
				headers: { 'Content-Type': 'application/json' },
				body: JSON.stringify({ action: 'list_recipient_groups', params: {} })
			});
			const groupsData = await groupsResponse.json();
			if (groupsData.success && groupsData.data.groups) {
				groups = groupsData.data.groups;
				if (groups.length > 0) selectedGroup = groups[0].id;
			}
		} catch (e) {
			console.error('Failed to load options:', e);
		} finally {
			loadingOptions = false;
		}
	}

	onMount(() => {
		loadOptions();
	});
	let loading = false;
	let error = '';
	let success = '';

	// Step 1: Setup
	let setupDone = false;
	let setupLoading = false;
	let domainName = '';
	let targetDomain = '';
	let selectedTemplate = '';
	let selectedGroup = '';
	let templates = [];
	let groups = [];
	let loadingOptions = false;

	// Step 2: Campaign Info
	let campaignName = '';

	// Step 3: Recipients
	let recipientEmails = '';

	// Step 4: Review
	let reviewData = null;

	// Step 5: Results
	let resultLink = '';
	let resultCampaignId = '';

	async function runSetup() {
		setupLoading = true;
		error = '';
		try {
			// Setup: create domain, template, recipient group
			// (Actions will use user-selected domain from step 1)
			const setupActions = [];

			// For now, just mark as done
			setupDone = true;
			step = 2;
		} catch (e) {
			error = 'Setup failed: ' + e.message;
		} finally {
			setupLoading = false;
		}
	}

	function goToStep(s) {
		if (s === 2 && !setupDone) return;
		if (s === 4) {
			reviewData = {
				domainName,
				campaignName,
				recipientCount: recipientEmails.split('\n').filter(e => e.trim()).length,
				recipients: recipientEmails.split('\n').filter(e => e.trim())
			};
		}
		step = s;
		error = '';
	}

	async function executeAction(action, params) {
		const response = await fetch('/api/ai-assistant/action', {
			method: 'POST',
			headers: { 'Content-Type': 'application/json' },
			body: JSON.stringify({ action, params })
		});
		const data = await response.json();
		if (!data.success) throw new Error(data.error || 'Action failed');
		return data.data;
	}

	async function launchCampaign() {
		loading = true;
		error = '';
		success = '';

		try {
			const emails = recipientEmails.split('\n').filter(e => e.trim());
			if (emails.length === 0) {
				error = 'Please add at least one recipient';
				loading = false;
				return;
			}

			const mirrorTarget = targetDomain.trim();
			const labDomain = domainName.trim();

			// a mirror makes the lab domain a proxy domain, so it is not created as a regular domain
			if (!mirrorTarget) {
				await executeAction('create_domain', { domain: labDomain });
			}

			if (!selectedTemplate) {
				throw new Error('Please select a template');
			}
			if (!selectedGroup) {
				throw new Error('Please select a recipient group');
			}

			// 1. Create campaign
			const campaignResult = await executeAction('create_campaign', {
				name: campaignName,
				recipient_group_ids: [selectedGroup],
				template_id: selectedTemplate,
				schedule_at: new Date(Date.now() + 60000).toISOString(),
				save_submitted_data: true
			});
			resultCampaignId = campaignResult.campaign_id;

			// 2. Mirror the target site on the lab domain
			if (mirrorTarget) {
				await executeAction('configure_proxy', {
					campaign_id: resultCampaignId,
					target_domain: mirrorTarget,
					lab_domain: labDomain
				});
			}

			// 3. Add recipients
			await executeAction('add_recipients', {
				campaign_id: resultCampaignId,
				recipients: emails
			});

			// 4. Launch campaign
			await executeAction('launch_campaign', {
				campaign_id: resultCampaignId
			});

			// 5. Get link for first recipient
			const linkResult = await executeAction('get_campaign_link', {
				campaign_id: resultCampaignId,
				email: emails[0]
			});
			resultLink = linkResult.link;

			success = 'Campaign created and launched!';
			step = 5;
		} catch (e) {
			error = 'Failed to launch campaign: ' + e.message;
		} finally {
			loading = false;
		}
	}

	function copyLink() {
		navigator.clipboard.writeText(resultLink);
		success = 'Link copied to clipboard!';
		setTimeout(() => { success = ''; }, 2000);
	}
</script>

<div class="wizard-container">
	<div class="wizard-header">
		<h2>Phishing Campaign Wizard</h2>
		<div class="steps">
			{#each [1, 2, 3, 4, 5] as s}
				<button
					class="step-btn {s === step ? 'active' : ''} {s < step ? 'done' : ''}"
					on:click={() => goToStep(s)}
					disabled={s > step + 1}
				>
					{s}
				</button>
			{/each}
		</div>
	</div>

	{#if error}
		<div class="alert error">{error}</div>
	{/if}
	{#if success}
		<div class="alert success">{success}</div>
	{/if}

	<!-- Step 1: Setup -->
	{#if step === 1}
		<div class="step-content">
			<h3>Step 1: Configure Setup</h3>
			<p>Set up your lab domain and target site to mirror</p>

			{#if loadingOptions}
				<p class="loading">Loading options...</p>
			{/if}

			<div class="form-group">
				<label for="domain">Lab Domain (your phishing site):</label>
				<input
					id="domain"
					type="text"
					placeholder="e.g., phishing-lab.test"
					bind:value={domainName}
					class="input"
					disabled={setupDone}
				/>
				<small class="help-text">This is where you'll host the fake login page</small>
			</div>

			<div class="form-group">
				<label for="target">Target Domain (site to clone):</label>
				<input
					id="target"
					type="text"
					placeholder="e.g., bestdemowebsite.com, gmail.com"
					bind:value={targetDomain}
					class="input"
					disabled={setupDone}
				/>
				<small class="help-text">The real site you want to mirror (credentials will be captured from here)</small>
			</div>

			<div class="form-group">
				<label for="template">Template:</label>
				{#if templates.length > 0}
					<select id="template" bind:value={selectedTemplate} class="input" disabled={setupDone}>
						{#each templates as tmpl}
							<option value={tmpl.id}>{tmpl.name}</option>
						{/each}
					</select>
				{:else}
					<p class="error-text">No templates available. Create one first.</p>
				{/if}
			</div>

			<div class="form-group">
				<label for="group">Recipient Group:</label>
				{#if groups.length > 0}
					<select id="group" bind:value={selectedGroup} class="input" disabled={setupDone}>
						{#each groups as grp}
							<option value={grp.id}>{grp.name}</option>
						{/each}
					</select>
				{:else}
					<p class="info-text">No recipient groups yet. One will be created.</p>
				{/if}
			</div>

			<div class="setup-box">
				<p><strong>Setup Summary:</strong></p>
				<ul>
					<li>Lab Domain: <strong>{domainName || '(not set)'}</strong></li>
					<li>Mirror Target: <strong>{targetDomain || '(not set)'}</strong></li>
					<li>Template: <strong>{templates.find(t => t.id === selectedTemplate)?.name || 'None selected'}</strong></li>
					<li>Recipient Group: <strong>{groups.find(g => g.id === selectedGroup)?.name || 'New group will be created'}</strong></li>
				</ul>
			</div>

			<button class="btn btn-primary" on:click={runSetup} disabled={setupLoading || setupDone || !domainName.trim() || !targetDomain.trim() || !selectedTemplate}>
				{setupLoading ? 'Setting up...' : setupDone ? '✓ Setup Complete' : 'Next'}
			</button>
		</div>
	{/if}

	<!-- Step 2: Campaign Info -->
	{#if step === 2}
		<div class="step-content">
			<h3>Step 2: Campaign Details</h3>
			<p>Give your campaign a name</p>
			<input
				type="text"
				placeholder="e.g., Security Awareness Test"
				bind:value={campaignName}
				class="input"
			/>
			<button
				class="btn btn-primary"
				disabled={!campaignName.trim()}
				on:click={() => goToStep(3)}
			>
				Next
			</button>
		</div>
	{/if}

	<!-- Step 3: Recipients -->
	{#if step === 3}
		<div class="step-content">
			<h3>Step 3: Add Recipients</h3>
			<p>Paste email addresses (one per line)</p>
			<textarea
				placeholder="user1@example.com&#10;user2@example.com&#10;admin@example.com"
				bind:value={recipientEmails}
				class="textarea"
				rows="6"
			/>
			<small>{recipientEmails.split('\n').filter(e => e.trim()).length} recipients</small>
			<button
				class="btn btn-primary"
				disabled={!recipientEmails.trim()}
				on:click={() => goToStep(4)}
			>
				Next
			</button>
		</div>
	{/if}

	<!-- Step 4: Review -->
	{#if step === 4}
		<div class="step-content">
			<h3>Step 4: Review</h3>
			<div class="review-box">
				<div class="review-item">
					<strong>Campaign Name:</strong> {reviewData?.campaignName}
				</div>
				<div class="review-item">
					<strong>Recipients:</strong> {reviewData?.recipientCount} email(s)
				</div>
				<div class="review-item">
					<strong>Domain:</strong> {reviewData?.domainName}
				</div>
			</div>
			<p class="warning">⚠️ Clicking Launch will create the campaign and generate phishing links.</p>
			<button class="btn btn-danger" on:click={launchCampaign} disabled={loading}>
				{loading ? 'Launching...' : '🚀 Launch Campaign'}
			</button>
		</div>
	{/if}

	<!-- Step 5: Results -->
	{#if step === 5}
		<div class="step-content">
			<h3>✓ Campaign Live!</h3>
			<div class="result-box">
				<p><strong>Campaign ID:</strong> {resultCampaignId}</p>
				<p><strong>Your Phishing Link:</strong></p>
				<div class="link-box">
					<input type="text" readonly value={resultLink} class="link-input" />
					<button class="btn btn-copy" on:click={copyLink}>📋 Copy</button>
				</div>
			</div>
			<p class="tip">This is the link for the first recipient only. Every recipient has their own link. Open the campaign on the <a href="/results/">Results</a> page to copy them.</p>
		</div>
	{/if}
</div>

<style>
	.wizard-container {
		max-width: 600px;
		margin: 20px auto;
		background: white;
		border-radius: 8px;
		box-shadow: 0 2px 10px rgba(0, 0, 0, 0.1);
		padding: 30px;
	}

	.wizard-header {
		margin-bottom: 30px;
		text-align: center;
	}

	.wizard-header h2 {
		margin: 0 0 20px 0;
		font-size: 24px;
	}

	.steps {
		display: flex;
		justify-content: center;
		gap: 10px;
	}

	.step-btn {
		width: 40px;
		height: 40px;
		border: 2px solid #ddd;
		border-radius: 50%;
		background: white;
		cursor: pointer;
		font-weight: bold;
		transition: all 0.3s;
	}

	.step-btn:disabled {
		opacity: 0.5;
		cursor: not-allowed;
	}

	.step-btn.active {
		background: #007bff;
		color: white;
		border-color: #007bff;
	}

	.step-btn.done {
		background: #28a745;
		color: white;
		border-color: #28a745;
	}

	.alert {
		padding: 12px;
		margin-bottom: 20px;
		border-radius: 4px;
	}

	.alert.error {
		background: #f8d7da;
		color: #721c24;
		border: 1px solid #f5c6cb;
	}

	.alert.success {
		background: #d4edda;
		color: #155724;
		border: 1px solid #c3e6cb;
	}

	.step-content {
		min-height: 300px;
	}

	.step-content h3 {
		margin-top: 0;
		margin-bottom: 10px;
		font-size: 20px;
	}

	.step-content p {
		color: #666;
		margin-bottom: 20px;
	}

	.input,
	.textarea {
		width: 100%;
		padding: 10px;
		margin-bottom: 15px;
		border: 1px solid #ddd;
		border-radius: 4px;
		font-family: inherit;
		font-size: 14px;
		box-sizing: border-box;
	}

	.textarea {
		resize: vertical;
	}

	.input:focus,
	.textarea:focus {
		outline: none;
		border-color: #007bff;
		box-shadow: 0 0 0 3px rgba(0, 123, 255, 0.1);
	}

	small {
		display: block;
		color: #999;
		margin-bottom: 15px;
	}

	.help-text {
		display: block;
		color: #666;
		font-size: 12px;
		margin-top: -10px;
		margin-bottom: 15px;
		font-style: italic;
	}

	.form-group {
		margin-bottom: 20px;
	}

	.form-group label {
		display: block;
		margin-bottom: 8px;
		font-weight: bold;
		color: #333;
	}

	select {
		width: 100%;
		padding: 10px;
		border: 1px solid #ddd;
		border-radius: 4px;
		font-family: inherit;
		font-size: 14px;
		background: white;
		cursor: pointer;
	}

	select:focus {
		outline: none;
		border-color: #007bff;
		box-shadow: 0 0 0 3px rgba(0, 123, 255, 0.1);
	}

	select:disabled {
		background: #f5f5f5;
		cursor: not-allowed;
		opacity: 0.7;
	}

	.error-text {
		color: #dc3545;
		margin: 0;
		font-size: 14px;
	}

	.info-text {
		color: #17a2b8;
		margin: 0;
		font-size: 14px;
	}

	.loading {
		color: #666;
		font-style: italic;
		margin: 20px 0;
	}

	.btn {
		padding: 12px 20px;
		border: none;
		border-radius: 4px;
		cursor: pointer;
		font-size: 14px;
		font-weight: bold;
		transition: all 0.3s;
		width: 100%;
	}

	.btn:disabled {
		opacity: 0.5;
		cursor: not-allowed;
	}

	.btn-primary {
		background: #007bff;
		color: white;
	}

	.btn-primary:hover:not(:disabled) {
		background: #0056b3;
	}

	.btn-danger {
		background: #dc3545;
		color: white;
		margin-top: 20px;
	}

	.btn-danger:hover:not(:disabled) {
		background: #c82333;
	}

	.btn-copy {
		background: #28a745;
		color: white;
		padding: 8px 15px;
		width: auto;
		margin-left: 10px;
	}

	.btn-copy:hover:not(:disabled) {
		background: #218838;
	}

	.setup-box,
	.review-box {
		background: #f8f9fa;
		padding: 20px;
		border-radius: 4px;
		margin-bottom: 20px;
	}

	.setup-box ul {
		list-style: none;
		padding: 0;
	}

	.setup-box li {
		padding: 8px 0;
		font-size: 14px;
	}

	.review-item {
		padding: 10px 0;
		border-bottom: 1px solid #ddd;
	}

	.review-item:last-child {
		border-bottom: none;
	}

	.warning {
		background: #fff3cd;
		padding: 12px;
		border-radius: 4px;
		margin: 20px 0;
		border-left: 4px solid #ffc107;
		color: #856404;
	}

	.result-box {
		background: #d4edda;
		padding: 20px;
		border-radius: 4px;
		margin-bottom: 20px;
	}

	.link-box {
		display: flex;
		gap: 10px;
		margin: 15px 0;
	}

	.link-input {
		flex: 1;
		padding: 10px;
		border: 1px solid #28a745;
		border-radius: 4px;
		font-family: monospace;
		font-size: 12px;
	}

	.tip {
		background: #e7f3ff;
		padding: 12px;
		border-radius: 4px;
		border-left: 4px solid #007bff;
		color: #004085;
		font-size: 14px;
	}
</style>
