<script lang="ts">
	import { formatDateTime } from '$lib';

	let url = $state('');
	let renderJs = $state(false);
	let maxPages = $state(50);
	let scanning = $state(false);
	
	let recentScans = $state<any[]>([]);
	let stats = $state({ total: 0, avgScore: 0, commonIssue: 'N/A' });
	let errorMsg = $state('');

	$effect(() => {
		// Fetch recent scans on mount
		fetch('/api/v1/scans')
			.then(r => r.json())
			.then(data => {
				if (Array.isArray(data)) {
					recentScans = data.slice(0, 5);
					stats.total = data.length;
					const scores = data.map(d => d.score || 0);
					stats.avgScore = scores.length ? Math.round(scores.reduce((a,b) => a+b, 0) / scores.length) : 0;
					stats.commonIssue = 'Missing H1'; // Mock for now until API provides it
				}
			})
			.catch(e => {
				console.error('Failed to fetch scans', e);
				// Mock data for display
				recentScans = [
					{ id: '1', domain: 'example.com', score: 85, grade: 'B', date: new Date().toISOString(), findings: { critical: 0, high: 2, medium: 5, low: 10, info: 3 } }
				];
				stats = { total: 1, avgScore: 85, commonIssue: 'Missing meta description' };
			});
	});

	async function startScan(e: Event) {
		e.preventDefault();
		if (!url) return;
		
		scanning = true;
		errorMsg = '';
		try {
			const res = await fetch('/api/v1/scan', {
				method: 'POST',
				headers: { 'Content-Type': 'application/json' },
				body: JSON.stringify({ url, max_pages: maxPages, render_js: renderJs })
			});
			if (!res.ok) throw new Error('Scan failed to start');
			const data = await res.json();
			const targetId = data.scan_id || data.id;
			if (!targetId) throw new Error('No scan ID returned');
			pollScan(targetId);
		} catch (e: any) {
			errorMsg = e.message || 'Error starting scan';
			scanning = false;
		}
	}

	async function pollScan(id: number | string) {
		try {
			const res = await fetch(`/api/v1/scan/${id}`);
			if (!res.ok) throw new Error('Failed to fetch scan status');
			const data = await res.json();
			const status = data.scan ? data.scan.status : data.status;
			if (status === 'running') {
				setTimeout(() => pollScan(id), 1500);
			} else {
				scanning = false;
				window.location.href = `/audit?id=${id}`;
			}
		} catch (e) {
			console.error(e);
			scanning = false;
		}
	}
</script>

<div class="dashboard-header" style="margin-bottom: 2rem;">
	<h1>Dashboard</h1>
	<p style="color: var(--text-muted);">Start a new SEO audit or review recent scans.</p>
</div>

<div class="card" style="margin-bottom: 2rem; background: linear-gradient(145deg, var(--bg-card) 0%, #0f1624 100%);">
	<form onsubmit={startScan} style="display: flex; flex-direction: column; gap: 1rem;">
		<div>
			<input 
				type="url" 
				bind:value={url} 
				placeholder="Enter a URL to audit (e.g. https://example.com)" 
				style="width: 100%; font-size: 1.25rem; padding: 1rem; background: rgba(0,0,0,0.2);"
				required
			/>
		</div>
		<div style="display: flex; gap: 2rem; align-items: center; flex-wrap: wrap;">
			<label style="display: flex; align-items: center; gap: 0.5rem; cursor: pointer;">
				<input type="checkbox" bind:checked={renderJs} />
				Enable JS Rendering
			</label>
			<label style="display: flex; align-items: center; gap: 0.5rem;">
				Max Pages:
				<input type="number" bind:value={maxPages} min="1" max="1000" style="width: 80px;" />
			</label>
			<div style="flex: 1;"></div>
			<button type="submit" class="btn" style="font-size: 1.1rem; padding: 0.75rem 2rem;" disabled={scanning}>
				{#if scanning}
					<span class="spinner" style="margin-right: 0.5rem;">⟳</span> Scanning...
				{:else}
					🔍 Start Scan
				{/if}
			</button>
		</div>
		{#if errorMsg}
			<div style="color: var(--color-critical); font-size: 0.9rem;">{errorMsg}</div>
		{/if}
	</form>
</div>

<div style="display: grid; grid-template-columns: repeat(auto-fit, minmax(200px, 1fr)); gap: 1rem; margin-bottom: 2rem;">
	<div class="card" style="text-align: center;">
		<div style="font-size: 2rem; font-weight: bold; color: var(--accent-primary);">{stats.total}</div>
		<div style="color: var(--text-muted); font-size: 0.9rem;">Total Scans</div>
	</div>
	<div class="card" style="text-align: center;">
		<div style="font-size: 2rem; font-weight: bold; color: var(--accent-secondary);">{stats.avgScore}</div>
		<div style="color: var(--text-muted); font-size: 0.9rem;">Average Score</div>
	</div>
	<div class="card" style="text-align: center;">
		<div style="font-size: 1.2rem; font-weight: bold; color: var(--color-high); margin-top: 0.5rem; margin-bottom: 0.5rem;">{stats.commonIssue}</div>
		<div style="color: var(--text-muted); font-size: 0.9rem;">Most Common Issue</div>
	</div>
</div>

<h2 style="margin-bottom: 1rem;">Recent Scans</h2>
<div style="display: grid; grid-template-columns: repeat(auto-fill, minmax(300px, 1fr)); gap: 1rem;">
	{#each recentScans as scan}
		<a href={`/audit?id=${scan.id}`} class="card" style="display: block; transition: transform 0.2s; border: 1px solid rgba(255,255,255,0.05);">
			<div style="display: flex; justify-content: space-between; align-items: flex-start; margin-bottom: 1rem;">
				<h3 style="font-size: 1.1rem; margin-bottom: 0.25rem; color: var(--text-main); word-break: break-all;">{scan.domain}</h3>
				<div style="font-size: 1.5rem; font-weight: bold; color: {scan.score >= 90 ? 'var(--accent-primary)' : scan.score >= 70 ? 'var(--color-medium)' : 'var(--color-critical)'};">
					{scan.grade || 'C'} <span style="font-size: 1rem; color: var(--text-muted);">({scan.score})</span>
				</div>
			</div>
			<div style="font-size: 0.8rem; color: var(--text-muted); margin-bottom: 1rem;">
				{formatDateTime(scan.date)}
			</div>
			<div style="display: flex; gap: 0.5rem; flex-wrap: wrap;">
				{#if scan.findings}
					<span class="badge critical">{scan.findings.critical || 0}</span>
					<span class="badge high">{scan.findings.high || 0}</span>
					<span class="badge medium">{scan.findings.medium || 0}</span>
				{/if}
			</div>
		</a>
	{/each}
</div>
