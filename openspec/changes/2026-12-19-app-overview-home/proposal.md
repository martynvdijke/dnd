## Why

The Android app opens directly into a character sheet and has no single place
that answers "where is the campaign and how is my character?". The campaign
information lives in the Campaign Hub (behind the campaign list) and the
character summary lives inside the sheet, and neither the selected campaign nor
the selected character survives an app restart. The web app also has a full
Campaign Overview view that no button in the UI reaches, and its character rows
are not actionable.

Continuing the campaign hub work (#293/#294) with a shared campaign/character
overview surface closes that gap in the app and makes the web overview
reachable.

## What Changes

- **Android Overview home** — a new `/overview` destination becomes the signed-in
  landing screen. It shows:
  - the selected campaign's at-a-glance state (name, party, role, stats, current
    location, recent history) from `GET /api/campaigns/:id/hub`;
  - the selected character's summary (name, race/class/level, HP, AC, current
    campaign) from `/api/characters`;
  - campaign and character pickers plus links to the Campaign Hub and Character
    Sheet.
- **Persisted selections** — the selected campaign id and selected character id
  persist across app restarts. They seed the Overview, the character sheet's
  initial character, and the default campaign on the Combat, Map and DM tools
  screens when the saved id still exists.
- **Web Campaign Overview reachability** — add an Overview action to the web
  party campaign card that opens the existing `campaignOverview` view, and make
  the character rows in that view open the character sheet.
- No new backend endpoints; the work reuses the existing hub/character APIs.

## Capabilities

### New Capabilities
- `mobile-overview-home`: signed-in Overview landing screen, campaign/character
  summaries, pickers, and persisted selection defaults.

### Modified Capabilities
- `campaign-overview`: the campaign overview view is reachable from the party
  view and its character rows open the character sheet.

## Impact

- **Code**: `mobile/lib/**` (new overview screen, selection store/provider,
  router/bottom nav, tests), `ts/party.ts`, `ts/app.ts`/`handlers/templates/campaign_overview.html`,
  `tests/**`, and OpenSpec specs.
- **APIs**: none. Existing `/api/campaigns`, `/api/campaigns/:id/hub`,
  `/api/characters`, and character detail endpoints are reused.
- **Tests/CI**: `flutter analyze` + `flutter test`, `npm run typecheck`,
  `vitest`, and targeted Playwright coverage; full CI via pre-push.
