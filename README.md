# Arachne (Αράχνη) — SEO Auditor & Competitor Intelligence Platform

A self-hosted, open-source SEO audit platform that crawls any website, identifies technical SEO issues, scores findings by impact severity, and provides AI-powered actionable recommendations.

## Features

- **Full-Site Crawl** — Crawls up to 50 pages per domain (configurable), respects robots.txt
- **12 Core SEO Checks** — Title tags, meta descriptions, heading hierarchy, image alt text, canonical tags, Open Graph, Twitter Cards, broken links, HTTPS validation, robots.txt, sitemap.xml, and more
- **JS Rendering** — Optional headless Chrome rendering (via Rod) for JavaScript-heavy sites (React, Next.js, Vue)
- **SEO Scoring** — Aggregate 0-100 score with letter grades (A+ to F)
- **Competitor Comparison** — Side-by-side SEO audit of two domains
- **AI Mentor** — AI-powered explanations for each finding with actionable fix suggestions (Ollama / NVIDIA NGC)
- **Scan History** — Track SEO health over time with historical audit snapshots
- **Export** — Download reports as JSON or Markdown

## Quick Start

### Prerequisites

- Go 1.21+
- Node.js 18+ (for building the dashboard)
- Chrome/Chromium (optional, for JS rendering)

### Build

```bash
# Clone the repository
git clone https://github.com/christoskataxenos/arachne.git
cd arachne

# Build the dashboard
cd dashboard && npm install && npm run build && cd ..

# Build the binary
go build -o arachne ./cmd/

# Run
./arachne --port 8090
```

Open http://localhost:8090 in your browser.

### Docker

```bash
docker compose up -d
```

## Architecture

```
Go Backend (net/http)          SvelteKit Frontend (Static)
├── Crawler (Colly v2)         ├── Dashboard (Home)
├── JS Renderer (Rod)          ├── Audit Report
├── SEO Analyzers              ├── Scan History
│   ├── On-Page                ├── Competitor Compare
│   ├── Technical              └── Settings
│   ├── Structured Data
│   └── Link Health
├── Scoring Engine
├── REST API (port 8090)
└── SQLite Database
```

## Tech Stack

| Component | Technology |
|---|---|
| Backend | Go (net/http) |
| Frontend | SvelteKit 2 + Svelte 5 (Static Adapter) |
| Database | SQLite (modernc.org/sqlite, pure Go) |
| Crawler | Colly v2 + goquery |
| JS Renderer | Rod (Chrome DevTools Protocol) |
| AI Integration | Ollama / NVIDIA NGC API |

## API Endpoints

| Method | Endpoint | Description |
|---|---|---|
| `POST` | `/api/v1/scan` | Start a new SEO audit |
| `GET` | `/api/v1/scan/:id` | Get scan results with findings |
| `GET` | `/api/v1/scans` | List all past scans |
| `DELETE` | `/api/v1/scan/:id` | Delete a scan |
| `GET` | `/api/v1/health` | Health check |

## SEO Checks

### On-Page
- Title tag presence and length (40-60 chars recommended)
- Meta description presence and length (120-160 chars)
- Single H1 tag with logical heading hierarchy
- Image alt text validation
- Canonical tag presence and validity
- Meta robots noindex/nofollow detection

### Technical
- HTTPS enforcement and mixed content detection
- Redirect chain detection (>1 hop)
- robots.txt validation
- sitemap.xml existence and validity
- Mobile viewport meta tag
- Response time monitoring

### Structured Data
- Open Graph tags (og:title, og:description, og:image, og:url)
- Twitter Cards (twitter:card, twitter:title, twitter:image)
- JSON-LD presence and syntax validation

### Link Health
- Internal and external broken links (4xx/5xx)
- Empty anchor text detection
- Internal nofollow link flagging

## Scoring

| Grade | Score | Description |
|---|---|---|
| A+ | 95-100 | Exceptional SEO health |
| A | 90-94 | Excellent, minor issues only |
| B+ | 85-89 | Good, some improvements needed |
| B | 80-84 | Above average |
| C+ | 75-79 | Average, notable issues |
| C | 70-74 | Below average |
| D | 60-69 | Poor, significant issues |
| F | <60 | Critical SEO problems |

Severity weights: Critical = -15pts, High = -8pts, Medium = -3pts, Low = -1pt

## Naming

**Arachne** (Αράχνη) — In Greek mythology, Arachne was a mortal weaver so skilled that she challenged Athena to a weaving contest. She was transformed into a spider — the first web crawler. The name reflects the tool's purpose: a spider that crawls your website, examining every thread of its SEO fabric.

Part of the Greek mythology-themed DevOps toolkit alongside [Dikastis](https://github.com/christoskataxenos/dikastis) (The Judge — Cyber Defense & Security Auditor).

## License

MIT License. See [LICENSE](LICENSE) for details.
