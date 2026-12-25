package handlers

func mcpCampaignRefSchema() map[string]any {
	return map[string]any{
		"campaign_id": map[string]any{"type": "integer", "minimum": 1, "description": "Campaign ID (alternative to campaign)."},
		"campaign":    map[string]any{"type": "string", "description": "Campaign name (case-insensitive, alternative to campaign_id)."},
		"id":          map[string]any{"type": "integer", "minimum": 1, "description": "Row ID."},
	}
}

func mcpWriteCampaignToolDefinitions() []map[string]any {
	return []map[string]any{
		{
			"name":        "update_campaign",
			"description": "Update campaign name, party name, description or DM notes. Requires campaign DM; dm_notes requires DM/admin.",
			"inputSchema": mcpInputSchema(map[string]any{
				"id":          mcpIntSchema("Campaign ID (alternative to name)."),
				"name":        mcpStrSchema("Campaign name (alternative to id)."),
				"new_name":    mcpStrSchema("New campaign name (use name above to select)."),
				"party_name":  map[string]any{"type": "string"},
				"description": map[string]any{"type": "string"},
				"dm_notes":    map[string]any{"type": "string"},
			}),
		},
		{
			"name":        "delete_campaign",
			"description": "Delete a campaign and its campaign-scoped content. Requires campaign owner or admin.",
			"inputSchema": mcpInputSchema(map[string]any{
				"id":   mcpIntSchema("Campaign ID (alternative to name)."),
				"name": mcpStrSchema("Campaign name (alternative to id)."),
			}),
		},
		{
			"name":        "add_campaign_member",
			"description": "Add a registered user to a campaign by username or user_id. Requires campaign owner or admin.",
			"inputSchema": mcpInputSchema(map[string]any{
				"campaign_id": mcpIntSchema("Campaign ID (required)."),
				"username":    mcpStrSchema("Username to add (alternative to user_id)."),
				"user_id":     mcpIntSchema("User ID to add (alternative to username)."),
			}, "campaign_id"),
		},
		{
			"name":        "set_campaign_member_role",
			"description": "Set a campaign member's role to dm or player. Requires campaign owner or admin.",
			"inputSchema": mcpInputSchema(map[string]any{
				"campaign_id": mcpIntSchema("Campaign ID (required)."),
				"user_id":     mcpIntSchema("Member user ID (required)."),
				"role":        map[string]any{"type": "string", "enum": []string{"dm", "player"}},
			}, "campaign_id", "user_id", "role"),
		},
		{
			"name":        "remove_campaign_member",
			"description": "Remove a member from a campaign. Requires campaign owner or admin.",
			"inputSchema": mcpInputSchema(map[string]any{
				"campaign_id": mcpIntSchema("Campaign ID (required)."),
				"user_id":     mcpIntSchema("Member user ID (required)."),
			}, "campaign_id", "user_id"),
		},
		{
			"name":        "add_campaign_character",
			"description": "Attach a character to a campaign (must be editable by the caller, and a campaign the caller is a member of).",
			"inputSchema": mcpInputSchema(map[string]any{
				"campaign_id":  mcpIntSchema("Campaign ID (required)."),
				"character_id": mcpIntSchema("Character ID (alternative to character)."),
				"character":    mcpStrSchema("Character name (alternative to character_id)."),
			}, "campaign_id"),
		},
		{
			"name":        "remove_campaign_character",
			"description": "Detach a character from a campaign. Requires campaign DM or character owner.",
			"inputSchema": mcpInputSchema(map[string]any{
				"campaign_id":  mcpIntSchema("Campaign ID (required)."),
				"character_id": mcpIntSchema("Character ID (required)."),
			}, "campaign_id", "character_id"),
		},
		{
			"name":        "create_campaign_invitation",
			"description": "Create an email invitation link to a campaign. Requires campaign DM.",
			"inputSchema": mcpInputSchema(map[string]any{
				"campaign_id": mcpIntSchema("Campaign ID (required)."),
				"email":       mcpStrSchema("Invitee email (required)."),
				"role":        map[string]any{"type": "string", "enum": []string{"player", "dm"}},
				"expires_at":  mcpStrSchema("Optional expiry timestamp."),
			}, "campaign_id", "email"),
		},
		{
			"name":        "revoke_campaign_invitation",
			"description": "Revoke a pending campaign invitation. Requires campaign DM.",
			"inputSchema": mcpInputSchema(map[string]any{
				"campaign_id": mcpIntSchema("Campaign ID (required)."),
				"invite_id":   mcpIntSchema("Invitation ID (required)."),
			}, "campaign_id", "invite_id"),
		},
		{
			"name":        "reorder_campaign_oneshots",
			"description": "Reorder one-shot adventures attached to a campaign. Requires campaign DM.",
			"inputSchema": mcpInputSchema(map[string]any{
				"campaign_id":   mcpIntSchema("Campaign ID (required)."),
				"adventure_ids": map[string]any{"type": "array", "items": map[string]any{"type": "integer", "minimum": 1}, "description": "Adventure IDs in the new order."},
			}, "campaign_id", "adventure_ids"),
		},
		{
			"name":        "set_campaign_ambience",
			"description": "Broadcast a play/stop ambience command to a campaign's table. Requires campaign DM.",
			"inputSchema": mcpInputSchema(map[string]any{
				"campaign_id": mcpIntSchema("Campaign ID (required)."),
				"track":       map[string]any{"type": "string", "enum": ambienceTracks},
				"action":      map[string]any{"type": "string", "enum": []string{"play", "stop"}},
			}, "campaign_id", "track", "action"),
		},
		{
			"name":        "set_campaign_push_mute",
			"description": "Mute or unmute push notifications for the primary user in a campaign.",
			"inputSchema": mcpInputSchema(map[string]any{
				"campaign_id": mcpIntSchema("Campaign ID (required)."),
				"muted":       map[string]any{"type": "boolean", "description": "True to mute, false to unmute (default true)."},
			}, "campaign_id"),
		},
		{
			"name":        "update_campaign_quest",
			"description": "Update a shared campaign quest (name, description, status, notes, objectives, rewards, due date, linked NPC/location ids). Requires campaign membership.",
			"inputSchema": mcpInputSchema(map[string]any{
				"id":                  mcpIntSchema("Quest ID (required)."),
				"name":                mcpStrSchema("Quest name."),
				"description":         mcpStrSchema("Quest description."),
				"status":              map[string]any{"type": "string", "enum": []string{"open", "in_progress", "done", "failed"}},
				"notes":               mcpStrSchema("DM notes."),
				"objectives":          map[string]any{"type": "array", "description": "Objectives array of {text,done}."},
				"rewards":             mcpStrSchema("Rewards."),
				"due_date":            mcpStrSchema("Due date YYYY-MM-DD or empty."),
				"linked_npc_ids":      map[string]any{"type": "array", "items": map[string]any{"type": "integer", "minimum": 1}},
				"linked_location_ids": map[string]any{"type": "array", "items": map[string]any{"type": "integer", "minimum": 1}},
			}, "id"),
		},
		{
			"name":        "delete_campaign_quest",
			"description": "Delete a shared campaign quest. Requires campaign membership.",
			"inputSchema": mcpInputSchema(map[string]any{"id": mcpIntSchema("Quest ID (required).")}, "id"),
		},
		{
			"name":        "update_campaign_location",
			"description": "Update a campaign location state: relationship, notes, visited_at, or reassign location_id (owned; no duplicate in campaign). Demotes other current locations.",
			"inputSchema": mcpInputSchema(map[string]any{
				"id":           mcpIntSchema("Campaign location state ID (required)."),
				"relationship": map[string]any{"type": "string", "enum": []string{"current", "visited", "plan", "quest", "other"}},
				"notes":        mcpStrSchema("Notes."),
				"visited_at":   mcpStrSchema("Visited-at timestamp (RFC3339)."),
				"location_id":  mcpIntSchema("Reassign to another owned location ID."),
			}, "id"),
		},
		{
			"name":        "delete_campaign_location",
			"description": "Remove a location state from a campaign. Requires campaign membership.",
			"inputSchema": mcpInputSchema(map[string]any{"id": mcpIntSchema("Campaign location state ID (required).")}, "id"),
		},
		{
			"name":        "update_wiki_page",
			"description": "Update a campaign wiki page. Members can edit public pages; only the campaign DM can create/edit/move DM-only pages.",
			"inputSchema": mcpInputSchema(map[string]any{
				"id":         mcpIntSchema("Wiki page ID (required)."),
				"parent_id":  map[string]any{"type": "integer", "minimum": 1, "description": "Parent page ID in same campaign."},
				"title":      mcpStrSchema("Title."),
				"content":    mcpStrSchema("Content."),
				"visibility": map[string]any{"type": "string", "enum": []string{"public", "dm-only"}},
				"tags":       map[string]any{"type": "string", "description": "JSON array of tags."},
				"sort_order": map[string]any{"type": "integer"},
			}, "id"),
		},
		{
			"name":        "delete_wiki_page",
			"description": "Delete a campaign wiki page. DM-only pages require campaign DM.",
			"inputSchema": mcpInputSchema(map[string]any{"id": mcpIntSchema("Wiki page ID (required).")}, "id"),
		},
		{
			"name":        "update_campaign_npc",
			"description": "Update a campaign NPC link's role, notes or linked NPC. Requires campaign DM.",
			"inputSchema": mcpInputSchema(map[string]any{
				"id":     mcpIntSchema("Campaign NPC link ID (required)."),
				"npc_id": mcpIntSchema("Reassign to another owned NPC ID."),
				"role":   mcpStrSchema("Campaign role."),
				"notes":  mcpStrSchema("Campaign notes."),
			}, "id"),
		},
		{
			"name":        "delete_campaign_npc",
			"description": "Unlink an NPC from a campaign. Requires campaign DM.",
			"inputSchema": mcpInputSchema(map[string]any{"id": mcpIntSchema("Campaign NPC link ID (required).")}, "id"),
		},
		{
			"name":        "update_campaign_knowledge",
			"description": "Update a campaign knowledge entry (title, content, source, status, shared). Requires campaign DM; status changes append status_history.",
			"inputSchema": mcpInputSchema(map[string]any{
				"id":      mcpIntSchema("Knowledge ID (required)."),
				"title":   mcpStrSchema("Title."),
				"content": mcpStrSchema("Content."),
				"source":  mcpStrSchema("Source."),
				"status":  map[string]any{"type": "string", "enum": []string{"rumor", "confirmed", "revealed", "false"}},
				"shared":  map[string]any{"type": "boolean"},
			}, "id"),
		},
		{
			"name":        "delete_campaign_knowledge",
			"description": "Delete a campaign knowledge entry. Requires campaign DM.",
			"inputSchema": mcpInputSchema(map[string]any{"id": mcpIntSchema("Knowledge ID (required).")}, "id"),
		},
		{
			"name":        "add_knowledge_known_by",
			"description": "Mark a campaign knowledge entry as known by a character. Requires campaign DM and a character in the campaign.",
			"inputSchema": mcpInputSchema(map[string]any{
				"knowledge_id": mcpIntSchema("Knowledge ID (required)."),
				"character_id": mcpIntSchema("Character ID (required)."),
			}, "knowledge_id", "character_id"),
		},
		{
			"name":        "remove_knowledge_known_by",
			"description": "Remove a character from a knowledge entry's known-by list. Requires campaign DM.",
			"inputSchema": mcpInputSchema(map[string]any{
				"knowledge_id": mcpIntSchema("Knowledge ID (required)."),
				"character_id": mcpIntSchema("Character ID (required)."),
			}, "knowledge_id", "character_id"),
		},
		{
			"name":        "reveal_knowledge",
			"description": "Reveal a camapign knowledge entry to players (sets status revealed and shared). Requires campaign DM.",
			"inputSchema": mcpInputSchema(map[string]any{
				"knowledge_id": mcpIntSchema("Knowledge ID (required)."),
			}, "knowledge_id"),
		},
		{
			"name":        "get_campaign_recap",
			"description": "Get one campaign recap by ID. Requires campaign membership.",
			"inputSchema": mcpInputSchema(map[string]any{"id": mcpIntSchema("Recap ID (required).")}, "id"),
		},
		{
			"name":        "update_campaign_recap",
			"description": "Update a campaign recap's title/content/dates and mark edited. Requires campaign DM.",
			"inputSchema": mcpInputSchema(map[string]any{
				"id":                 mcpIntSchema("Recap ID (required)."),
				"title":              mcpStrSchema("Title."),
				"content":            mcpStrSchema("Content."),
				"session_start_date": mcpStrSchema("Session start date."),
				"session_end_date":   mcpStrSchema("Session end date."),
			}, "id"),
		},
		{
			"name":        "delete_campaign_recap",
			"description": "Delete a campaign recap. Requires campaign DM.",
			"inputSchema": mcpInputSchema(map[string]any{"id": mcpIntSchema("Recap ID (required).")}, "id"),
		},
		{
			"name":        "mark_campaign_recap_sent",
			"description": "Mark a campaign recap as sent, broadcasting to players and delivering via Telegram (with optional media uploads). Requires campaign DM.",
			"inputSchema": mcpInputSchema(map[string]any{
				"id":               mcpIntSchema("Recap ID (required)."),
				"media_upload_ids": map[string]any{"type": "array", "items": map[string]any{"type": "integer", "minimum": 1}},
			}, "id"),
		},
		{
			"name":        "update_session_plan",
			"description": "Update a session plan. Requires campaign DM.",
			"inputSchema": mcpInputSchema(map[string]any{
				"id":                 mcpIntSchema("Session plan ID (required)."),
				"title":              mcpStrSchema("Title."),
				"session_date":       mcpStrSchema("Session date."),
				"status":             map[string]any{"type": "string", "enum": []string{"draft", "planned", "ready", "completed", "cancelled"}},
				"dm_notes":           mcpStrSchema("DM notes."),
				"planned_encounters": map[string]any{"type": "array"},
				"npc_ids":            map[string]any{"type": "array"},
				"player_goals":       map[string]any{"type": "array"},
				"expected_duration":  map[string]any{"type": "integer", "minimum": 0},
			}, "id"),
		},
		{
			"name":        "delete_session_plan",
			"description": "Delete a session plan. Requires campaign DM.",
			"inputSchema": mcpInputSchema(map[string]any{"id": mcpIntSchema("Session plan ID (required).")}, "id"),
		},
		{
			"name":        "set_session_plan_rsvp",
			"description": "Set the primary user's RSVP for a session plan. Requires campaign membership.",
			"inputSchema": mcpInputSchema(map[string]any{
				"session_plan_id": mcpIntSchema("Session plan ID (required)."),
				"status":          map[string]any{"type": "string", "enum": []string{"yes", "maybe", "no"}},
				"note":            mcpStrSchema("Optional note."),
			}, "session_plan_id", "status"),
		},
		{
			"name":        "set_session_plan_attendance",
			"description": "Mark a member's attendance for a session plan. Requires campaign DM.",
			"inputSchema": mcpInputSchema(map[string]any{
				"session_plan_id": mcpIntSchema("Session plan ID (required)."),
				"user_id":         mcpIntSchema("Member user ID (required)."),
				"attended":        map[string]any{"type": "boolean", "description": "Whether the member attended (default true)."},
			}, "session_plan_id", "user_id"),
		},
		{
			"name":        "update_party_item",
			"description": "Update a campaign party item's name, quantity or notes. Requires campaign membership.",
			"inputSchema": mcpInputSchema(map[string]any{
				"id":       mcpIntSchema("Party item ID (required)."),
				"name":     mcpStrSchema("Item name."),
				"quantity": map[string]any{"type": "integer", "minimum": 0},
				"notes":    mcpStrSchema("Notes."),
			}, "id"),
		},
		{
			"name":        "delete_party_item",
			"description": "Delete a campaign party item. Requires campaign membership.",
			"inputSchema": mcpInputSchema(map[string]any{"id": mcpIntSchema("Party item ID (required).")}, "id"),
		},
		{
			"name":        "claim_party_item",
			"description": "Move a quantity of a party item into a campaign character's inventory atomically. Requires campaign membership and a character in the campaign.",
			"inputSchema": mcpInputSchema(map[string]any{
				"item_id":      mcpIntSchema("Party item ID (required)."),
				"character_id": mcpIntSchema("Character ID in the item's campaign (required)."),
				"quantity":     map[string]any{"type": "integer", "minimum": 1, "description": "Quantity to claim (defaults to all)."},
			}, "item_id", "character_id"),
		},
		{
			"name":        "update_timeline_event",
			"description": "Update a campaign timeline event. Requires campaign membership.",
			"inputSchema": mcpInputSchema(map[string]any{
				"id":                 mcpIntSchema("Timeline event ID (required)."),
				"title":              mcpStrSchema("Title."),
				"description":        mcpStrSchema("Description."),
				"event_date":         mcpStrSchema("Event date."),
				"event_type":         map[string]any{"type": "string", "enum": []string{"session", "quest", "combat", "discovery", "npc", "location", "milestone", "other"}},
				"importance":         map[string]any{"type": "integer", "minimum": 1, "maximum": 5},
				"icon":               mcpStrSchema("Icon class."),
				"linked_entity_type": mcpStrSchema("Linked entity type."),
				"linked_entity_id":   mcpIntSchema("Linked entity ID."),
			}, "id"),
		},
		{
			"name":        "delete_timeline_event",
			"description": "Delete a campaign timeline event. Requires campaign membership.",
			"inputSchema": mcpInputSchema(map[string]any{"id": mcpIntSchema("Timeline event ID (required).")}, "id"),
		},
		{
			"name":        "update_campaign_map",
			"description": "Update a campaign map's name, image, dimensions, grid size/units. Requires campaign DM.",
			"inputSchema": mcpInputSchema(map[string]any{
				"id":         mcpIntSchema("Map ID (required)."),
				"name":       mcpStrSchema("Map name."),
				"image_url":  mcpStrSchema("Image URL/data."),
				"width":      map[string]any{"type": "integer", "minimum": 100, "maximum": 20000},
				"height":     map[string]any{"type": "integer", "minimum": 100, "maximum": 20000},
				"grid_size":  map[string]any{"type": "integer", "minimum": 5, "maximum": 500},
				"grid_units": mcpStrSchema("Grid units."),
			}, "id"),
		},
		{
			"name":        "delete_campaign_map",
			"description": "Delete a campaign map and its pins. Requires campaign DM.",
			"inputSchema": mcpInputSchema(map[string]any{"id": mcpIntSchema("Map ID (required).")}, "id"),
		},
		{
			"name":        "activate_campaign_map",
			"description": "Set the active map for a campaign (demoting others). Requires campaign DM.",
			"inputSchema": mcpInputSchema(map[string]any{"map_id": mcpIntSchema("Map ID (required).")}, "map_id"),
		},
		{
			"name":        "update_map_fog",
			"description": "Replace a map's fog-of-war JSON. Requires campaign DM.",
			"inputSchema": mcpInputSchema(map[string]any{
				"map_id": mcpIntSchema("Map ID (required)."),
				"fog":    map[string]any{"description": "Fog-of-war JSON array (or object)."},
			}, "map_id", "fog"),
		},
		{
			"name":        "update_map_walls",
			"description": "Replace a map's walls JSON array of segments. Requires campaign DM.",
			"inputSchema": mcpInputSchema(map[string]any{
				"map_id": mcpIntSchema("Map ID (required)."),
				"walls":  map[string]any{"type": "array", "description": "Walls array of segments."},
			}, "map_id", "walls"),
		},
		{
			"name":        "update_map_pin",
			"description": "Update a map pin. Requires campaign DM.",
			"inputSchema": mcpInputSchema(map[string]any{
				"id":                 mcpIntSchema("Pin ID (required)."),
				"name":               mcpStrSchema("Name."),
				"type":               map[string]any{"type": "string", "enum": []string{"poi", "city", "dungeon", "town", "landmark", "spawn", "custom"}},
				"x":                  map[string]any{"type": "number"},
				"y":                  map[string]any{"type": "number"},
				"icon":               mcpStrSchema("Icon class."),
				"color":              mcpStrSchema("Hex color."),
				"description":        mcpStrSchema("Description."),
				"linked_entity_type": mcpStrSchema("Linked entity type."),
				"linked_entity_id":   mcpIntSchema("Linked entity ID."),
				"is_hidden":          map[string]any{"type": "boolean"},
				"sort_order":         map[string]any{"type": "integer"},
				"snap_to_grid":       map[string]any{"type": "boolean"},
			}, "id"),
		},
		{
			"name":        "delete_map_pin",
			"description": "Delete a map pin. Requires campaign DM.",
			"inputSchema": mcpInputSchema(map[string]any{"id": mcpIntSchema("Pin ID (required).")}, "id"),
		},
		{
			"name":        "update_battlemap_token",
			"description": "Update a battlemap token's name, position, color or size. Requires campaign DM.",
			"inputSchema": mcpInputSchema(map[string]any{
				"id":    mcpIntSchema("Battlemap token ID (required)."),
				"name":  mcpStrSchema("Name."),
				"x":     map[string]any{"type": "number"},
				"y":     map[string]any{"type": "number"},
				"color": mcpStrSchema("Hex color."),
				"size":  map[string]any{"type": "number", "minimum": 0.25, "maximum": 20},
			}, "id"),
		},
		{
			"name":        "delete_battlemap_token",
			"description": "Delete a battlemap token. Requires campaign DM.",
			"inputSchema": mcpInputSchema(map[string]any{"id": mcpIntSchema("Battlemap token ID (required).")}, "id"),
		},
		{
			"name":        "add_campaign_monster_roster",
			"description": "Add a compendium monster to a campaign's monster roster. Requires campaign DM.",
			"inputSchema": mcpInputSchema(map[string]any{
				"campaign_id":           mcpIntSchema("Campaign ID (required)."),
				"compendium_monster_id": mcpIntSchema("Compendium monster ID (required)."),
			}, "campaign_id", "compendium_monster_id"),
		},
		{
			"name":        "remove_campaign_monster_roster",
			"description": "Remove an entry from a campaign's monster roster. Requires campaign DM.",
			"inputSchema": mcpInputSchema(map[string]any{
				"campaign_id": mcpIntSchema("Campaign ID (required)."),
				"roster_id":   mcpIntSchema("Roster entry ID (required)."),
			}, "campaign_id", "roster_id"),
		},
	}
}

