<script>
	import { onMount } from 'svelte';
	import { api } from '$lib/api/apiProxy.js';
	import { addToast } from '$lib/store/toast';
	import { showIsLoading, hideIsLoading } from '$lib/store/loading';
	import SettingsCard from '$lib/components/SettingsCard.svelte';
	import StatusBadge from '$lib/components/StatusBadge.svelte';
	import Button from '$lib/components/Button.svelte';
	import Form from '$lib/components/Form.svelte';
	import FormButton from '$lib/components/FormButton.svelte';
	import FormError from '$lib/components/FormError.svelte';
	import PasswordField from '$lib/components/PasswordField.svelte';

	const providers = [
		{ id: 'claude', title: 'Claude', placeholder: 'sk-ant-...' },
		{ id: 'deepseek', title: 'DeepSeek', placeholder: 'sk-...' }
	];

	let loaded = false;
	let statuses = {};
	let newKeys = { claude: '', deepseek: '' };
	let formErrors = { claude: '', deepseek: '' };
	let busy = { claude: false, deepseek: false };

	const setFor = (store, provider, value) => ({ ...store, [provider]: value });

	const refresh = async (provider) => {
		try {
			const res = await api.aiAssistant.getKeyStatus(provider);
			if (res.success) {
				statuses = setFor(statuses, provider, res.data);
			}
		} catch (e) {
			console.error('failed to load AI API key status', e);
		}
	};

	onMount(async () => {
		showIsLoading();
		try {
			await Promise.all(providers.map((p) => refresh(p.id)));
		} finally {
			loaded = true;
			hideIsLoading();
		}
	});

	const save = async (provider) => {
		formErrors = setFor(formErrors, provider, '');
		const key = (newKeys[provider] || '').trim();
		if (!key) {
			formErrors = setFor(formErrors, provider, 'Enter an API key');
			return;
		}
		busy = setFor(busy, provider, true);
		try {
			const res = await api.aiAssistant.setKey(provider, key);
			if (!res.success) {
				formErrors = setFor(formErrors, provider, res.error || 'Failed to save API key');
				return;
			}
			newKeys = setFor(newKeys, provider, '');
			addToast('API key saved', 'Success');
			await refresh(provider);
		} catch (e) {
			formErrors = setFor(formErrors, provider, 'Failed to save API key');
			console.error('failed to save AI API key', e);
		} finally {
			busy = setFor(busy, provider, false);
		}
	};

	const clear = async (provider) => {
		formErrors = setFor(formErrors, provider, '');
		busy = setFor(busy, provider, true);
		try {
			const res = await api.aiAssistant.clearKey(provider);
			if (!res.success) {
				formErrors = setFor(formErrors, provider, res.error || 'Failed to remove API key');
				return;
			}
			addToast('Saved API key removed', 'Success');
			await refresh(provider);
		} catch (e) {
			formErrors = setFor(formErrors, provider, 'Failed to remove API key');
			console.error('failed to remove AI API key', e);
		} finally {
			busy = setFor(busy, provider, false);
		}
	};
</script>

{#if loaded}
	<div class="flex flex-wrap gap-6">
		{#each providers as provider (provider.id)}
			{@const status = statuses[provider.id]}
			<SettingsCard
				title="{provider.title} API Key"
				description="Key the AI assistant uses when it runs on {provider.title}."
			>
				<div class="mb-4 flex flex-wrap items-center gap-2 text-sm">
					<span class="text-gray-500 dark:text-gray-400 transition-colors duration-200">Status</span>
					{#if status?.source === 'dashboard'}
						<StatusBadge tone="success">Saved in dashboard</StatusBadge>
					{:else if status?.source === 'environment'}
						<StatusBadge tone="info">From .env file</StatusBadge>
					{:else}
						<StatusBadge tone="warning">Not set</StatusBadge>
					{/if}
					{#if status?.hint}
						<span class="font-mono text-gray-600 dark:text-gray-300">...{status.hint}</span>
					{/if}
				</div>
				<Form on:submit={() => save(provider.id)} fullWidth>
					<PasswordField
						id="aiKey-{provider.id}"
						width="full"
						maxLength={512}
						placeholder={provider.placeholder}
						bind:value={newKeys[provider.id]}
					>
						{status?.source === 'dashboard' || status?.source === 'environment'
							? 'Replace API key'
							: 'API key'}
					</PasswordField>
					<FormError message={formErrors[provider.id]} />
					<div class="mt-6 flex flex-wrap items-center justify-between gap-2">
						{#if status?.source === 'dashboard'}
							<Button
								type="button"
								size={'large'}
								variant="danger-outline"
								disabled={busy[provider.id]}
								on:click={() => clear(provider.id)}
							>
								Remove saved key
							</Button>
						{:else}
							<span></span>
						{/if}
						<FormButton size={'large'} isSubmitting={busy[provider.id]}>Save Key</FormButton>
					</div>
				</Form>
			</SettingsCard>
		{/each}
	</div>
	<p class="mt-6 max-w-2xl text-sm text-gray-600 dark:text-gray-300 transition-colors duration-200">
		A key saved here is stored in the app database and takes priority over the .env value. Remove
		the saved key to go back to .env. Anyone with access to the database can read it.
	</p>
{/if}
