package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
)

type Libro struct{ ent.Schema }

func (Libro) Fields() []ent.Field {
	return []ent.Field{field.String("titulo"), field.Int("precio").Positive()}
}

func (Libro) Edges() []ent.Edge {
	return []ent.Edge{edge.From("autor", Autor.Type).Ref("libros").Unique()}
}
