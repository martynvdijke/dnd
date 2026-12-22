package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

// CampaignNPC links an NPC to a campaign with a campaign-specific role.
type CampaignNPC struct {
	ent.Schema
}

func (CampaignNPC) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Table("campaign_npcs"),
	}
}

func (CampaignNPC) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id"),
		field.Int64("campaign_id"),
		field.Int64("npc_id"),
		field.String("role").Default(""),
		field.String("notes").Default(""),
		field.String("created_at").Default(""),
	}
}

func (CampaignNPC) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("campaign", Campaign.Type).Ref("campaign_npcs").Field("campaign_id").Unique().Required(),
		edge.From("npc", NPC.Type).Ref("campaign_npcs").Field("npc_id").Unique().Required(),
	}
}

func (CampaignNPC) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("campaign_id"),
		index.Fields("npc_id"),
		index.Fields("campaign_id", "npc_id").Unique(),
	}
}
