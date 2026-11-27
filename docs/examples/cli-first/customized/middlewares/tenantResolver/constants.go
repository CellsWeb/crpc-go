package tenantresolver

import "github.com/CellsWeb/crpc-go/v2/pkg/schema"

type Output struct{ ID string }

var OptionsSchema = schema.Object(map[string]*schema.SchemaRule{"fallbackTenant": schema.Optional(schema.String())})
var HeadersSchema = schema.Object(map[string]*schema.SchemaRule{"x-tenant-id": schema.Optional(schema.String())})
