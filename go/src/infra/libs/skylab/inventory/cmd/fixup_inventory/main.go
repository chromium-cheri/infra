package main

import (
	"flag"
	"log"

	"infra/libs/skylab/inventory"
)

type flags struct {
	InventoryDir string
}

func main() {
	f := flags{}
	flag.StringVar(&f.InventoryDir, "datadir", "", "Path to the inventory directory")
	flag.Parse()

	l, err := inventory.LoadLab(f.InventoryDir)
	if err != nil {
		log.Fatalf("fixup inventory: %+v", err)
	}

	for _, d := range l.Duts {
		removeCr50Label(d)
	}

	if err := inventory.WriteLab(l, f.InventoryDir); err != nil {
		log.Fatalf("fixup inventory: %+v", err)
	}

	i, err := inventory.LoadInfrastructure(f.InventoryDir)
	if err != nil {
		log.Fatalf("fixup inventory: %+v", err)
	}
	if err := inventory.WriteInfrastructure(i, f.InventoryDir); err != nil {
		log.Fatalf("fixup inventory: %+v", err)
	}

	log.Printf("fixup inventory: all done")
}

func removeCr50Label(d *inventory.DeviceUnderTest) {
	l := d.GetCommon().GetLabels()
	if l == nil {
		return
	}
	l.Cr50Phase = nil
}
