# Villum — TTRPG Campaign & Character Manager

<p align="center">
  <img src="https://img.shields.io/badge/Go-1.26-00ADD8?style=flat&logo=go" alt="Go">
  <img src="https://img.shields.io/badge/Gin-1.12-00ADD8?style=flat&logo=go" alt="Gin">
  <img src="https://img.shields.io/badge/SQLite3_FTS5-003B57?style=flat&logo=sqlite" alt="SQLite FTS5">
  <img src="https://img.shields.io/github/v/release/martynvdijke/dnd?style=flat&label=version&color=blue" alt="Version">
  <img src="https://img.shields.io/badge/docker-ready-2496ED?style=flat&logo=docker" alt="Docker">
</p>

A full-stack web application for Dungeons & Dragons and TTRPG campaign management. Features comprehensive character management, campaign tracking, combat tools, world-building, and AI-assisted content generation.

## Features

### Character Management
- **Full Character CRUD** — Create and manage characters with all D&D 5e stats (abilities, skills, HP, AC, speed, hit dice)
- **Multi-Class Support** — Characters can have multiple classes with individual levels
- **Spellcasting** — Full spell slot tracking, spell preparation, and known spells management
- **Inventory** — Equipment, weapons, armor, and item management with currency tracking
- **Features & Traits** — Class features, racial traits, and feats with descriptions
- **Proficiencies** — Armor, weapon, tool, skill, and saving throw proficiencies
- **HP Auto-Calc** — Automatic HP calculation based on class, level, and CON modifier
- **Rest System** — Short and long rest with resource recovery
- **Level Up** — Level advancement with automatic HP and feature progression
- **Exhaustion Tracking** — Track and update exhaustion levels
- **Conditions/Ailments** — Condition management with tick system for duration tracking
- **Concentration Checks** — Automatic concentration save handling
- **Character Resources** — Class-specific resources (ki points, rage, etc.) with rest recovery
- **Character Export/Import** — Export characters as JSON, import from JSON
- **Character Comparison** — Side-by-side comparison of multiple characters
- **Character Graph** — Visual relationship graph for characters

### Campaign Management
- **Campaign CRUD** — Create and manage multiple campaigns
- **Campaign Members** — Add/remove members with role-based permissions (DM, player)
- **Campaign Dashboard** — Overview of campaign status, members, and recent activity
- **Campaign Wiki** — Editable wiki pages per campaign
- **Campaign Maps** — Upload maps with fog of war, pins, and active map setting
- **Campaign Recaps** — Write and AI-generate session recaps with email sending
- **Campaign NPCs** — Link NPCs to campaigns with custom relationships
- **Party Inventory** — Shared campaign item tracking
- **Factions & Reputation** — Track factions, reputation scores, and relationships
- **Campaign One-Shots** — Link one-shot adventures to campaigns with reordering
- **Campaign Graph** — Relationship mapping for campaign entities

### Combat & Encounters
- **Combat Tracker** — Initiative order, turn management, HP tracking, status effects
- **Encounter Builder** — Build encounters with monsters from compendium/library
- **Encounter XP Calculation** — Auto-calculate XP difficulty thresholds
- **Combat Log** — Detailed combat event logging with stats
- **Monster Library** — Custom monster entries with full stat blocks

### World-Building
- **Locations** — CRUD for locations with character and NPC associations
- **NPCs** — Full NPC management with interaction logging
- **Quests** — Quest tracking with status updates
- **Journal** — Character journal entries for session notes
- **Timeline** — Campaign timeline events
- **Conditions Library** — Manage custom conditions and ailments
- **Companions** — Animal companions, familiars, and mounts
- **Feats** — Custom feat creation and management
- **Downtime Activities** — Track character downtime with day advancement

