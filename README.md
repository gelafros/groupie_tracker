# Groupie Tracker Visualizations

[![Go](https://img.shields.io/badge/Language-Go_1.26-00ADD8?logo=go&logoColor=white)](https://go.dev/)
[![CI](https://github.com/gelafros/groupie_tracker/actions/workflows/ci.yml/badge.svg)](https://github.com/gelafros/groupie_tracker/actions/workflows/ci.yml)
[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)

## Overview
Groupie Tracker is a Go web application that consumes a RESTful API to display rich information about musical artists, bands, members, discographies, and global concert tours. It provides a visually polished, responsive dark-mode interface designed around **Shneiderman's 8 Golden Rules of Interface Design**.

This edition focuses on **Visualizations, Live Search, Multi-Criteria Filtering, and Interactive Geolocalization** — pre-caching and indexing external API datasets on startup for instant sub-millisecond query performance.

## Shneiderman's 8 Golden Rules

| Rule | Implementation |
|------|---------------|
| **Consistency** | Unified design tokens (colors, typography, spacing) across all pages via CSS custom properties. |
| **Shortcuts** | Press `/` to focus the search bar instantly from anywhere on the page. |
| **Informative Feedback** | Live result counter, loading states, and descriptive error messages. |
| **Dialogue Closure** | Clear "Apply Filters" / "Reset" actions. Suggestions navigate directly to artist pages. |
| **Error Handling** | Styled error pages for 400, 404, 405, and 500 with clear messages and a "Go Home" button. |
| **Easy Reversal** | "Reset" clears all filters asynchronously. "← Back to Artists" on detail pages. Clickable logo returns home. |
| **Internal Locus of Control** | Users control search scope, filter ranges, member counts, and location filters freely. |
| **Reduce Memory Load** | All info visible on cards. Artist details, members, map, and timeline on one page. |

## Features
- **Premium Dark Theme:** Animated gradient background, glassmorphism effects, Inter font, and accent glow animations.
- **Artist Display:** Responsive grid of artists with hover glow effects and staggered fade-in animations.
- **Geolocalization & Mapping:**
  - Interactive Leaflet map displaying concert locations.
  - Client-side geocoding via the OpenStreetMap Nominatim API with rate-limiting and coordinate caching.
  - Progressive chronological animation showing the tour path drawing live.
  - Chronological timeline sidebar alongside the map.
- **Multi-Criteria Filtering System:**
  - Creation Date (Min/Max Year)
  - First Album Year (Min/Max Year)
  - Number of Members (Checkboxes 1–8)
  - Concert Locations (Case-insensitive substring & normalized punctuation matching)
- **Live Search & Autocomplete:** Real-time asynchronous search (`/api/search` and `/api/suggestions`) with scoped filtering (`All`, `Bands`, `Members`, `Locations`, `First Album`, `Creation Date`) and prefix-prioritized autocomplete suggestions.
- **Keyboard Shortcuts:** Press `/` to focus search.
- **Error Pages:** Custom-styled error pages with glowing animated status codes.
- **Responsive Design:** Breakpoints at `420px`, `768px`, and `1024px` ensuring usability across mobile, tablet, and desktop viewports.

## Project Structure
```text
groupie_tracker/
├── cmd/
│   └── main.go               # Application entry point
├── internal/
│   ├── apifetch.go           # HTTP client with timeout & status validation for API endpoints
│   ├── filters.go            # Query parameter extraction & normalization
│   ├── handlers.go           # HTTP route & JSON API handlers with buffered template rendering
│   ├── handlers_test.go      # Unit & HTTP handler test suite
│   ├── models.go             # Data structures for API responses, cache & view models
│   └── server.go             # Startup data pre-processing, route registration & server config
├── static/
│   ├── css/style.css         # Design tokens, animations & responsive styles
│   └── javascript/
│       ├── js.js             # Live search, debounced filtering & autocomplete UI
│       └── map.js            # Leaflet map initialization & chronological tour geocoding
├── templates/
│   ├── artist.html           # Individual artist profile, map & timeline view
│   ├── error.html            # Custom HTTP error page template
│   └── index.html            # Main dashboard with search, filters & artist grid
└── go.mod                    # Go module definition
```

## Prerequisites
- **Go** (version 1.18 or higher; tested with Go 1.26)
- Active internet connection (on startup to fetch the Groupie Trackers API dataset, and in the browser for Leaflet/Nominatim map tiles)

## Getting Started

1. Clone this repository and navigate to the project root:
   ```bash
   cd groupie_tracker
   ```
2. Run the application:
   ```bash
   go run ./cmd/main.go
   ```
   Or build a binary first:
   ```bash
   go build -o groupie-tracker ./cmd/main.go
   ./groupie-tracker
   ```
3. Open `http://localhost:8080` in your browser.

## Running Tests
```bash
go test ./internal/ -v
```
Runs the test suite covering filter parsing, route handlers, method validation, live search API, autocomplete suggestions API, and error rendering.

## License
Released under the [MIT License](LICENSE).

