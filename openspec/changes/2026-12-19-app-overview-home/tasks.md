## 1. Selection persistence

- [x] 1.1 Add `SelectionStore` (+ secure and in-memory implementations) and a
  selection controller/provider that persists and resolves campaign/character
  ids.
- [x] 1.2 Clear the stored selection on logout and ignore stale ids that are no
  longer present in the loaded lists.
- [x] 1.3 Unit-test read/write/clear, fallback selection and stale-id handling.

## 2. Android Overview home

- [x] 2.1 Build the Overview screen with the selected campaign's hub summary
  (stats, current location, recent history) and the selected character summary
  (name, race/class/level, HP, AC, campaign).
- [x] 2.2 Add campaign and character pickers, links to the Campaign Hub and
  Character Sheet, and loading/error/empty states.
- [x] 2.3 Register `/overview`, make it the signed-in landing screen, and add
  the bottom-nav destination without breaking existing routes.
- [x] 2.4 Use the persisted campaign/character as defaults in the sheet and the
  Combat/Map/DM campaign pickers when still valid.
- [x] 2.5 Add widget tests for the Overview, pickers, persistence, and defaults;
  run `flutter analyze` and `flutter test`.

## 3. Web Campaign Overview parity

- [x] 3.1 Add the Overview action to the party campaign card and wire it to
  `showCampaignOverview`.
- [x] 3.2 Make character rows in the campaign overview template open the
  character sheet via `openChar(id)`.
- [x] 3.3 Add Playwright coverage and run `npm run typecheck` + targeted
  vitest/Playwright.

## 4. Verification

- [x] 4.1 Update `openspec/specs/mobile-overview-home/spec.md` and
  `openspec/specs/campaign-overview/spec.md`, keep the change folder in sync.
- [x] 4.2 Run full local gates before push (`task ci` / pre-push hook); open PR,
  wait for green checks, merge squash, confirm release.
