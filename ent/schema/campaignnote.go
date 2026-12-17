package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

// CampaignNote is a shared note attached to a campaign with party/DM
// visibility, optional status tracking, and an optional loose entity link.
type CampaignNote struct {
	ent.Schema
}

func (CampaignNote) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id"),
		field.Int64("campaign_id"),
		field.String("title"),
		field.String("content").Default(""),
		field.String("visibility").Default("party"),
		field.String("status").Default("open"),
		field.String("linked_type").Default(""),
		field.Int64("linked_id").Optional().Nillable(),
		field.Int64("created_by").Default(0),
		field.String("created_at").Default(""),
		field.String("updated_at").Default(""),
	}
}

func (CampaignNote) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("campaign", Campaign.Type).Ref("notes").Field("campaign_id").Unique().Required(),
	}
}

func (CampaignNote) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("campaign_id"),
		index.Fields("visibility"),
		index.Fields("status"),
	}
}
