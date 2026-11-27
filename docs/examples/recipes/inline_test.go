package recipes

import (
	"github.com/CellsWeb/crpc-go/v2/pkg/schema"
	"testing"
)

func TestGuideSchemaExample(t *testing.T) {
	input := schema.Object(map[string]*schema.SchemaRule{"name": schema.String().Min(1).Max(60), "age": schema.Optional(schema.Integer().MinValue(0).MaxValue(150)), "emails": schema.Array(schema.String().Email()).Min(1)})
	problems := schema.Validate(input, map[string]any{"name": "Ada", "emails": []string{"ada@example.com"}}, "")
	if len(problems) != 0 {
		t.Fatal(problems)
	}
}
