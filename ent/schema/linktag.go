package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

// LinkTag holds the schema definition for the LinkTag entity.
type LinkTag struct {
	ent.Schema
}

// Fields of the LinkTag.
func (LinkTag) Fields() []ent.Field {
	return []ent.Field{
		field.Int("id").
			StorageKey("id"),
		field.Int("link_id"),
		field.Int("tag_id"),
		field.Time("created_at").
			Default(time.Now).
			Immutable(),
	}
}

// Edges of the LinkTag.
func (LinkTag) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("link", Link.Type).
			Ref("link_tags").
			Field("link_id").
			Required().
			Unique(),
		edge.From("tag", Tag.Type).
			Ref("link_tags").
			Field("tag_id").
			Required().
			Unique(),
	}
}

// Indexes of the LinkTag.
func (LinkTag) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("link_id", "tag_id").
			Unique(),
		index.Fields("link_id"),
		index.Fields("tag_id"),
	}
}