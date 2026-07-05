# cars-viewer

A Go-powered web application for browsing, filtering, and comparing car models, built on top of a Cars API.

![Representing the usage](./ViewerExample.gif)

## Overview

cars-viewer fetches data from an external Cars API and presents it through a clean, interactive interface. Browse car models with their full specifications, filter and search the catalogue, compare models side-by-side, and get personalised recommendations based on your favourites. All data fetching and processing happens server-side; the browser communicates with the Go backend via HTMX partial page swaps for a smooth, no-reload experience.

## Setup and Installation

**Prerequisites:** Go 1.18 or later.

```bash
git clone https://gitea.kood.tech/jerejuhanimeskanen/viewer.git
cd viewer
```

## Running the Server

```bash
go run .
```

By default the server listens on port `8080`. Open your browser and navigate to:

```
http://localhost:8080
```

To use a different port or point at a custom API:

```bash
go run . -port 1337
go run . -api https://custom-cars-api.example.com
```

| Flag | Default | Description |
|------|---------|-------------|
| `-port` | `8080` | Port to listen on (2–65535) |
| `-api` | *(built-in default)* | Base URL of the Cars API |

## HTTP Endpoints

| Method | Path | Description | Success code |
|--------|------|-------------|--------------|
| `GET` | `/` | Homepage with recommendations and car catalogue | `200 OK` |
| `GET` | `/models` | Full car model listing with filters | `200 OK` |
| `GET` | `/models/:id` | Detail popup fragment for a single model | `200 OK` |
| `GET` | `/manufacturers` | Manufacturer listing | `200 OK` |
| `GET` | `/categories` | Category listing | `200 OK` |
| `GET` | `/compare` | Side-by-side comparison view | `200 OK` |
| `POST` | `/favorites` | Toggle a car as a favourite (cookie-persisted) | `200 OK` |

Errors are handled gracefully: a friendly *"Oops! Something went wrong!"* page is shown on `500 Internal Server Error`, and broken image URLs fall back to a placeholder automatically.

## Features

### Core

- **Model catalogue** — browse all car models with make, engine, year, transmission, drivetrain, and horsepower drawn from the Cars API.
- **Manufacturer & category data** — dedicated views for manufacturers (name, country, founding year) and categories.
- **Detail popup** — click any car card to fetch and display full specifications (engine, horsepower, transmission, drivetrain) in a modal without a page reload.

### Advanced Filtering

Search and narrow the catalogue using any combination of:

- Free-text search across name, year, and specs
- Horsepower range slider
- Year range inputs
- Manufacturer and category checkboxes
- Transmission radio buttons
- Favourites-only toggle

All filters combine and trigger live HTMX updates with debounce, keeping the URL in sync for shareable links and browser back-button support.

### Side-by-Side Comparison

Add 2–3 cars to a comparison cart using the **Compare** button on any card. Open the comparison window to see a labelled spec sheet for each selected car. The newest model and the one with the highest horsepower are highlighted automatically.

### Personalised Recommendations

The homepage surfaces up to three models from your most-favourited manufacturer. Quick-access buttons let you browse more from that manufacturer or return to the full catalogue.

### Additional Bonuses

| Feature | Description |
|---------|-------------|
| **Cookie-based favourites** | Heart-button toggle per car, persisted in a 30-day browser cookie |
| **Cursor-based pagination** | "Load more" uses base64-encoded keyset cursors instead of offset pagination |
| **HTMX dynamic loading** | Filters, pagination, popups, and cart updates are all partial page swaps — no full reloads |
| **Async background sync** | A goroutine re-syncs the local database from the Cars API every 60 seconds; initial fetch runs concurrently with `sync.WaitGroup` |
| **CLI flags** | `-port` and `-api` flags with port validation |
| **Graceful error handling** | 500 pages with friendly messages, image fallbacks, and empty-state "No results found" views |
| **Glassmorphism UI** | Custom CSS with glass effects, CSS custom properties, Tailwind CDN, sticky header via IntersectionObserver, animated dropdowns, and a custom dual-range slider |


## Design Notes

- The Go backend is the single source of truth — all API calls, filtering, and data transformation happen server-side.
- HTMX handles partial page updates; JavaScript is kept to UI coordination only (comparison cart state, range slider, debounced input).
- Goroutines and channels power the asynchronous event system: background sync runs independently, and the initial concurrent fetch uses `sync.WaitGroup` to avoid blocking startup.
- The server uses standard HTTP methods (`GET` for data retrieval, `POST` for state-changing actions like toggling favourites) in line with REST conventions.