### One-Shot Adventure Builder
- **Full Adventure CRUD** — Create one-shot adventures with acts and scenes
- **Scene Management** — Scene durations, dialog ordering, and reordering
- **Pacing System** — Start/pause/resume pacing sessions, track time per scene
- **Clue/Mystery Tracker** — Create clues with dependencies, NPC/location links, reveal/hide
- **Prep Checklist** — Track preparation tasks per adventure
- **DM Screen** — Quick reference for adventure details during sessions
- **DM Notes** — Private notes per adventure
- **Linked Entities** — Link NPCs, locations, encounters, characters, items, monsters, shops per adventure
- **NPC-Item Links** — Track which NPCs carry which items
- **Act-Level Monsters** — Assign monsters to acts and scenes

### Shops & Economy
- **Shop Management** — Create shops with item listings and pricing
- **Buy/Sell System** — Characters can buy from and sell to shops
- **Transaction Log** — Complete purchase/sale history

### Random Generators
- NPC generation
- Name generation
- Encounter generation
- Loot generation
- Random character generation
- Adventure hook generation
- Dungeon dressing
- Tavern generation
- Urban and road encounters
- Weather generation

### AI Integration
- **Text Generation** — AI-powered content generation for recaps, descriptions, etc.
- **Image Generation** — AI image generation for characters, locations, etc.
- **AI Endpoint Management** — Configure multiple AI providers with API keys
- **Campaign Recap Generation** — AI-generated session recaps from notes

### Dice Rolling
- **Full Dice Engine** — Roll any dice notation (3d6, 2d20+5, etc.)
- **Check Rolls** — Ability checks with automatic success/failure
- **Roll History** — View past dice roll results
- **Initiative Rolling** — Automatic initiative for combat

### Compendium System
- **Dynamic Schemas** — Define custom compendium types with flexible field schemas
- **Compendium Entries** — Full CRUD with FTS5 full-text search
- **Bulk Operations** — Batch delete, batch update compendium entries
- **Import/Export** — CSV/JSON import with field mapping, auto field type detection, export to JSON
- **Import Logs** — Track import history with rollback support
- **D&D 5e API Fallback** — Fetch equipment, spells, races, classes, monsters, features, magic items
- **Preloaded Compendium** — JSON seed data in `data/` directory
- **Compendium Schemas** — Built-in schemas for Races, Classes, Spells, Equipment, Monsters, Feats, Backgrounds

### Admin Panel
- **User Management** — Create, edit, delete users with password reset
- **Email Settings** — SMTP configuration, test emails, campaign highlight emails
- **AI Endpoint Management** — Full CRUD for AI provider endpoints with testing
- **OTel Settings** — OpenTelemetry configuration
- **Umami Analytics** — Analytics settings
- **Application Logs** — Central log viewer with level controls
- **Shop Management** — Global shop and shop item management
- **Compendium Schema Management** — Define schemas, manage entries, bulk operations

### Observability
- **OpenTelemetry Tracing** — Request-level tracing to OTLP backends
- **Prometheus Metrics** — `/metrics/prometheus` endpoint
- **Structured Logging** — slog-based logging with OTel log export
- **Health Check** — `/healthz` endpoint

### Additional Features
- **Media Uploads** — Image upload with cropping support, upload links
- **Share Links** — Create shareable links for characters and entities
- **WebSocket** — Real-time updates for collaborative sessions
- **Backup System** — Configurable automated backups with scheduler
- **Pregenerated Characters** — Create and manage pregens with party balance checker
- **Level-Up Planner** — Plan future levels with suggestions
- **Character Print View** — Print-optimized character sheet view
- **Homebrew Content Manager** — Create, edit, and delete custom homebrew races, classes, spells, feats, backgrounds, equipment, and monsters directly from the web app; homebrew entries are isolated from SRD content
- **Session Plans** — Plan upcoming sessions with agenda and notes
- **Quick Reference** — Searchable in-app rules reference (conditions, actions, damage types, skills, cover, vision/light, travel, resting, ability checks, combat options)
- **Party View** — See all party members' status at a glance

## Quick Start

### Docker (Recommended)

```bash
docker compose up -d
```

