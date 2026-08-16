# Secure Publishing API

A portfolio-ready Go backend for a small Markdown-backed publishing platform.

This repository contains the API, content pipeline, container configuration, and Kubernetes deployment resources. The application design includes a simple home page, article listing and detail pages, an about page, and routing between them. It deliberately does not prescribe or include the frontend source code, so the React implementation can be built however you please while consuming the documented HTTP API.

## Highlights

- Gin-based Go API with structured logging and request correlation.
- Markdown content with YAML front matter and no runtime database.
- Fail-fast content validation during application startup.
- Unprivileged backend container image.
- Helm chart using Kubernetes Gateway API routing.
- GitHub Actions workflow for publishing commit-addressed backend images.
- Non-root runtime, dropped capabilities, and a read-only filesystem.

## Architecture

```mermaid
flowchart LR
    UI[React frontend<br/>implementation of your choice] -->|JSON over /v1| G[Gateway API]
    G --> API[Go / Gin API]
    API -->|startup read| A[(articles/*.md)]
    API -->|startup read| P[(pages/*.md)]
```

The included Helm chart retains a configurable frontend deployment and service so a separately built React image can be connected later. Gateway API routes `/v1` to this backend and other paths to that frontend service.

## Repository layout

| Path | Responsibility |
| --- | --- |
| `cmd/web/` | Backend startup, HTTP server lifecycle, and graceful shutdown |
| `routes/` | Versioned application endpoints plus health and readiness endpoints |
| `internal/articles/` | Article discovery, parsing, validation, ordering, and lookup |
| `internal/pages/` | Static page loading and lookup |
| `internal/middleware/` | Request correlation middleware |
| `utils/` | Gin router, structured logging, and shared API errors |
| `articles/` | Markdown articles loaded during backend startup |
| `pages/` | Repository-managed static page content |
| `build/` | Backend container image definition |
| `deployment/helm/` | Backend and optional frontend Kubernetes resources |

## API

The backend listens on port `8080`.

| Method | Path | Purpose |
| --- | --- | --- |
| `GET` | `/healthz` | Process health check |
| `GET` | `/readyz` | Readiness check |
| `GET` | `/v1/articles` | Return article summaries, newest first |
| `GET` | `/v1/articles?limit=4` | Return a limited set of recent articles |
| `GET` | `/v1/articles/:slug` | Return one complete article |
| `GET` | `/v1/about` | Return the About-page Markdown |

Responses use JSON envelopes containing `message` and `status`, with the requested resource supplied as `articles`, `article`, or `about`.

## Build your React frontend

Build the frontend however you please using React, Next.js, Vite, Remix, or another React-based setup. The intended interface is deliberately small:

- a home page that introduces the publication and displays recent articles;
- an article page that supports both an article listing and individual article details;
- an about page populated from the `/v1/about` endpoint; and
- routing between the home, article, and about views.

The only backend integration requirement is that the frontend calls the endpoints above.

For a browser application deployed behind the included Gateway route, requests can use relative URLs such as:

```ts
const response = await fetch("/v1/articles?limit=4");
const { articles } = await response.json();
```

If the frontend is hosted on another origin, add an appropriate CORS policy to the backend and configure the frontend with the API base URL for that environment.

The Helm chart expects a separately published frontend image through these values:

```yaml
frontend:
  image:
    repository: ghcr.io/example/your-react-frontend
    tag: latest
```

## Run the backend locally

Go 1.25 or newer is required.

```bash
go run ./cmd/web
```

The API is then available at `http://localhost:8080`.

## Add content

Place articles in `articles/` using YAML front matter:

```markdown
---
slug: example-article
title: Example article
summary: A concise description used in article listings.
tags:
  - engineering
publishedAt: 2026-01-15T09:00:00Z
author: Example Author
---

Article content starts here.
```

Slugs must be non-empty and unique. Invalid front matter, duplicate slugs, or unreadable content prevents startup so content errors are caught before deployment.

## Container and deployment

Build the backend image from the repository root:

```bash
docker build -f build/Dockerfile.backend -t secure-publishing-backend .
```

The Helm values use deliberately non-production example image names and a `.example` hostname. Supply both backend and separately built frontend image references before deployment:

```bash
helm lint deployment/helm
helm template secure-publishing deployment/helm --namespace secure-publishing
```

## Public-repository note

This is a sanitized portfolio copy of an application architecture. It contains generic sample copy, placeholder infrastructure values, no production content, no organization-specific identifiers, no original brand artwork, and no frontend implementation.
