# campaign-party-hub Specification

## Purpose
Expanded party view with campaign-level locations, NPCs, quests, sessions, graph, and analytics tabs.
## Requirements
### Requirement: Party view with campaign sub-tabs

The party view (`#partyView`) SHALL include a sub-tab bar with the following tabs: Overview, Hub, Locations, NPCs, Sessions, Quests, Graph, Analytics. Each sub-tab SHALL render its content into `#partyContent` when selected. The Overview tab SHALL be the default and show the existing party/campaign management UI (character cards, party inventory, etc.).

#### Scenario: Party view shows sub-tab bar

- **WHEN** the party view is opened
- **THEN** the view SHALL display a sub-tab bar with: Overview, Hub, Locations, NPCs, Sessions, Quests, Graph, Analytics

#### Scenario: Overview tab shows campaign management

- **WHEN** the party view opens and the Overview tab is selected
- **THEN** it SHALL show the existing campaign/party management content (character cards, buttons)

#### Scenario: Sub-tabs navigate without page reload

- **WHEN** the user clicks a sub-tab (e.g., Locations)
- **THEN** the content SHALL switch to that tab's rendered content without a full page reload

### Requirement: Campaign locations view

The Locations sub-tab in the party view SHALL display all locations linked to campaign member characters. Locations SHALL be grouped by campaign and displayed with their linked character names. The view SHALL include a map (Leaflet) if any location has coordinates, or a list view otherwise.

The Locations sub-tab SHALL also render a Campaign Map panel backed by the existing campaign maps storage (`GET /api/campaigns/:id/maps`, `PUT /api/maps/:id`, `POST /api/campaigns/:id/maps`, reusing the `World Map` entry). The panel SHALL show whether a map is uploaded, preview the uploaded image when present, and offer an upload/change action when a campaign is active. Uploading SHALL use the shared image picker and persist the selected image as the campaign's `World Map`, then refresh the Locations view.

#### Scenario: Locations rendered from campaign members

- **WHEN** the user selects the Locations sub-tab
- **THEN** it SHALL fetch locations for all characters in the current campaign and render them grouped by character

#### Scenario: Map view for geolocated locations

- **WHEN** any campaign location has latitude/longitude coordinates
- **THEN** the Locations tab SHALL render a Leaflet map with pins for those locations

#### Scenario: Campaign map upload and preview

- **WHEN** a campaign is active and the user uploads an image from the Campaign Map panel
- **THEN** the image SHALL be stored as the campaign's `World Map` via the campaign maps API and SHALL be previewed in the panel

#### Scenario: Campaign map without a selected campaign

- **WHEN** no campaign is active
- **THEN** the Campaign Map panel SHALL NOT offer a clickable upload action

### Requirement: Campaign NPCs view

The NPCs sub-tab in the party view SHALL display a campaign NPC hub backed by `GET/POST /api/campaigns/:id/npcs`, `PUT /api/campaign-npcs/:id`, `DELETE /api/campaign-npcs/:id`, and `POST /api/campaigns/:id/npcs/create-and-link`. The hub SHALL list campaign-linked NPCs with name, race, class, role and notes, support search, allow linking an existing personal NPC, create-and-link a new NPC, edit role/notes, and unlink. Below the hub, per-character NPC relationships SHALL remain listed grouped by character and searchable.

#### Scenario: NPCs rendered from campaign members

- **WHEN** the user selects the NPCs sub-tab
- **THEN** the hub shows campaign-linked NPCs and the character relationship section shows NPCs for all campaign members grouped by character

#### Scenario: Campaign-wide NPC search

- **WHEN** the user types in a search box in the NPCs tab
- **THEN** both the campaign NPC hub and character relationships SHALL filter to matching NPCs

#### Scenario: DM manages campaign NPCs

- **WHEN** the DM links, creates-and-links, edits role/notes, or unlinks a campaign NPC from the hub
- **THEN** the corresponding campaign NPC API is called and the refreshed hub reflects the change

### Requirement: Campaign sessions view

The Sessions sub-tab in the party view SHALL display session logs for the campaign. Sessions from all campaign member characters SHALL be shown in reverse chronological order. Each session entry SHALL show the date, session title/notes, and which character it belongs to.

#### Scenario: Sessions rendered chronologically

- **WHEN** the user selects the Sessions sub-tab
- **THEN** it SHALL fetch sessions for all campaign member characters and render them in reverse chronological order

