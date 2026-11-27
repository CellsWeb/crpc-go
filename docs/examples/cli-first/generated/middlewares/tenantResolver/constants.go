package tenantresolver

import "github.com/CellsWeb/crpc-go/v2/pkg/schema"

type Options struct {
	// Add custom middleware options here
}

var OptionsSchema = schema.Object(map[string]*schema.SchemaRule{
	// Add configurable options schema here
})

var HeadersSchema = schema.Object(map[string]*schema.SchemaRule{
	// Add required HTTP headers schema here
})
