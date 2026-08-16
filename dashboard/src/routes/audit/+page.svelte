<script lang="ts">
	import { page } from '$app/stores';
	import { formatDateTime } from '$lib';
	
	let scanId = $derived($page.url.searchParams.get('id'));
	let auditData = $state<any>(null);
	let loading = $state(true);
	let activeTab = $state('On-Page SEO');

	$effect(() => {
		if (scanId && scanId !== 'undefined') {
			fetch(`/api/v1/scan/${scanId}`)
				.then(r => {
					if (!r.ok) throw new Error('Scan not found');
					return r.json();
				})
				.then(data => {
					const scan = data.scan || data;
					const rawFindings = data.findings || [];
					
					const cats: Record<string, any[]> = {
						'On-Page SEO': [],
						'Technical SEO': [],
						'Structured Data': [],
						'Link Health': []
					};

					for (const f of rawFindings) {
						let categoryName = 'On-Page SEO';
						if (f.category === 'technical') categoryName = 'Technical SEO';
						else if (f.category === 'structured') categoryName = 'Structured Data';
						else if (f.category === 'links') categoryName = 'Link Health';

						cats[categoryName].push({
							severity: f.severity,
							name: f.check_id.replace(/_/g, ' ').toUpperCase(),
							message: f.message,
							suggestion: f.suggestion || 'Review element to comply with SEO best practices.',
							url: f.page_url
						});
					}

					auditData = {
						domain: scan.domain,
						score: Math.round(scan.score),
						grade: scan.grade || 'N/A',
						date: scan.completed_at || scan.started_at,
						findings: {
							critical: scan.critical_count || 0,
							high: scan.high_count || 0,
							medium: scan.medium_count || 0,
							low: scan.low_count || 0,
							info: scan.info_count || 0
						},
						categories: cats
					};
					loading = false;
				})
				.catch(e => {
					console.error(e);
					loading = false;
				});
		} else {
			loading = false;
		}
	});

	async function askMentor(finding: any) {
		alert(`Requesting AI explanation for: ${finding.name}`);
		// Implementation for POST /api/v1/ai/explain would go here
	}
	
	function getSeverityColor(sev: string) {
		switch (sev.toLowerCase()) {
			case 'critical': return 'var(--color-critical)';
			case 'high': return 'var(--color-high)';
			case 'medium': return 'var(--color-medium)';
			case 'low': return 'var(--color-low)';
			default: return 'var(--color-info)';
		}
	}
</script>