### Requirement: Campaign quests view

The Quests sub-tab in the party view SHALL display quests for the campaign. Quests from all campaign member characters SHALL be shown grouped by status (active, completed, failed). Each quest SHALL show title, description, and which character it's linked to.

#### Scenario: Quests rendered grouped by status

- **WHEN** the user selects the Quests sub-tab
- **THEN** it SHALL fetch quests for all campaign member characters and render them grouped by status

### Requirement: Campaign graph view

The Graph sub-tab in the party view SHALL display a campaign-wide relationship graph (D3 force-directed layout) showing connections between campaign characters, NPCs, and locations across all campaign members.

#### Scenario: Campaign graph includes all entities

- **WHEN** the user selects the Graph sub-tab
- **THEN** it SHALL render a D3 force-directed graph showing characters, NPCs, and locations from the campaign with their connections

### Requirement: Campaign analytics view

The Analytics sub-tab in the party view SHALL display campaign-wide statistics aggregated across all campaign member characters, including total sessions played, quests completed, XP earned, and other aggregate metrics.

#### Scenario: Analytics rendered from campaign data

- **WHEN** the user selects the Analytics sub-tab
- **THEN** it SHALL display campaign-wide stats (total sessions, quests completed, etc.) aggregated from all campaign member characters

### Requirement: Campaign hub at-a-glance view

The Hub sub-tab SHALL fetch `GET /api/campaigns/:id/hub` for the active campaign and display current location, campaign counts, open shared quests, accessible shared notes, and recent campaign history without requiring navigation into individual character sheets. Non-DM users SHALL NOT receive DM-only notes from the endpoint.

#### Scenario: Hub renders campaign state

- **WHEN** the user selects the Hub sub-tab for a campaign
- **THEN** the UI SHALL render the current party location, member/character/open-quest/visited-location/open-note stats, shared quests, accessible notes, and recent history from the hub response

### Requirement: Campaign shared quest board

The Quests sub-tab SHALL include a campaign-scoped shared quest board backed by `GET/POST /api/campaigns/:id/quests` and `PUT/DELETE /api/campaign-quests/:id`. Members SHALL be able to create, edit, change status (`open`, `in_progress`, `done`, `failed`), and delete shared quests. Quest cards SHALL display objective progress, rewards, due date and linked NPCs/locations, and support a search filter. Existing per-character quests SHALL remain visible below the shared board.

#### Scenario: Member adds a shared campaign quest

- **WHEN** a campaign member creates a shared quest from the Quests tab
- **THEN** the quest SHALL be persisted for the campaign and displayed on the shared board for all members with tracker metadata when provided

### Requirement: Campaign travel locations

The Locations sub-tab SHALL include a campaign travel board backed by `GET/POST /api/campaigns/:id/locations` and `PUT/DELETE /api/campaign-locations/:id`. Members SHALL be able to link existing locations with relationship (`current`, `visited`, `plan`, `quest`, `other`) and notes. Setting one location as current SHALL demote any previous current location to visited. Updating a travel-board row SHALL allow changing its linked `location_id` to another existing location; unknown locations SHALL return 404 and linking to a location already linked in the same campaign SHALL return 409. Per-character linked locations SHALL remain available as supporting detail.

#### Scenario: Party sets a current location

- **WHEN** a member marks a campaign location as `current`
- **THEN** that location SHALL be shown as current for the campaign and any previous current location SHALL become visited

#### Scenario: Member retargets a campaign location

- **WHEN** a member updates a campaign travel row with another existing location id
- **THEN** the row SHALL point at the new location and the response SHALL include the new location name and id

#### Scenario: Duplicate campaign location retarget rejected

- **WHEN** a member updates a campaign travel row to a location already linked by a different row in the same campaign
- **THEN** the API SHALL return 409 without modifying either row

### Requirement: Campaign shared notes with visibility

The Hub SHALL support campaign notes backed by `GET/POST /api/campaigns/:id/notes` and `PUT/DELETE /api/campaign-notes/:id` with `party`/`dm` visibility and `open`/`resolved` status. Non-DM campaign members SHALL only receive party-visible notes; DM-only notes SHALL be visible only to the campaign DM/owner or admin.

#### Scenario: DM-only note is hidden from players

- **WHEN** a non-DM campaign member requests campaign notes
- **THEN** notes whose visibility is `dm` SHALL be omitted from the response and UI
