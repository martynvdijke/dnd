package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

// CampaignQuest is a shared quest belonging to a campaign rather than a single
// character. Character quests remain in Quest.
type CampaignQuest struct {
	ent.Schema
}

func (CampaignQuest) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id"),
		field.Int64("campaign_id"),
		field.String("name"),
		field.String("description").Default(""),
		field.String("status").Default("open"),
		field.String("notes").Default(""),
		field.String("objectives").Default("[]"),
		field.String("rewards").Default(""),
		field.String("due_date").Default(""),
		field.String("linked_npc_ids").Default("[]"),
		field.String("linked_location_ids").Default("[]"),
		field.String("created_at").Default(""),
		field.String("updated_at").Default(""),
	}
}

func (CampaignQuest) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("campaign", Campaign.Type).Ref("campaign_quests").Field("campaign_id").Unique().Required(),
	}
}

func (CampaignQuest) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("campaign_id"),
		index.Fields("status"),
	}
}
