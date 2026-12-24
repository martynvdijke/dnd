# Villum UI/UX Full Sweep — December 2026

Follow-up to [`ux-analysis-2026-11.md`](ux-analysis-2026-11.md). The November
P0 functional bugs have been fixed (see `tests/p0-regressions.spec.ts`); this
document records the **remaining** UI/UX work and the feature-level
opportunities surfaced by the audit.

## Already fixed since November 2026

- P0 functional regressions #1–#4, #6–#10, #15–#16, #18 (initiative campaign
  scoping, admin blank tabs, `#/combat` + `#/encounters` deep links, dead FABs,
  character-create validation, dice quick-roll, compendium double toolbar, PWA
  install path, campaign gate/create-select, contrast, red-as-destructive,
  characters/sessions empty states).
- P0 #11 mobile bottom tabs + More sheet (search, Rules, Homebrew, theme,
  language, Install App); P1 footer flex fix; P2 `prefers-color-scheme`; P2
  README build instructions.
- Semantic colour tokens + type/spacing tokens defined; modal
  `aria-modal`/`aria-labelledby` + focus return; shared theme toggle; sheet tab
  category filters.

## Status (2026-12-24)

Implemented in `2026-12-23-ui-ux-full-sweep` (PR #309, released 3.18.0): the P0
flow/trust items below (#1–#6), the P1 design-system items (#1–#6 plus admin
heading hierarchy), P2 touch targets (bottom tabs, Leaflet zoom), and Android
confirm-dialog parity.

Implemented in the follow-up self-hosted-assets batch: P2 self-hosted shell
assets (Bootstrap, FontAwesome, Leaflet, HTMX, SortableJS and PDF.js — no
runtime CDN dependencies remain), Shared Links copy/expiry polish, and a
dynamic README release badge. Leaflet and D3 load lazily in named chunks
(off the initial app bundle).

Implemented in the wiki-discoverability batch: Campaign Wiki is reachable from
the desktop sidebar/top nav and the mobile More sheet, `#/wiki` deep links
auto-render, wiki pages scope to the active campaign, and the wiki view uses the
design-system page header. Removed the duplicate `openChar` global registration
so character deep-link tabs and hash updates work. Still open: full route-level
code splitting, i18n finish-or-hide, API-token/logout helper dedupe, and the
feature opportunities below.

## Remaining UI/UX fixes (this sweep)

### P0 flow and trust

1. **Native browser confirms** — 64 `confirm()` call sites across 37 files still
   render native dialogs in an otherwise styled app. Replace with one
   accessible destructive-confirm dialog (title, message, Cancel default focus,
   accept/cancel resolution, Escape/backdrop cancel, focus restore).
2. **Shared Links is a modal used as navigation** — promote to a routed
   `#/shared` view in the app shell with empty state and revoke action; remove
   the blocking backdrop from the sidebar/More path.
3. **Mobile chrome gaps** — the More sheet still misses the brand, Logout and
   account context; bottom tabs and map zoom controls are below the 44px touch
   floor.
4. **Campaign switching flow** — remove Sign Out from the campaign picker, add a
   Back affordance when a campaign is already selected, and return to the
   previous view after re-picking instead of always landing in Party View.
5. **Campaign scoping holes** — one-shot form posts an empty `campaign_id` when
   opened without a campaign; timeline/calendar forms expose a raw "Campaign
   ID" number input defaulting to 1. Scope these to the active campaign.
6. **Duplicate navigation test ids** — `nav-characters`, `nav-party`,
   `nav-dice`, `nav-compendium`, `nav-recaps` exist on multiple surfaces, so
   automation can silently click hidden elements.

### P1 design system

1. **Page-header primitive** — every page title is `<h1 class="h2">` competing
   with section headings; add `.page-header` (title, subtitle, actions) and use
   it consistently. Fix the duplicate h1 on Shops.
2. **Primary button hierarchy** — `btn-primary` (122 uses) and `btn-gold`
   (61 uses) compete; `btn-outline-primary` is already a neutral secondary.
   Define one primary treatment, one secondary/ghost, one destructive; clean up
   the combat toolbar's five competing styles.
3. **Semantic token leaks** — combat tracker still uses Bootstrap variables
   (`--bs-success`, `--bs-danger`, `table-active`); battlemap uses
   `--bs-border-color`.
4. **Typography tokens** — `--text-*` scale is defined but effectively unused
   (165 ad-hoc `font-size` declarations). Adopt tokens for headings/page
   titles and exact-value duplicates.
5. **Empty states** — standardize markup (icon + title + copy + optional CTA)
   across remaining text-only views.
6. **Admin hierarchy** — admin has an h1 now but its card sections are still
   plain `<div class="card-header">` text; add heading levels and consistent
   back navigation.

### P2 polish

- Hide or finish the i18n stub (locale selector covers nav chrome only).
- Self-host the login/setup/reset/admin shell assets (currently CDN-dependent
  precisely on the page an offline/PWA user needs).
- Route-level code splitting for the view modules (d3/leaflet are now lazy-loaded).
- Deduplicate remaining helpers (API-token bootstrap, logout).
- Refresh the README version badge.

## Feature opportunities

- **First-run onboarding** — guided campaign setup / sample content and an
  Overview checklist for new users.
- **Surface the registry** — show cross-entity links/backlinks and universal
  search filters on every entity page; today the 18-type registry is invisible.
- **Retire or surface dead features** — Single Encounter and Battlemap have
  buried entry points, the TRMNL admin tab and PWA install prompt need
  discoverable placement.
- **Rich Shared Links view** — expiry, copy/email actions, link context, and
  filters in the new shared view.
- **Unified Settings surface** — theme, language, e-ink, linked accounts, API
  tokens and data export in one place.
- **Combat/Sheet UX** — guided character creation, roll history/undo, quick-add
  presets, clearer action economy guidance.
- **In-app help/changelog** — contextual help, keyboard-shortcut discoverability
  and release notes surfaced where users are.
- **Mobile parity** — consistent Overview home, account/logout access and
  offline behavior across web PWA and Android.

## Test expectations

Every item above lands with unit tests where logic is involved and Playwright
e2e coverage where the flow is user-visible (dialog cancel/accept, shared view
navigation, mobile chrome, picker back/re-pick, campaign scoping, design-system
assertions).
