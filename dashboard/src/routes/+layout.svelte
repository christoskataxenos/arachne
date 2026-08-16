<script lang="ts">
	import { page } from '$app/stores';
	import '../app.css';
	let { children } = $props();
</script>

<div class="layout-container">
	<aside class="sidebar">
		<div class="sidebar-logo">
			<span>Arachne</span>
		</div>
		<div class="subtitle" style="margin-bottom: 2rem; color: var(--text-muted); font-size: 0.85rem; padding-left: 0.5rem;">
			SEO Auditor & Intelligence
		</div>

		<nav class="nav-links">
			<a href="/" class="nav-link" class:active={$page.url.pathname === '/'}>
				<span>Dashboard</span>
			</a>
			<a href="/audit" class="nav-link" class:active={$page.url.pathname.startsWith('/audit')}>
				<span>Audit Report</span>
			</a>
			<a href="/history" class="nav-link" class:active={$page.url.pathname.startsWith('/history')}>
				<span>Scan History</span>
			</a>
			<a href="/compare" class="nav-link" class:active={$page.url.pathname.startsWith('/compare')}>
				<span>Competitor Compare</span>
			</a>
			<a href="/settings" class="nav-link" class:active={$page.url.pathname.startsWith('/settings')}>
				<span>Settings</span>
			</a>
		</nav>
	</aside>

	<main class="main-content">
		{@render children()}
	</main>
</div>
