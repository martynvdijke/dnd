## Context

The app currently starts on `/sheet` inside a five-branch `StatefulShellRoute`
(Sheet, Combat, Map, Compendium, DM). The Campaign Hub screen already renders
the hub overview for a campaign id, and the character sheet already renders the
full character. What is missing is a landing view that pairs the current
campaign and character, plus a persisted selection that survives restart.

## Decisions

- **Selection store** — add a small `SelectionStore` abstraction next to the
  existing `AuthStore`/`ThemeModeStore` pattern, backed by
  `FlutterSecureStorage` (`campaignId`, `characterId`). Keep an in-memory
  implementation for tests. Clear the stored selection on logout.
- **Selection state** — expose a Riverpod selection controller that resolves
  stored ids against the loaded campaign/character lists: a stored id that no
  longer exists is ignored rather than forcing a network error. First load
  picks the first available campaign/character when nothing is stored.
- **Overview screen** — reuse `campaignHubProvider` for the campaign section and
  the existing character/character list providers for the character section.
  Reuse the visual language of the Campaign Hub Overview tab (gold Cinzel/Lora,
  `VillumPalette`, `SectionHeader`, stat tiles, HP bar). Keep the campaign and
  character pickers lightweight (bottom sheets or dialogs) and navigable.
- **Navigation** — make Overview the initial signed-in location and add it as a
  bottom-navigation destination. Other shell branches remain reachable so the
  Sheet, Combat, Map, Compendium and DM tools keep their current behavior.
- **Defaults** — when the saved campaign/character is still present, the sheet
  starts on the saved character and the Combat/Map/DM campaign pickers start on
  the saved campaign. Existing fallback behavior is unchanged when there is no
  stored selection.
- **Web parity (bounded)** — expose the existing `showCampaignOverview` from
  the party view campaign header and make character rows in
  `campaign_overview.html` open the sheet via `openChar(id)`. No layout
  redesign; reuse the current Bootstrap button and list-group styles.

## Risks

- Changing `initialLocation` and adding a bottom-nav destination must not break
  the existing throwaway widget tests or deep links to `/sheet`, `/campaigns/:id`.
- Reading selection storage is async; the Overview should render loading/empty
  states instead of flashing an empty error.