Open **[http://localhost:6280](http://localhost:6280)** in your browser.

To update an existing deployment:

```bash
docker compose pull && docker compose up -d
```

> `docker compose up -d` on its own does **not** fetch a newer release — without
> an explicit `pull` it reuses the image already on the host. Verify the running
> build at **[http://localhost:6280/healthz](http://localhost:6280/healthz)**
> (the `version` field), or send `/status` to the Telegram bot.

### Manual Setup

```bash
# Install dependencies and build frontend assets
go mod download
npm ci && npm run build:vite

# Build with FTS5 support (modernc SQLite driver, no CGO required)
go build -tags sqlite_fts5 -o villum-server .

# Run
./villum-server
```

## Configuration

| Variable | Default | Description |
|----------|---------|-------------|
| `PORT` | `6270` | HTTP listen port |
| `DB_PATH` | `villum.db` | SQLite database path |
| `MEDIA_PATH` | `{DB_DIR}/media` | Media upload directory |
| `DOCKER` | `false` | Docker-specific paths (auto in Dockerfile) |
| `OIDC_ENABLED` | `true` | Enable OIDC SSO login via Authelia (set `false` to disable) |
| `OIDC_ISSUER_URL` | — | OIDC issuer, e.g. `https://authelia.vandijke.xyz` |
| `OIDC_CLIENT_ID` | — | OIDC client id (Authelia client, e.g. `dnd`) |
| `OIDC_CLIENT_SECRET_FILE` | — | Path to file holding the client secret (preferred) |
| `OIDC_CLIENT_SECRET` | — | Client secret (dev only; prefer the `_FILE` variant) |
| `OIDC_REDIRECT_URL` | — | Must match Authelia registration, e.g. `https://dnd.vandijke.xyz/api/auth/oidc/callback` |
| `OIDC_SCOPES` | `openid email profile groups` | Requested scopes |
| `OIDC_LOGOUT_URL` | `{issuer}/logout` | IdP logout override |
| `ALLOW_PASSWORD_FALLBACK` | `false` | Break-glass: re-enable password login for recovery (`true`/`1` only) |
| `MCP_TOKEN` | — | Shared bearer secret for the personal MCP server at `POST /api/mcp`; unset disables the endpoint |
| `MCP_USER_ID` | oldest admin/owner | User id whose data the MCP tools are scoped to |
| `MCP_WRITES` | — (disabled) | Opt-in for mutating MCP tools (`1`, `true`, `yes`, `enabled`, case-insensitive). When unset/false, read-only tools remain available and every mutating tool is hidden from `tools/list` and rejected |

### OIDC SSO (Authelia)

Enabled by default once the `OIDC_*` vars above are set — the login page shows
"Login with Authelia" only when the config is complete, and it is the only option:
password login is retired, so `POST /api/login` answers `403` and password sessions
created before the cutover stop authenticating. Register the client in Authelia
(`client_id` dnd, redirect `https://dnd.vandijke.xyz/api/auth/oidc/callback`, scopes
`openid email profile groups`, PKCE S256, explicit consent, `one_factor`), bypass
NPM forward-auth for the host (it breaks the OIDC callback), then set the vars
above. Users link by verified email on first SSO login; the `admins` group grants
admin.

Recovery: set `ALLOW_PASSWORD_FALLBACK=true` and restart — password login and the
password form return without a code change, which is the way back in if Authelia or
its configuration breaks. A deployment with no admin yet must bootstrap with that
flag set, because the first-run admin has no email for OIDC to link. To drop SSO
entirely as well, add `OIDC_ENABLED=false`. Full procedure:
[docs/oidc-rollout.md](docs/oidc-rollout.md).

## Project Structure

```
dnd/
├── main.go                    # Application entry point & route setup
├── main_test.go               # Tests
├── handlers/                  # HTTP handlers organized by domain
│   ├── auth.go                # Authentication
│   ├── characters.go          # Character CRUD
│   ├── spells.go              # Spell management
│   ├── combat.go              # Combat tracker
│   ├── campaigns.go           # Campaign management
│   ├── compendium.go          # Compendium & API fallback
│   ├── npcs.go                # NPC management
│   ├── locations.go           # Location management
│   ├── shops.go               # Shop & economy
│   ├── dice.go                # Dice rolling
│   ├── generators.go          # Random generators
│   ├── ai.go                  # AI integration
│   ├── backup.go              # Backup system
│   └── ...                    # Many more handler files
├── db/                        # Database initialization & queries
├── models/                    # Data structures
├── middleware/                 # Auth, CSRF, security, logging
├── dice/                      # Dice engine
├── crypto/                    # Crypto utilities
├── static/                    # Frontend assets (embedded via EmbedFS)
├── ts/                        # TypeScript source
├── data/                      # Compendium seed data (JSON)
├── scripts/                   # Utility scripts
├── Dockerfile                 # Multi-stage Docker build (Node + Go + Alpine)
├── docker-compose.yml         # Docker Compose configuration
└── go.mod / go.sum            # Go module dependencies
```

## Compendium JSON Seed Data

The `data/` directory contains JSON files that seed the compendium database. To customize for any TTRPG system:

1. Edit the JSON files in `data/` to match your system
2. Each entry supports `system` (e.g., "dnd5e", "pf2e", "generic") and `source` fields
3. Restart the app on a fresh database, or add a `.force` file in `data/` to force reload

### D&D 5e API Fallback

The app can fetch compendium data from the [D&D 5e API](https://www.dnd5eapi.co) as a fallback:
- `GET /api/compendium/api/:category?q=searchterm`
- Supports: equipment, spells, races, classes, monsters, features, magic-items

## TRMNL e-ink Display Plugin

[TRMNL](https://usetrmnl.com) is a dedicated e-ink display that polls JSON endpoints and renders Liquid templates on-device — no browser needed. Villum ships a plugin (in `trmnl/`) that shows character stats, campaign progress, or the full party roster at a glance.

### Endpoints

All endpoints are **read-only** and **public** — no token or session is required to poll them:

- `GET /api/trmnl/character-stats?character_id=<id>` — character name, race, class, level, XP, HP, AC, initiative, and the six ability scores with modifiers
- `GET /api/trmnl/campaign-stats?character_id=<id>` — session count, total XP/gold earned, quest and rest breakdowns, top NPCs, and dice roll summary
- `GET /api/trmnl/characters` — the full party roster: every character's name, race, class, subclass, level, XP, HP, AC, initiative, ability scores, and character type, ordered by name

Responses are `404` for unknown `character_id`. Because these endpoints are public, they expose the configured read data by design — do not put sensitive information in character names or stats if you expose your instance publicly.

### API tokens for writes

All mutating API routes (character, campaign, wiki, upload, companion, link, timeline, condition, transfer, and every other create/update/delete) require both a signed-in user session **and** a bearer API token. Tokens are user-scoped and managed from the app's **Settings** page (or the admin panel):

- **Create** a token to receive a one-time secret (`vlt_...`). Only the SHA-256 hash is stored; the secret is never shown again.
- **List** tokens to see metadata (name, prefix, created/expires/last-used, status) — never the secret.
- **Revoke** a token to invalidate it immediately.
- **Rotate** a token to issue a new secret while keeping its metadata.

Send the token on mutating requests as `Authorization: Bearer <secret>`. GET requests (including the public TRMNL reads) do not require a token.

### Installing the plugin

1. In the TRMNL web app, create a new plugin and upload the files from `trmnl/src/` (all four layouts: `full`, `half_horizontal`, `half_vertical`, `quadrant`) and `settings.yml`
2. Set the custom fields:
   - `url` — your Villum instance base URL (e.g., `https://dnd.example.com`)
   - `character_id` — the character to display (not used in `roster` mode)
   - `display_mode` — `character` for character stats, `campaign` for campaign progress, or `roster` for the full party list
3. The plugin polls daily by default (`refresh_interval: 1440` minutes); adjust in `settings.yml` if needed

### Plugin releases

The plugin lives in `trmnl/` as a [trmnlp](https://github.com/usetrmnl/trmnlp) project (`trmnl/src/` + `trmnl/.trmnlp.yml`). It is linted on every PR (`trmnlp lint` in the `trml` CI job) and published to TRMNL on release (`trmnlp push --force`).

To publish, set the `TRMNL_API_KEY` GitHub secret (stored as `TRML_TOKEN` in the release workflow — the same secret name used by the other Martyn van Dijke TRMNL plugins). Without it, the `trml` release job fails loudly, so set it before the next release.

## MCP Server

Villum exposes a personal [Model Context Protocol](https://modelcontextprotocol.io/)
server over Streamable HTTP at `POST /api/mcp`. It exposes read tools and, when
`MCP_WRITES` is enabled, full create/update/delete/action write parity for the
primary user's campaigns, characters, world and DM content, scoped to the
primary user and campaigns/characters they own or play in. It speaks JSON-RPC
2.0 with stdlib-only Go code (no MCP SDK) and supports MCP protocol revisions
`2024-11-05`, `2025-03-26`, `2025-06-18` and `2025-11-25` (default/latest).

### Authentication and scope

- Set `MCP_TOKEN` to a long random secret and send it as
  `Authorization: Bearer <MCP_TOKEN>` on every request. When `MCP_TOKEN` is
  unset the endpoint rejects everything with `401`; a missing or wrong token
  returns HTTP `401` with a JSON-RPC error (`-32001`, `unauthorized`) and
  `WWW-Authenticate: Bearer`.
- Every tool is scoped to one primary user: `MCP_USER_ID` if set, otherwise the
  oldest admin/owner account in the database (falling back to the oldest user).
  Set `MCP_USER_ID` to pin the server to a specific player or DM account.
- The endpoint never returns API tokens, passwords or other credentials.
- **Write gate**: all mutating tools (existing create tools and new update,
  delete and action tools) require `MCP_WRITES` (`1`, `true`, `yes` or `enabled`,
  case-insensitive). When disabled they are omitted from `tools/list` and calls
  return a clear tool error; read-only tools stay available.
- **Authorization**: reads stay scoped to the primary user's content and
  campaigns they own or play in. Mutations enforce the same policy as the web
  UI: personal content requires ownership (or admin); campaign content requires
  membership; DM-only operations (campaign maps/pins, campaign NPC links, shops
  attached to a campaign, one-shot adventures attached to a campaign, session
  plans, recaps, knowledge, wiki DM-only pages, campaign ambience/monster
  roster, battlemap tokens) require the campaign DM or admin. Character edits
  follow `canEditCharacter`: admin, character owner, or a DM of a campaign the
  character belongs to (linked or player). DM-only notes, knowledge and wiki
  pages are hidden from non-DM members.
- **Validation**: tool arguments reject unknown fields and wrong types, enforce
  enums/ranges/positive ids, require valid JSON for JSON columns, and verify
  referenced entities exist and are owned/visible (linked quest NPC/location
  ids, session-plan NPC ids, timeline/map-pin linked entities, compendium refs,
  uploads, campaign characters).
- **Side effects**: writes reuse the existing notification/broadcast flows
  (character/party/combat WebSocket updates, recap publish notifications and
  Telegram delivery with media, AC recomputation) and return the same fields as
  the web/REST handlers, including `get_character` currency/proficiencies/
  spellcasting, combat action-economy flags and recap `ai_used`.
- Admin/site-global operations (user admin, compendium/homebrew admin, backups,
  settings/secrets, account deletion, import-all) are intentionally not exposed
  over MCP.

Available tools:

| Tool | Description |
|---|---|
| `list_characters` | The primary user's characters (race, class, level, HP, AC, campaigns); optional `q`, `limit` |
| `get_character` | One character in detail: ability scores, HP, backstory/personality, inventory, spells, features, classes, campaigns; by `id` or `name` |
| `list_campaigns` | Campaigns the primary user owns or plays in, with role, member and character counts; optional `q`, `limit` |
| `get_campaign` | One campaign with members (username, display name, role) and attached characters; by `id` or `name` |
| `list_oneshot_adventures` | The primary user's one-shot adventures; optional `campaign_id`, `limit` |
| `list_encounters` | Saved encounter templates with difficulty, XP budget and monster count; optional `campaign_id`, `limit` |
| `list_combat_encounters` | Combat tracker entries for the user's campaigns and characters (initiative, HP, AC, turn order, active flag); optional `campaign_id`, `active_only`, `limit` |
| `search_compendium` | Search the shared compendium (spells, equipment, monsters, races, classes, feats, backgrounds); required `q`, optional `type`, `class`, `level`, `school`, `cr`, `category`, `monster_type`, `limit` |
| `list_campaign_quests` | Shared campaign quests for campaigns the user owns or plays in (name, status, objectives, rewards, due date, linked IDs); optional `campaign_id`, `campaign`, `status`, `limit` |
| `create_campaign_quest` | Add a shared campaign quest; required `name`, campaign by `campaign_id` or `campaign`, optional `description`, `status` (default `open`), `notes`, `objectives`, `rewards`, `due_date`, `linked_npc_ids`, `linked_location_ids` |
| `list_campaign_todos` | Shared campaign todos for campaigns the user owns or plays in (title, notes, done state, due date, sort order); optional `campaign_id`, `campaign`, `is_done`, `limit` |
| `create_campaign_todo` | Add a shared campaign todo; required `title`, campaign by `campaign_id` or `campaign`, optional `notes`, `due_date` (`YYYY-MM-DD`), `sort_order` |
| `list_campaign_locations` | Campaign locations and travel states (location name/type/description, relationship, notes, coordinates, `visited_at`); optional `campaign_id`, `campaign`, `relationship`, `limit` |
| `create_campaign_location` | Add a location to a campaign by existing `location_id` or `name` (reused or created for the user); optional `type`, `description`, `parent_id`, `latitude`, `longitude`, `relationship` (default `visited`), `notes` |
| `create_campaign` | Create a campaign owned by the primary user; `name`, optional `party_name`, `description` |
| `list_session_plans`, `create_session_plan` | Campaign session plans; campaign by `campaign_id`/`campaign` |
| `list_party_items`, `create_party_item` | Campaign party inventory items (`name`, `quantity`, `notes`) |
| `list_timeline_events`, `create_timeline_event` | Timeline events; optional campaign/character filters |
| `list_campaign_maps`, `create_campaign_map` | Campaign maps (`name`, image/data fields) |
| `list_map_pins`, `create_map_pin` | Pins on a campaign map (`map_id`, label/position fields) |
| `list_campaign_notes`, `create_campaign_note` | Campaign notes (title, content, visibility, linked entities) |
| `list_wiki_pages`, `create_wiki_page` | Campaign wiki pages (title, content, tags, visibility) |
| `list_campaign_npcs`, `create_campaign_npc` | Campaign NPCs; create-and-link a new NPC or link an existing owned NPC by `npc_id` |
| `list_campaign_knowledge`, `create_campaign_knowledge` | Campaign knowledge entries (title, content, status, shared flag) |
| `list_campaign_recaps`, `create_campaign_recap` | Campaign session recaps (title, content; word count computed) |
| `list_character_inventory`, `create_inventory_item` | A character's inventory items (`name`, quantity, category, equipped, description) |
| `list_character_spells`, `create_character_spell` | A character's spells (`name`, level 0–9, school, prepared, description) |
| `list_character_features`, `create_character_feature` | A character's features (`name`, source, description, level) |
| `list_character_quests`, `create_character_quest` | Character quests (`name`, description, status, progress) |
| `list_character_sessions`, `create_character_session` | Character session log entries (date, title, notes, XP) |
| `list_character_journal`, `create_journal_entry` | Character journal entries (`title`, content, date/category) |
| `list_character_notes`, `create_character_note` | Character notes (`character_id`, title, content, visibility, category) |
| `list_character_resources`, `create_character_resource` | Character resources (`name`, current, max, rest recovery) |
| `list_character_downtime`, `create_downtime_activity` | Character downtime activities (`activity_type`, `name`, days, cost, reward) |
| `create_character` | Create a player character (mirrors the REST create: name, race, class, level, ability scores, HP, AC, etc.) |
| `list_locations`, `create_location` | The primary user's personal locations (name, type, description, parent, coordinates) |
| `list_npcs`, `create_npc` | The primary user's personal NPCs |
| `create_encounter`, `add_encounter_monster` | Create a saved encounter template, and add a monster (compendium prefill) to an owned encounter |
| `create_oneshot_adventure` | Create a one-shot adventure (title, premise, hook, template, difficulty, optional `campaign_id`) |
| `create_combat_entry` | Add a combat tracker entry (name, type, HP, AC, initiative, optional `campaign_id`/`character_id`) |
| `list_shops`, `create_shop`, `create_shop_item` | Shops and their inventory items |
| `list_conditions`, `create_condition` | A character's conditions (`character_id`, name, type, source, duration) |
| `list_feats`, `create_feat` | A character's feats (`character_id`, name, description, prerequisites, source, level) |
| `list_companions`, `create_companion` | Companions (name, type, HP, AC, notes) |
| `list_crafting_recipes`, `create_crafting_recipe` | Crafting recipes (name, category, materials, output) |
| `list_combat_log`, `create_combat_log_entry` | Combat log entries (campaign/character, round, description) |
| `update_*`, `delete_*` | Update/delete tools for owned/editable records: characters; character inventory, spells, features, quests, sessions, journal, notes, resources, downtime, crafting, classes, proficiencies, location/NPC links, conditions, feats, companions, level plans; campaign quests, todos, locations, notes, wiki pages, NPC links, knowledge, recaps, session plans, party items, timeline events, maps, pins, battlemap tokens; personal locations/NPCs; encounters and monsters; one-shot adventures, acts, scenes, dialogs, clues, checklist items, DM notes, items and PC links; shops and shop items; crafting recipes; combat entries |
| `update_character`, `delete_character`, `update_character_dm_notes`, `update_character_xp`, `update_character_currency`, `update_character_spellcasting`, `update_character_hp`, `update_character_exhaustion` | Character sheet maintenance (partial updates; `dm_notes` requires admin/campaign DM) |
| `rest_character`, `death_save_character`, `level_up_character`, `recover_character_resources`, `advance_downtime`, `batch_prepare_spells`, `save_character_level_plan` | Character actions (rest recovery/logging, death saves, level-up, resource recovery, downtime day, batch spell prep, level plan) |
| `link_character_compendium` / `unlink_character_compendium`, `link_character_location`, `link_character_npc`, `log_npc_interaction` | Character links and NPC interaction logging |
| `create_character_class`, `create_character_proficiency`, `create_character_crafting`, `list_character_crafting` | Character class/proficiency/crafting management |
| `tick_conditions`, `get_condition_types`, `get_condition_summary` | Condition helpers alongside `list_conditions`/`create_condition`/`update_condition`/`delete_condition` |
| `update_campaign`, `delete_campaign`, `add_campaign_member`, `set_campaign_member_role`, `remove_campaign_member`, `add_campaign_character`, `remove_campaign_character` | Campaign administration (owner/admin for members; DM for roster) |
| `create_campaign_invitation`, `revoke_campaign_invitation`, `reorder_campaign_oneshots`, `set_campaign_ambience`, `set_campaign_push_mute` | Campaign invitations, one-shot ordering, live ambience and push mute |
| `update_campaign_quest` / `delete_campaign_quest`, `update_campaign_todo` / `delete_campaign_todo`, `update_campaign_location` / `delete_campaign_location`, `update_wiki_page` / `delete_wiki_page`, `update_campaign_npc` / `delete_campaign_npc` | Campaign content CRUD with DM/visibility policy and linked-entity validation |
| `update_campaign_knowledge` / `delete_campaign_knowledge`, `add_knowledge_known_by`, `remove_knowledge_known_by`, `reveal_knowledge` | Knowledge lifecycle (DM) |
| `get_campaign_recap`, `update_campaign_recap`, `delete_campaign_recap`, `mark_campaign_recap_sent` | Recap CRUD and publish/broadcast/Telegram delivery with optional media |
| `update_session_plan` / `delete_session_plan`, `set_session_plan_rsvp`, `set_session_plan_attendance` | Session plan CRUD, RSVP and attendance |
| `update_party_item` / `delete_party_item`, `claim_party_item` | Party inventory management and atomic claim into a campaign character's inventory |
| `update_timeline_event` / `delete_timeline_event`, `update_campaign_map` / `delete_campaign_map`, `activate_campaign_map`, `update_map_fog`, `update_map_walls`, `update_map_pin` / `delete_map_pin`, `update_battlemap_token` / `delete_battlemap_token` | Timeline and map/battlemap management (DM for maps/pins/tokens) |
| `add_campaign_monster_roster`, `remove_campaign_monster_roster` | Campaign monster roster (HTMX parity) |
| `get_encounter`, `update_encounter`, `delete_encounter`, `list_encounter_monsters`, `update_encounter_monster`, `delete_encounter_monster` | Encounter CRUD and monster management |
| `get_oneshot_adventure`, `update_oneshot_adventure`, `delete_oneshot_adventure`, `create_/update_/delete_oneshot_act`, `create_/update_/delete_oneshot_scene`, `create_/update_/delete_scene_dialog`, `create_/update_/delete_clue`, `reveal_clue`, `hide_clue`, `create_/update_/toggle_/delete_prep_checklist_item`, `create_/update_/delete_dm_note`, `create_/update_/delete_oneshot_item`, `link_/unlink_oneshot_character` | One-shot adventure tree and subresources |
| `list_shop_items`, `update_shop`, `delete_shop`, `update_shop_item`, `delete_shop_item`, `unlink_shop_item`, `buy_shop_item`, `sell_shop_item`, `list_shop_transactions` | Shop CRUD, compendium unlink, buying/selling with currency, inventory and transaction side effects |
| `update_combat_entry`, `delete_combat_entry`, `roll_combat_initiative`, `clear_combat`, `next_turn_combat`, `get_current_turn`, `combat_attack`, `update_combat_economy`, `get_combat_log_stats` | Combat tracker actions with broadcasts, attack resolution, economy enforcement and combat log stats |

List tools return at most 100 items by default and accept `limit` up to 500.
Transport rules: `POST` only (`405` + `Allow: POST` otherwise), 4 MiB body cap
(`413`), JSON-RPC batches rejected (`400`), notifications answered with `202`
and an empty body.

Example OpenCode remote MCP configuration:

```json
{
  "mcp": {
    "servers": {
      "dnd": {
        "type": "remote",
        "url": "https://dnd.example.com/api/mcp",
        "headers": {
          "Authorization": "Bearer {file:/root/.config/opencode/secrets/dnd_token}"
        },
        "oauth": false,
        "disabled": false,
        "codemode": false
      }
    }
  }
}
```

Store the `MCP_TOKEN` value in the referenced secret file and keep that file
readable only by its owner (`chmod 600`).

## Mobile companion (Android)

A Flutter Android companion lives in [`mobile/`](mobile/) and talks to the same `/api/*` and `/api/ws` endpoints:

- OIDC sign-in via in-app WebView (with break-glass password fallback) and secure token storage
- Character sheet with stats, combat tracking, HP/rests/death saves, spell slots, inventory, and features
- Combat tracker/attack roller, campaign battlemap tokens, compendium search with full detail views
- DM tools (DM screen, generators, AI draft assistant), e-ink ink capture, push notifications
- Dice roller and Rules & Quick Reference, plus account/logout/server settings

```bash
cd mobile
flutter pub get
flutter test
flutter build apk --release
```

## License

MIT
