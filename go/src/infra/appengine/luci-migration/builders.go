package frontend

type builder struct {
	Kind string `gae:"$kind,Builder"`
	ID   string `gae:"$id"`

	TBD string
}

func builderID(master, builder string) string {
	return master + ":" + builder
}
