# Arachne (Αράχνη) — Deep SEO Auditor & Web Crawler Engine

[![Go Version](https://img.shields.io/badge/Go-1.22+-00ADD8?style=flat&logo=go)](https://golang.org)
[![SvelteKit](https://img.shields.io/badge/SvelteKit-2.0+-FF3E00?style=flat&logo=svelte)](https://kit.svelte.dev)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](https://opensource.org/licenses/MIT)
[![Daedalus Ecosystem](https://img.shields.io/badge/Part%20of-Daedalus%20Ecosystem-blue?style=flat&logo=github)](https://github.com/christoskataxenos/daedalus)
[![GitHub Project](https://img.shields.io/badge/GitHub%20Project-Ecosystem%20Roadmap-orange?style=flat&logo=github)](https://github.com/users/christoskataxenos/projects/3/views/1?layout_template=board)

> Part of the [Daedalus Ecosystem](https://github.com/christoskataxenos/daedalus).  
> Arachne functions as an independent, high-performance SEO crawler and auditor, while powering the SEO intelligence layer of the unified Daedalus Web Intelligence Platform. Track issues and development milestones on the [Daedalus Project Board](https://github.com/users/christoskataxenos/projects/3/views/1?layout_template=board).

---

Arachne (Αράχνη — in Greek mythology, the mortal weaver transformed into the first spider) is a self-hosted, open-source SEO audit and competitor intelligence engine. It crawls modern web properties, identifies on-page and technical SEO deficiencies, scores domain health, and provides actionable AI growth recommendations.

---

## The Ecosystem Architecture

```
                       ┌────────────────────────────────────────┐
                       │     DAEDALUS UNIFIED PLATFORM HUB      │
                       │   github.com/christoskataxenos/daedalus│
                       └───────────────────┬────────────────────┘
                                           │
              ┌────────────────────────────┴────────────────────────────┐
              ▼                                                         ▼
┌────────────────────────────────────────┐             ┌────────────────────────────────────────┐
│      ARACHNE (This Repository)         │             │          DIKASTIS SUBPROJECT           │
│  Deep Web Crawler, Technical SEO       │             │  Automated Cyber Defense, Security     │
│  Audits & AI Growth Recommendations    │             │  Scanners & ISO 27001 Compliance       │
│  github.com/christoskataxenos/arachne  │             │  github.com/christoskataxenos/dikastis │
└────────────────────────────────────────┘             └────────────────────────────────────────┘
```

---

## Key Features

* Configurable Deep Crawling: Crawls web domains respecting `robots.txt`, follow rules, and rate limits (powered by Colly v2).
* Headless JavaScript Rendering: Optional headless Chrome rendering via Rod (Chrome DevTools Protocol) for SPA/SSR applications (React, Next.js, Svelte, Vue).
* 12 Core SEO Checks:
  * On-Page: Title length and keywords, meta descriptions, single H1 hierarchy, image alt text, canonical tags, noindex/nofollow detection.
  * Technical: HTTPS enforcement, redirect chain tracking (>1 hop), `robots.txt` and `sitemap.xml` validation, mobile viewport tags, and response latency.
  * Structured Data: Open Graph validation (`og:*`), Twitter Cards, and JSON-LD schema parsing.
  * Link Health: Internal/external broken link (4xx/5xx) detection and empty anchor flagging.
* Objective Health Scoring: 0–100 aggregate health score with letter grades (A+ to F) weighted by severity.
* Competitor Comparison: Side-by-side SEO audit comparing two domains across core metrics.
* Streaming AI SEO Mentor: Live typewriter SSE streaming explanations and fix suggestions using local Ollama or NVIDIA NIM.
* Embedded Static Dashboard: Self-hosted SvelteKit frontend embedded directly into the compiled Go binary.

---

## Quick Start

### Prerequisites

* Go 1.21 or higher installed
* Node.js 18+ and npm installed
* Chrome or Chromium (optional, needed only for headless JavaScript rendering)
* Git installed

---

### Linux and macOS

```bash
# 1. Clone the repository
git clone https://github.com/christoskataxenos/arachne.git
cd arachne

# 2. Build the dashboard and compile binary
cd dashboard && npm install && npm run build && cd ..
go build -o arachne ./cmd/

# 3. Run the server
./arachne --port 8090
```

---

### Windows (PowerShell / Command Prompt)

```powershell
# 1. Clone the repository
git clone https://github.com/christoskataxenos/arachne.git
cd arachne

# 2. Build the dashboard and compile executable
cd dashboard
npm install
npm run build
cd ..
go build -o arachne.exe ./cmd/

# 3. Run the server
.\arachne.exe --port 8090
```

---

### Docker Deployment

```bash
docker compose up -d
```

Open `http://localhost:8090` in your web browser.

---

## Tech Stack

| Layer | Technology | Purpose |
| :--- | :--- | :--- |
| Backend Core | Go 1.22 (`net/http`) | Concurrency, REST API, crawler orchestrator |
| Frontend UI | SvelteKit 2 + Svelte 5 | Reactive static dashboard |
| Database | SQLite (`modernc.org/sqlite`) | Local embedded persistence |
| Crawler Engine | Colly v2 + goquery | High-speed HTML parsing and link discovery |
| Headless Engine | Rod (Chrome DevTools Protocol) | Full JavaScript DOM execution & screenshot capture |
| AI Advisor | Ollama / NVIDIA NIM API | Streaming remediation guidance |

---

## REST API Reference

| Method | Endpoint | Description |
| :--- | :--- | :--- |
| `POST` | `/api/v1/scan` | Initiate a new SEO crawl and audit session |
| `GET` | `/api/v1/scan/:id` | Fetch scan results, findings, and metrics |
| `GET` | `/api/v1/scans` | List all historical scan snapshots |
| `DELETE` | `/api/v1/scan/:id` | Remove a historical scan snapshot |
| `GET` | `/api/v1/health` | Health check endpoint |

---

## Project Roadmap & Related Repositories

* Main Suite: [Daedalus Hub](https://github.com/christoskataxenos/daedalus)
* Sister Subproject: [Dikastis Security Auditor](https://github.com/christoskataxenos/dikastis)
* Central Roadmap & Kanban: [Daedalus Ecosystem Board #3](https://github.com/users/christoskataxenos/projects/3/views/1?layout_template=board)

---

## License

This project is licensed under the terms of the [MIT License](LICENSE).  
Copyright (c) 2026 Christos Kataxenos.
