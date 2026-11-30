<script>
	import { onMount } from 'svelte';
	import { page } from '$app/stores';
	import IconButton from './IconButton.svelte';

	let isOpen = false;
	let messages = [];
	let inputValue = '';
	let isLoading = false;
	let selectedModel = 'claude'; // claude or deepseek
	let scrollContainer;
	let executingAction = null;

	const toggleChat = () => {
		isOpen = !isOpen;
		if (isOpen && messages.length === 0) {
			messages = [
				{
					id: 'initial',
					role: 'assistant',
					content: `Hi! I'm your Phishing Club assistant. Ask me anything about configuring campaigns, proxies, landing pages, or any feature in this tool.`
				}
			];
		}
	};

	const scrollToBottom = () => {
		if (scrollContainer) {
			setTimeout(() => {
				scrollContainer.scrollTop = scrollContainer.scrollHeight;
			}, 0);
		}
	};

	$: if (messages.length) scrollToBottom();

	const sendMessage = async () => {
		if (!inputValue.trim()) return;

		const userMessage = {
			id: Date.now().toString(),
			role: 'user',
			content: inputValue
		};

		messages = [...messages, userMessage];
		inputValue = '';
		isLoading = true;

		try {
			const response = await fetch('/api/ai-assistant', {
				method: 'POST',
				headers: {
					'Content-Type': 'application/json'
				},
				body: JSON.stringify({
					message: userMessage.content,
					model: selectedModel,
					context: {
						page: $page.url.pathname,
						route: $page.route.id
					},
					conversationHistory: messages.slice(0, -1)
				})
			});

			if (!response.ok) throw new Error('Failed to get response');
			const data = await response.json();

			messages = [
				...messages,
				{
					id: (Date.now() + 1).toString(),
					role: 'assistant',
					content: data.response,
					toolCalls: data.toolCalls,
					hasActions: data.hasActions
				}
			];
		} catch (error) {
			console.error('AI Assistant error:', error);
			messages = [
				...messages,
				{
					id: (Date.now() + 1).toString(),
					role: 'assistant',
					content: 'Sorry, I encountered an error. Please try again.'
				}
			];
		} finally {
			isLoading = false;
		}
	};

	const handleKeyDown = (e) => {
		if (e.key === 'Enter' && !e.shiftKey) {
			e.preventDefault();
			sendMessage();
		}
	};

	const clearMessages = () => {
		messages = [
			{
				id: 'cleared',
				role: 'assistant',
				content: 'Chat cleared. How can I help you with Phishing Club?'
			}
		];
	};

	const executeAction = async (action) => {
		executingAction = action.id;
		try {
			const response = await fetch('/api/ai-assistant/action', {
				method: 'POST',
				headers: {
					'Content-Type': 'application/json'
				},
				body: JSON.stringify({
					action: action.name,
					params: action.arguments
				})
			});

			if (!response.ok) throw new Error('Failed to execute action');
			const result = await response.json();

			// Add action result to messages
			messages = [
				...messages,
				{
					id: (Date.now() + Math.random()).toString(),
					role: 'assistant',
					content: result.success
						? `✅ Action executed successfully!\n\n${JSON.stringify(result.data, null, 2)}`
						: `❌ Action failed: ${result.error}`
				}
			];
		} catch (error) {
			console.error('Action execution error:', error);
			messages = [
				...messages,
				{
					id: (Date.now() + Math.random()).toString(),
					role: 'assistant',
					content: `❌ Failed to execute action: ${error.message}`
				}
			];
		} finally {
			executingAction = null;
		}
	};
</script>

