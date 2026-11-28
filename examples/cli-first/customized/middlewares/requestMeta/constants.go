package requestmeta

import "github.com/CellsWeb/crpc-go/v2/pkg/schema"

type Output struct{ Label string }

var OptionsSchema = schema.Object(map[string]*schema.SchemaRule{})
var HeadersSchema = schema.Object(map[string]*schema.SchemaRule{})
