package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
)

type Autor struct{ ent.Schema }

func (Autor) Fields() []ent.Field {
	return []ent.Field{field.String("nombre").NotEmpty()}
}

func (Autor) Edges() []ent.Edge {
	return []ent.Edge{edge.To("libros", Libro.Type)}
}
