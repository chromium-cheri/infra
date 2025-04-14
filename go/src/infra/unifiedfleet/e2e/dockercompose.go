// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

//go:build linux && (integration || e2e)

package e2e_test

import (
	"context"
	"fmt"
	"io"
	"log"
	"os/user"
	"strconv"
	"testing"

	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/exec"
	"github.com/testcontainers/testcontainers-go/modules/compose"
	"github.com/testcontainers/testcontainers-go/wait"
)

type localUFS struct {
	comp compose.ComposeStack
	ufs  *testcontainers.DockerContainer
}

// Helper function to start the Docker Compose stack.
func newLocalUFS(t *testing.T, ctx context.Context) *localUFS {
	// t.Helper()

	composeFilePath := "./docker-compose.yml"

	composeStack, err := compose.NewDockerCompose(composeFilePath)
	if err != nil {
		t.Fatalf("failed to create compose stack: %v", err)
	}
	t.Cleanup(func() {
		if err := composeStack.Down(ctx, compose.RemoveOrphans(true)); err != nil {
			t.Fatalf("failed to tear down compose stack: %v", err)
		}
	})

	uid, gid := getCurrentUserIDs(t)
	err = composeStack.
		WaitForService("ufs-service", wait.ForListeningPort("8800/tcp")).
		// WaitForService("datastore-emulator", wait.ForListeningPort("8081/tcp")).
		WithEnv(map[string]string{"CURRENT_UID": fmt.Sprintf("%d:%d", uid, gid)}).
		Up(ctx)
	if err != nil {
		t.Fatalf("failed to start compose stack: %v", err)
	}
	ufs, err := composeStack.ServiceContainer(ctx, "ufs-service")
	if err != nil {
		t.Fatalf("failed to get UFS container: %s", err)
	}
	return &localUFS{comp: composeStack, ufs: ufs}
}

func (u *localUFS) shivas(ctx context.Context, namespace string, cmd ...string) (int, string, error) {
	fullCmd := append([]string{"/shivas"}, cmd...)
	// Important, otherwise shivas will connect to staging UFS instance.
	// FIXME(guocb): '-local' cannot appended for command like `shivas get host
	// <name>`. It must be added before the <name>.
	fullCmd = append(fullCmd, "-local")

	log.Printf("exec shivas cmd: %#v", fullCmd)
	code, reader, err := u.ufs.Exec(ctx, fullCmd, exec.WithEnv([]string{fmt.Sprintf("SHIVAS_NAMESPACE=%s", namespace)}))
	output, err := io.ReadAll(reader)
	if err != nil {
		return 0, "", fmt.Errorf("shivas exec: %w", err)
	}
	return code, string(output), nil
}

// getCurrentUserIDs returns the current user's UID and GID as integers.
// It fails the test if any errors occur.
func getCurrentUserIDs(t *testing.T) (int, int) {
	t.Helper()

	currentUser, err := user.Current()
	if err != nil {
		t.Fatalf("Error getting current user: %v", err)
	}

	userID, err := strconv.Atoi(currentUser.Uid)
	if err != nil {
		t.Fatalf("Error converting UID to integer: %v", err)
	}

	groupID, err := strconv.Atoi(currentUser.Gid)
	if err != nil {
		t.Fatalf("Error converting GID to integer: %v", err)
	}

	return userID, groupID
}
