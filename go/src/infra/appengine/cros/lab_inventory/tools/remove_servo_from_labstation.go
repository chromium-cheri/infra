package main

import (
	"context"
	"encoding/base64"
	"fmt"
	"log"
	"os"
	"time"

	"cloud.google.com/go/datastore"
	"github.com/golang/protobuf/proto"

	"go.chromium.org/chromiumos/infra/proto/go/lab"
	mydatastore "infra/libs/cros/lab_inventory/datastore"
)

func main() {
	fmt.Println("Usage: <cmd> <project-id> <labstation> <servo sn>")
	ctx := context.Background()

	// Set your Google Cloud Platform project ID.
	projectID := os.Args[1]

	labstation := os.Args[2]
	servoSN := os.Args[3]

	// Creates a client.
	client, err := datastore.NewClient(ctx, projectID)
	if err != nil {
		log.Fatalf("Failed to create client: %v", err)
	}

	// Sets the kind for the new entity.
	kind := "Device"
	// Creates a Key instance.
	//labstationKey := datastore.NameKey(kind, labstation, nil)

	var labstationEntities []mydatastore.DeviceEntity
	q := datastore.NewQuery(kind).Filter("Hostname=", labstation)
	keys, err := client.GetAll(ctx, q, &labstationEntities)
	_ = keys
	if err != nil {
		log.Fatalf("Failed to get labstation: %v", err)
	}

	if l := len(labstationEntities); l > 1 {
		log.Fatalf("%d labstations returned", l)
	}
	var crosDev lab.ChromeOSDevice
	e := labstationEntities[0]
	fmt.Printf("%s\n", base64.StdEncoding.EncodeToString(e.LabConfig))
	fmt.Printf("%s\n", e.ID)
	if err := proto.Unmarshal(e.LabConfig, &crosDev); err != nil {
		log.Fatalf("unmarshal labstation message")
	}

	log.Printf("Servos was")
	var newServos []*lab.Servo
	found := false
	for _, servo := range crosDev.GetLabstation().GetServos() {
		if servo.GetServoSerial() != servoSN {
			newServos = append(newServos, servo)
			fmt.Printf("%v\n", servo)
		} else {
			fmt.Printf("%v <===== TO BE REMOVED\n", servo)
			found = true
		}
	}
	if !found {
		log.Fatalf("not found")
	}

	now := time.Now().UTC()
	crosDev.GetLabstation().Servos = newServos
	newConfig, err := proto.Marshal(&crosDev)
	if err != nil {
		log.Fatalf("marshal the labstation message")
	}

	e.LabConfig = newConfig
	e.Updated = now
	fmt.Printf("New Labconfig\n%s\n", base64.StdEncoding.EncodeToString(e.LabConfig))

	log.Printf("%v", keys[0])
	// FIXME: the code cannot deal with the field "ID" properly (which should be
	// the key of the entity), so the labstation entity will have an extra "ID"
	// field. The workaround is to remove the "ID" field manually from the web
	// UI.
	if _, err := client.Put(ctx, keys[0], &e); err != nil {
		log.Fatalf("save the entiry back: %s", err)
	}
	log.Printf("done\n")
}
