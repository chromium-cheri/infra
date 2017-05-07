package frontend

import (
	"fmt"
	"strings"

	"github.com/luci/gae/service/datastore"
)

type builderID struct {
	Master  string
	Builder string
}

func (b *builderID) ToProperty() (datastore.Property, error) {
	return datastore.MkProperty(b.Master + ":" + b.Builder), nil
}

func (b *builderID) FromProperty(p datastore.Property) error {
	if p.Type() != datastore.PTString {
		return fmt.Errorf("not a string")
	}
	parts := strings.SplitN(p.Value().(string), ":", 2)
	if len(parts) != 2 {
		return fmt.Errorf("no colon")
	}

	b.Master = parts[0]
	b.Builder = parts[1]
	return nil
}

type builder struct {
	Kind string    `gae:"$kind,Builder"`
	ID   builderID `gae:"$id"`

	TBD string
}
