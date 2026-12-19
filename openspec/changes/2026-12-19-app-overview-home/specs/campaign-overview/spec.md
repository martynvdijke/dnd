## MODIFIED Requirements

### Requirement: Campaign overview is a primary view

The campaign overview SHALL be reachable from the Party View campaign card via
an explicit Overview action, and its character rows SHALL open the character
sheet. It SHALL remain a full-page view (not a modal) that displays campaign
info, linked one-shots, timeline events, encounters, factions, shops, combat
tracker status, and party members.

#### Scenario: Open campaign overview from the party view

- **WHEN** a user activates the Overview action on a campaign card in the Party View
- **THEN** the full-page campaign overview SHALL open for that campaign

#### Scenario: Open a character from the campaign overview

- **WHEN** a user activates a character row in the campaign overview
- **THEN** that character's sheet SHALL open

#### Scenario: Campaign overview has lazy-loaded sections

- **WHEN** the campaign overview loads
- **THEN** sections (timeline, encounters, factions, shops, combat) SHALL load lazily via HTMX to prevent slow initial load
