package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

// CampaignLocationState tracks a location's relationship to a campaign
// (current travel hub, visited, planned, quest target, other).
type CampaignLocationState struct {
	ent.Schema
}

func (CampaignLocationState) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Table("campaign_locations"),
	}
}

func (CampaignLocationState) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id"),
		field.Int64("campaign_id"),
		field.Int64("location_id"),
		field.String("relationship").Default("visited"),
		field.String("notes").Default(""),
		field.Time("visited_at").Optional().Nillable(),
		field.String("created_at").Default(""),
		field.String("updated_at").Default(""),
	}
}

func (CampaignLocationState) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("campaign", Campaign.Type).Ref("location_states").Field("campaign_id").Unique().Required(),
		edge.From("location", Location.Type).Ref("campaign_location_states").Field("location_id").Unique().Required(),
	}
}

func (CampaignLocationState) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("campaign_id"),
		index.Fields("location_id"),
	}
}
