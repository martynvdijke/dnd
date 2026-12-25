package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

// CampaignTodo is a shared TODO item belonging to a campaign.
type CampaignTodo struct {
	ent.Schema
}

func (CampaignTodo) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id"),
		field.Int64("campaign_id"),
		field.String("title"),
		field.String("notes").Default(""),
		field.Bool("is_done").Default(false),
		field.String("due_date").Default(""),
		field.Int("sort_order").Default(0),
		field.String("created_at").Default(""),
		field.String("updated_at").Default(""),
	}
}

func (CampaignTodo) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("campaign", Campaign.Type).Ref("campaign_todos").Field("campaign_id").Unique().Required(),
	}
}

func (CampaignTodo) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("campaign_id"),
	}
}