<div class="ai-assistant-container">
	<!-- Chat Button (always visible) -->
	<button class="chat-toggle" on:click={toggleChat} title="Open AI Assistant">
		<svg width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
			<path d="M21 15a2 2 0 0 1-2 2H7l-4 4V5a2 2 0 0 1 2-2h14a2 2 0 0 1 2 2z" />
		</svg>
	</button>

	<!-- Chat Window -->
	{#if isOpen}
		<div class="chat-window">
			<!-- Header -->
			<div class="chat-header">
				<h3>Phishing Club Assistant</h3>
				<div class="header-controls">
					<select bind:value={selectedModel} class="model-select">
						<option value="claude">Claude</option>
						<option value="deepseek">Deepseek</option>
					</select>
					<button on:click={clearMessages} class="icon-btn" title="Clear chat">
						<svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
							<polyline points="3 6 5 4 21 4 23 6 23 20a2 2 0 0 1-2 2H3a2 2 0 0 1-2-2V6" />
							<line x1="10" y1="11" x2="10" y2="17" />
							<line x1="14" y1="11" x2="14" y2="17" />
						</svg>
					</button>
					<button on:click={toggleChat} class="icon-btn" title="Close">
						<svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
							<line x1="18" y1="6" x2="6" y2="18" />
							<line x1="6" y1="6" x2="18" y2="18" />
						</svg>
					</button>
				</div>
			</div>

			<!-- Messages -->
			<div class="chat-messages" bind:this={scrollContainer}>
				{#each messages as msg (msg.id)}
					<div class="message {msg.role}">
						<div class="message-content">
							{msg.content}
						</div>
						{#if msg.toolCalls && msg.toolCalls.length > 0}
							<div class="actions">
								{#each msg.toolCalls as action (action.id)}
									<button
										class="action-btn"
										on:click={() => executeAction(action)}
										disabled={executingAction === action.id}
									>
										{executingAction === action.id ? '⏳ Executing...' : `Execute: ${action.name}`}
									</button>
								{/each}
							</div>
						{/if}
					</div>
				{/each}
				{#if isLoading}
					<div class="message assistant">
						<div class="message-content loading">
							<span></span>
							<span></span>
							<span></span>
						</div>
					</div>
				{/if}
			</div>

			<!-- Input -->
			<div class="chat-input-container">
				<textarea
					bind:value={inputValue}
					on:keydown={handleKeyDown}
					placeholder="Ask about campaigns, proxies, templates..."
					disabled={isLoading}
					class="chat-input"
				/>
				<button on:click={sendMessage} disabled={isLoading || !inputValue.trim()} class="send-btn">
					{#if isLoading}
						<svg width="16" height="16" viewBox="0 0 24 24" fill="currentColor" class="spinner">
							<circle cx="12" cy="12" r="2" />
						</svg>
					{:else}
						<svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
							<line x1="22" y1="2" x2="11" y2="13" />
							<polygon points="22 2 15 22 11 13 2 9 22 2" />
						</svg>
					{/if}
				</button>
			</div>
		</div>
	{/if}
</div>

<style>
	.ai-assistant-container {
		position: fixed;
		bottom: 20px;
		right: 20px;
		z-index: 1000;
		font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, sans-serif;
	}

	.chat-toggle {
		width: 56px;
		height: 56px;
		border-radius: 50%;
		background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
		color: white;
		border: none;
		cursor: pointer;
		display: flex;
		align-items: center;
		justify-content: center;
		box-shadow: 0 4px 12px rgba(0, 0, 0, 0.15);
		transition: all 0.3s ease;
	}

	.chat-toggle:hover {
		transform: scale(1.1);
		box-shadow: 0 6px 20px rgba(0, 0, 0, 0.2);
	}

	.chat-window {
		position: absolute;
		bottom: 80px;
		right: 0;
		width: 400px;
		height: 500px;
		background: white;
		border-radius: 12px;
		box-shadow: 0 5px 40px rgba(0, 0, 0, 0.16);
		display: flex;
		flex-direction: column;
		overflow: hidden;
	}

	@media (max-width: 480px) {
		.chat-window {
			width: calc(100vw - 40px);
			height: calc(100vh - 100px);
			right: 20px;
			left: 20px;
		}
	}

	.chat-header {
		padding: 16px;
		background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
		color: white;
		display: flex;
		justify-content: space-between;
		align-items: center;
		gap: 8px;
	}

	.chat-header h3 {
		margin: 0;
		font-size: 16px;
		font-weight: 600;
	}

	.header-controls {
		display: flex;
		gap: 8px;
		align-items: center;
	}

	.model-select {
		padding: 4px 8px;
		border: none;
		border-radius: 4px;
		background: rgba(255, 255, 255, 0.2);
		color: white;
		font-size: 12px;
		cursor: pointer;
	}

	.model-select option {
		background: #333;
		color: white;
	}

	.icon-btn {
		background: rgba(255, 255, 255, 0.2);
		border: none;
		color: white;
		cursor: pointer;
		padding: 4px 8px;
		border-radius: 4px;
		display: flex;
		align-items: center;
		justify-content: center;
		transition: background 0.2s;
	}

	.icon-btn:hover {
		background: rgba(255, 255, 255, 0.3);
	}

	.chat-messages {
		flex: 1;
		overflow-y: auto;
		padding: 16px;
		display: flex;
		flex-direction: column;
		gap: 12px;
	}

	.message {
		display: flex;
		margin-bottom: 8px;
	}

	.message.user {
		justify-content: flex-end;
	}

	.message.assistant {
		justify-content: flex-start;
	}

	.message-content {
		max-width: 75%;
		padding: 8px 12px;
		border-radius: 8px;
		line-height: 1.4;
		font-size: 14px;
	}

	.message.user .message-content {
		background: #667eea;
		color: white;
		border-radius: 8px 2px 8px 8px;
	}

	.message.assistant .message-content {
		background: #f0f0f0;
		color: #333;
		border-radius: 2px 8px 8px 8px;
	}

	.message-content.loading {
		display: flex;
		gap: 4px;
		align-items: center;
		padding: 8px 12px;
	}

	.message-content.loading span {
		width: 6px;
		height: 6px;
		border-radius: 50%;
		background: #667eea;
		animation: pulse 1.4s infinite;
	}

	.message-content.loading span:nth-child(2) {
		animation-delay: 0.2s;
	}

	.message-content.loading span:nth-child(3) {
		animation-delay: 0.4s;
	}

	@keyframes pulse {
		0%,
		80%,
		100% {
			opacity: 0.4;
		}
		40% {
			opacity: 1;
		}
	}

	.chat-input-container {
		display: flex;
		gap: 8px;
		padding: 12px;
		border-top: 1px solid #e0e0e0;
		background: white;
	}

	.chat-input {
		flex: 1;
		padding: 8px 12px;
		border: 1px solid #ddd;
		border-radius: 6px;
		font-size: 14px;
		resize: none;
		font-family: inherit;
		transition: border-color 0.2s;
	}

	.chat-input:focus {
		outline: none;
		border-color: #667eea;
		box-shadow: 0 0 0 2px rgba(102, 126, 234, 0.1);
	}

	.chat-input:disabled {
		opacity: 0.6;
		cursor: not-allowed;
	}

	.send-btn {
		width: 36px;
		height: 36px;
		padding: 0;
		background: #667eea;
		color: white;
		border: none;
		border-radius: 6px;
		cursor: pointer;
		display: flex;
		align-items: center;
		justify-content: center;
		transition: background 0.2s;
	}

	.send-btn:hover:not(:disabled) {
		background: #5568d3;
	}

	.send-btn:disabled {
		opacity: 0.5;
		cursor: not-allowed;
	}

	.spinner {
		animation: spin 1s linear infinite;
	}

	@keyframes spin {
		to {
			transform: rotate(360deg);
		}
	}

	.actions {
		margin-top: 8px;
		display: flex;
		flex-direction: column;
		gap: 6px;
	}

	.action-btn {
		padding: 6px 12px;
		background: #667eea;
		color: white;
		border: none;
		border-radius: 4px;
		font-size: 12px;
		cursor: pointer;
		transition: all 0.2s;
		text-align: left;
	}

	.action-btn:hover:not(:disabled) {
		background: #5568d3;
		transform: translateX(2px);
	}

	.action-btn:disabled {
		opacity: 0.6;
		cursor: not-allowed;
	}
</style>
