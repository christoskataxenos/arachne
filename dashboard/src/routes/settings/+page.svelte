<script lang="ts">
	let ollamaUrl = $state('http://localhost:11434');
	let ngcApiKey = $state('');
	let aiModel = $state('llama3');
	
	let maxPages = $state(50);
	let renderJs = $state(false);
	
	let saved = $state(false);

	$effect(() => {
		const storedOllama = localStorage.getItem('arachne_ollama_url');
		const storedNgc = localStorage.getItem('arachne_ngc_key');
		const storedModel = localStorage.getItem('arachne_model');
		const storedPages = localStorage.getItem('arachne_max_pages');
		const storedJs = localStorage.getItem('arachne_render_js');
		
		if (storedOllama) ollamaUrl = storedOllama;
		if (storedNgc) ngcApiKey = storedNgc;
		if (storedModel) aiModel = storedModel;
		if (storedPages) maxPages = parseInt(storedPages, 10);
		if (storedJs) renderJs = storedJs === 'true';
	});

	function saveSettings(e: Event) {
		e.preventDefault();
		localStorage.setItem('arachne_ollama_url', ollamaUrl);
		localStorage.setItem('arachne_ngc_key', ngcApiKey);
		localStorage.setItem('arachne_model', aiModel);
		localStorage.setItem('arachne_max_pages', maxPages.toString());
		localStorage.setItem('arachne_render_js', renderJs.toString());
		
		saved = true;
		setTimeout(() => saved = false, 3000);
	}
</script>

<div style="margin-bottom: 2rem;">
	<h1>Settings</h1>
	<p style="color: var(--text-muted);">Configure AI providers and default scan preferences. Settings are stored locally.</p>
</div>

<form onsubmit={saveSettings}>
	<div style="display: grid; grid-template-columns: repeat(auto-fit, minmax(300px, 1fr)); gap: 2rem; margin-bottom: 2rem;">
		
		<!-- AI Provider Settings -->
		<div class="card">
			<h2 style="margin-bottom: 1.5rem; font-size: 1.25rem;">AI Provider (Mentor)</h2>
			
			<div style="margin-bottom: 1rem;">
				<label style="display: block; margin-bottom: 0.5rem;">Ollama URL</label>
				<input type="url" bind:value={ollamaUrl} style="width: 100%;" placeholder="http://localhost:11434" />
			</div>
			
			<div style="margin-bottom: 1rem;">
				<label style="display: block; margin-bottom: 0.5rem;">NVIDIA NGC API Key</label>
				<input type="password" bind:value={ngcApiKey} style="width: 100%;" placeholder="nvapi-..." />
			</div>
			
			<div style="margin-bottom: 1rem;">
				<label style="display: block; margin-bottom: 0.5rem;">AI Model</label>
				<select bind:value={aiModel} style="width: 100%;">
					<option value="llama3">Llama 3 (Ollama)</option>
					<option value="mistral">Mistral (Ollama)</option>
					<option value="mixtral">Mixtral 8x7b (NVIDIA)</option>
					<option value="llama3-70b">Llama 3 70B (NVIDIA)</option>
				</select>
			</div>
		</div>

		<!-- Scan Defaults -->
		<div class="card">
			<h2 style="margin-bottom: 1.5rem; font-size: 1.25rem;">Scan Defaults</h2>
			
			<div style="margin-bottom: 1rem;">
				<label style="display: block; margin-bottom: 0.5rem;">Default Max Pages</label>
				<input type="number" bind:value={maxPages} min="1" max="10000" style="width: 100%;" />
			</div>
			
			<div style="margin-bottom: 1rem;">
				<label style="display: flex; align-items: center; gap: 0.5rem; cursor: pointer;">
					<input type="checkbox" bind:checked={renderJs} />
					Enable JS Rendering by Default
				</label>
				<p style="color: var(--text-muted); font-size: 0.85rem; margin-top: 0.5rem;">Note: JS rendering significantly slows down audits but is necessary for SPAs.</p>
			</div>
		</div>
	</div>

	<div style="display: flex; align-items: center; gap: 1rem;">
		<button type="submit" class="btn" style="padding: 0.75rem 2rem; font-size: 1.1rem;">Save Settings</button>
		{#if saved}
			<span style="color: var(--accent-primary);">✅ Settings saved successfully!</span>
		{/if}
	</div>
</form>
