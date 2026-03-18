# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/).

## [3.0.0] - 2026-03-18

### Added
- **Markdown Editor** — react-markdown + remark-gfm with live preview toggle
- **CMS Publish Flow** — Full state machine: Draft → Pending Review → Published → Archived
- **Cron Scheduler** — robfig/cron/v3 for arbitrary cron expression parsing
- **SSE Real-time Notifications** — Server-Sent Events with live header badge
- **Visual Code Generator** — Select table → Configure → Preview → Write to project
- **CSV Import/Export** — Upload component for user CSV import, CSV export for users/tickets
- **Dashboard Stats** — Real-time statistics from all modules (8 metrics)
- **Dark Theme Toggle** — One-click with localStorage persistence
- **i18n** — Chinese/English locale switching with zustand store
- **Operation Auto-logging** — Gin middleware for POST/PUT/DELETE operations
- **Multi-tenant Isolation** — GORM global scope with tenant_id filtering
- **Notification Templates** — Go text/template engine with 7 built-in templates
- **Avatar Upload** — Profile page Upload component with camera icon overlay
- **Docker Deployment** — Multi-stage Dockerfile + docker-compose.yml
- **Workflow Engine** — Multi-step approval with role matching
- **Ticket System** — Full CRUD with comments and summary dashboard
- **SSE Auth** — JWT middleware query parameter fallback for EventSource

### Removed
- Organization module
- Tenant management module (replaced by GORM scope)
- Data Center module
- Payment module

### Changed
- Dashboard now shows real statistics from API instead of hardcoded values
- CMS article editor upgraded from TextArea to Markdown editor
- Scheduler upgraded from fixed interval mapping to robfig/cron/v3
- JWT middleware now supports both header and query parameter token extraction
- Version bumped to v3.0

## [2.0.0] - 2026-03-08

### Added
- Initial ArcoDesign React frontend
- Go + Gin + GORM backend
- Casbin RBAC permission system
- Dynamic menu-driven routing
- System modules (User, Role, Menu, Department, Dict, Monitor, Log, API)
- CMS module (Articles, Categories, Tags)
