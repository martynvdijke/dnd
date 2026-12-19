# mobile-overview-home Specification

## Purpose
Signed-in Overview landing screen for the Android companion, pairing the selected campaign's state with the selected character's summary and persisting both selections across restarts.

## Requirements

### Requirement: Signed-in Overview landing screen

The Android app SHALL open on an Overview screen after sign-in. The screen SHALL display the selected campaign's overview (name, party, role, stats, current location and recent history from the campaign hub endpoint) and the selected character's summary (name, race, class, level, HP, AC and campaign), using only server-provided values.

#### Scenario: Overview shows the selected campaign and character

- **WHEN** the user is signed in and lands on the app
- **THEN** the Overview SHALL render the selected campaign's hub stats, current location and recent history alongside the selected character's HP, AC, level and race/class summary

#### Scenario: Overview handles loading and errors

- **WHEN** the hub or character request fails
- **THEN** the Overview SHALL show an error state with retry instead of fabricated values

### Requirement: Campaign and character pickers with persisted selection

The Overview SHALL offer campaign and character pickers. The selected campaign id and character id SHALL persist across app restarts and SHALL be cleared on logout. A stored id that is no longer available SHALL be ignored.

#### Scenario: Selection survives restart

- **WHEN** the user picks a campaign and character, closes and reopens the app
- **THEN** the same campaign and character SHALL still be selected

#### Scenario: Stale stored id is ignored

- **WHEN** the stored campaign or character no longer exists in the server list
- **THEN** the Overview SHALL fall back to an available selection without failing the screen

### Requirement: Persisted selection defaults in existing screens

When the persisted campaign is still present, the Combat, Map and DM tools campaign pickers SHALL start on it. When the persisted character is still present, the character sheet SHALL start on it.

#### Scenario: Combat opens on the selected campaign

- **WHEN** a campaign is selected on the Overview and the user opens Combat
- **THEN** the campaign picker SHALL default to that campaign

#### Scenario: Sheet opens on the selected character

- **WHEN** a character is selected on the Overview and the user opens Sheet
- **THEN** the sheet SHALL open on that character
