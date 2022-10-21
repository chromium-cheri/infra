package nlytesyncer

// OData represents the structure returned from an OData query.
type OData struct {
	Context  string           `json:"@odata.context,omitempty"`
	Count    int              `json:"@odata.count,omitempty"`
	Records  []map[string]any `json:"value,omitempty"`
	NextLink string           `json:"@odata.nextLink,omitempty"`
}

// Asset represents the structure of an entry in Nlyte.
type Asset struct {
	AssetID   int
	AssetType string
}