{#if loading}
	<div style="display: flex; justify-content: center; padding: 4rem;">
		<span class="spinner" style="font-size: 2rem;">🕸️</span>
	</div>
{:else if auditData}
	<div style="display: flex; justify-content: space-between; align-items: center; margin-bottom: 2rem;">
		<div>
			<h1 style="font-size: 2rem; margin-bottom: 0.5rem;">{auditData.domain}</h1>
			<p style="color: var(--text-muted);">Scanned on {formatDateTime(auditData.date)}</p>
		</div>
		<div style="display: flex; gap: 1rem;">
			<button class="btn" style="background: rgba(255,255,255,0.1); color: var(--text-main);">Export JSON</button>
			<button class="btn" style="background: rgba(255,255,255,0.1); color: var(--text-main);">Export Markdown</button>
		</div>
	</div>

	<div class="card" style="margin-bottom: 2rem; display: flex; align-items: center; gap: 2rem;">
		<!-- Score Gauge -->
		<div style="position: relative; width: 120px; height: 120px; border-radius: 50%; background: conic-gradient(var(--accent-primary) {auditData.score}%, rgba(255,255,255,0.1) 0); display: flex; align-items: center; justify-content: center;">
			<div style="position: absolute; width: 100px; height: 100px; background: var(--bg-card); border-radius: 50%; display: flex; align-items: center; justify-content: center; flex-direction: column;">
				<span style="font-size: 2rem; font-weight: bold;">{auditData.grade}</span>
			</div>
		</div>
		<div>
			<h2 style="font-size: 1.5rem; margin-bottom: 0.5rem;">SEO Score: {auditData.score}/100</h2>
			<p style="color: var(--text-muted);">Overall health and optimization status.</p>
		</div>
	</div>

	<!-- Severity Summary -->
	<div style="display: grid; grid-template-columns: repeat(5, 1fr); gap: 1rem; margin-bottom: 2rem;">
		<div class="card" style="border-top: 3px solid var(--color-critical); text-align: center;">
			<div style="font-size: 1.5rem; font-weight: bold; color: var(--color-critical);">{auditData.findings.critical}</div>
			<div style="font-size: 0.8rem; color: var(--text-muted);">Critical</div>
		</div>
		<div class="card" style="border-top: 3px solid var(--color-high); text-align: center;">
			<div style="font-size: 1.5rem; font-weight: bold; color: var(--color-high);">{auditData.findings.high}</div>
			<div style="font-size: 0.8rem; color: var(--text-muted);">High</div>
		</div>
		<div class="card" style="border-top: 3px solid var(--color-medium); text-align: center;">
			<div style="font-size: 1.5rem; font-weight: bold; color: var(--color-medium);">{auditData.findings.medium}</div>
			<div style="font-size: 0.8rem; color: var(--text-muted);">Medium</div>
		</div>
		<div class="card" style="border-top: 3px solid var(--color-low); text-align: center;">
			<div style="font-size: 1.5rem; font-weight: bold; color: var(--color-low);">{auditData.findings.low}</div>
			<div style="font-size: 0.8rem; color: var(--text-muted);">Low</div>
		</div>
		<div class="card" style="border-top: 3px solid var(--color-info); text-align: center;">
			<div style="font-size: 1.5rem; font-weight: bold; color: var(--color-info);">{auditData.findings.info}</div>
			<div style="font-size: 0.8rem; color: var(--text-muted);">Info</div>
		</div>
	</div>

	<!-- Categories -->
	<div class="card" style="padding: 0;">
		<div style="display: flex; border-bottom: 1px solid rgba(255,255,255,0.05);">
			{#each ['On-Page SEO', 'Technical SEO', 'Structured Data', 'Link Health'] as cat}
				<button 
					style="padding: 1rem 1.5rem; background: transparent; border: none; color: {activeTab === cat ? 'var(--accent-primary)' : 'var(--text-muted)'}; border-bottom: 2px solid {activeTab === cat ? 'var(--accent-primary)' : 'transparent'}; font-weight: {activeTab === cat ? '600' : '400'};"
					onclick={() => activeTab = cat}
				>
					{cat}
				</button>
			{/each}
		</div>
		<div style="padding: 1.5rem;">
			{#if auditData.categories[activeTab]?.length > 0}
				<div style="display: flex; flex-direction: column; gap: 1rem;">
					{#each auditData.categories[activeTab] as finding}
						<div style="border: 1px solid rgba(255,255,255,0.05); border-radius: 6px; padding: 1rem; background: rgba(0,0,0,0.1);">
							<div style="display: flex; justify-content: space-between; align-items: flex-start; margin-bottom: 0.5rem;">
								<div style="display: flex; align-items: center; gap: 0.75rem;">
									<span class="badge {finding.severity}">{finding.severity}</span>
									<h4 style="font-size: 1.1rem; margin: 0;">{finding.name}</h4>
								</div>
								<button class="btn" style="padding: 0.25rem 0.5rem; font-size: 0.8rem;" onclick={() => askMentor(finding)}>🤖 AI Mentor</button>
							</div>
							<p style="margin-bottom: 0.5rem;">{finding.message}</p>
							<div style="font-size: 0.9rem; color: var(--text-muted); background: rgba(0,212,170,0.05); padding: 0.5rem; border-left: 3px solid var(--accent-primary); border-radius: 4px; margin-bottom: 0.5rem;">
								<strong>Suggestion:</strong> {finding.suggestion}
							</div>
							<div style="font-size: 0.8rem; color: var(--color-secondary);">
								<a href={finding.url} target="_blank" style="color: var(--accent-secondary);">{finding.url}</a>
							</div>
						</div>
					{/each}
				</div>
			{:else}
				<div style="text-align: center; padding: 2rem; color: var(--text-muted);">
					No findings in this category! 🎉
				</div>
			{/if}
		</div>
	</div>
{:else}
	<div style="text-align: center; padding: 4rem;">
		No scan ID provided or scan not found.
	</div>
{/if}