func mcpCampaignWriteHandlers() map[string]mcpWriteHandler {
	return map[string]mcpWriteHandler{
		"update_campaign":                cmUpdateCampaign,
		"delete_campaign":                cmDeleteCampaign,
		"add_campaign_member":            cmAddCampaignMember,
		"set_campaign_member_role":       cmSetCampaignMemberRole,
		"remove_campaign_member":         cmRemoveCampaignMember,
		"add_campaign_character":         cmAddCampaignCharacter,
		"remove_campaign_character":      cmRemoveCampaignCharacter,
		"create_campaign_invitation":     cmCreateCampaignInvitation,
		"revoke_campaign_invitation":     cmRevokeCampaignInvitation,
		"reorder_campaign_oneshots":      cmReorderCampaignOneShots,
		"set_campaign_ambience":          cmSetCampaignAmbience,
		"set_campaign_push_mute":         cmSetCampaignPushMute,
		"update_campaign_quest":          cmUpdateCampaignQuest,
		"delete_campaign_quest":          cmDeleteCampaignQuest,
		"update_campaign_location":       cmUpdateCampaignLocation,
		"delete_campaign_location":       cmDeleteCampaignLocation,
		"update_wiki_page":               cmUpdateWikiPage,
		"delete_wiki_page":               cmDeleteWikiPage,
		"update_campaign_npc":            cmUpdateCampaignNPC,
		"delete_campaign_npc":            cmDeleteCampaignNPC,
		"update_campaign_knowledge":      cmUpdateCampaignKnowledge,
		"delete_campaign_knowledge":      cmDeleteCampaignKnowledge,
		"add_knowledge_known_by":         cmAddKnowledgeKnownBy,
		"remove_knowledge_known_by":      cmRemoveKnowledgeKnownBy,
		"reveal_knowledge":               cmRevealKnowledge,
		"get_campaign_recap":             cmGetCampaignRecap,
		"update_campaign_recap":          cmUpdateCampaignRecap,
		"delete_campaign_recap":          cmDeleteCampaignRecap,
		"mark_campaign_recap_sent":       cmMarkCampaignRecapSent,
		"update_session_plan":            cmUpdateSessionPlan,
		"delete_session_plan":            cmDeleteSessionPlan,
		"set_session_plan_rsvp":          cmSetSessionPlanRSVP,
		"set_session_plan_attendance":    cmSetSessionPlanAttendance,
		"update_party_item":              cmUpdatePartyItem,
		"delete_party_item":              cmDeletePartyItem,
		"claim_party_item":               cmClaimPartyItem,
		"update_timeline_event":          cmUpdateTimelineEvent,
		"delete_timeline_event":          cmDeleteTimelineEvent,
		"update_campaign_map":            cmUpdateCampaignMap,
		"delete_campaign_map":            cmDeleteCampaignMap,
		"activate_campaign_map":          cmActivateCampaignMap,
		"update_map_fog":                 cmUpdateMapFog,
		"update_map_walls":               cmUpdateMapWalls,
		"update_map_pin":                 cmUpdateMapPin,
		"delete_map_pin":                 cmDeleteMapPin,
		"update_battlemap_token":         cmUpdateBattlemapToken,
		"delete_battlemap_token":         cmDeleteBattlemapToken,
		"add_campaign_monster_roster":    cmAddCampaignMonsterRoster,
		"remove_campaign_monster_roster": cmRemoveCampaignMonsterRoster,
	}
}
