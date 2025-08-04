package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/field"
)

// Tasks holds the schema definition for the Tasks entity.
type Tasks struct {
	ent.Schema
}

// Fields of the Tasks.
func (Tasks) Fields() []ent.Field {
	return []ent.Field{
		field.Text("taskName"),
		field.Int("maxStreak"),
		field.Int("curStreak"),
		field.Time("lastSubmit").Optional(),
	}

}

// Edges of the Tasks.
func (Tasks) Edges() []ent.Edge {
	return nil
}
