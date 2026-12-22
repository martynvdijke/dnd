# npc-campaign-linking Specification

## Purpose
Associate NPCs with campaigns and reuse them across adventures within a campaign.
## Requirements
### Requirement: DM can link an existing NPC to a campaign
The system SHALL allow a campaign DM (owner, DM-role member, or admin) to associate an existing NPC owned by the requester (or any NPC for an admin) with a campaign, specifying the NPC's role within that campaign. The endpoint SHALL require campaign DM access and SHALL reject duplicate links.

#### Scenario: Link NPC to campaign
- **WHEN** the DM selects an NPC and a campaign from the campaign NPC management UI and submits the link
- **THEN** the NPC is associated with the campaign in the `campaign_npcs` table with the specified role

#### Scenario: Duplicate link prevention
- **WHEN** the DM attempts to link the same NPC to the same campaign a second time
- **THEN** the system SHALL return an error indicating the NPC is already linked

#### Scenario: Player member denied link
- **WHEN** a non-DM campaign member attempts to link an NPC
- **THEN** the system SHALL return 403

### Requirement: DM can create an NPC inline from campaign context
The system SHALL allow a campaign DM to create a new NPC directly from the campaign context without navigating away. The created NPC SHALL be owned by the authenticated user and linked to the campaign; a missing authenticated user SHALL fail instead of falling back to another user id.

#### Scenario: Create NPC inline
- **WHEN** the DM fills in the inline NPC creation form (name, race, class, description) within the campaign NPC section
- **THEN** the system creates a new NPC record owned by the DM and immediately links it to the campaign with the specified role

### Requirement: DM can view all NPCs linked to a campaign
The system SHALL display a list of all NPCs associated with a campaign, showing their name, role, and any notes.

#### Scenario: View campaign NPCs
- **WHEN** the DM opens the campaign NPC section
- **THEN** the system SHALL display all NPCs linked to that campaign with name, race, class, role, and notes

### Requirement: DM can remove an NPC from a campaign
The system SHALL allow a campaign DM to unlink an NPC from a campaign without deleting the NPC itself. The endpoint SHALL require campaign DM access and SHALL return 404 for links that do not exist.

#### Scenario: Unlink NPC from campaign
- **WHEN** the DM clicks the unlink button next to an NPC in the campaign NPC list
- **THEN** the link between the NPC and campaign is removed, but the NPC record persists

### Requirement: DM can update NPC role within a campaign
The system SHALL allow a campaign DM to update the role and notes of an NPC linked to a campaign. The endpoint SHALL require campaign DM access and SHALL return 404 for links that do not exist.

#### Scenario: Update campaign NPC metadata
- **WHEN** the DM edits the role or notes for a campaign-linked NPC and submits
- **THEN** the system updates the `campaign_npcs` record with the new values
