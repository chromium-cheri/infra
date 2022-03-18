// Copyright 2022 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package main inplements the test_libs_service.proto (see proto for details)
package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/ioutil"
	"log"
	"net"
	"net/http"
	"strings"
	"time"

	"github.com/docker/docker/api/types"
	"github.com/docker/docker/api/types/container"
	"github.com/docker/docker/client"
	"github.com/docker/go-connections/nat"
	"google.golang.org/grpc"

	pb "go.chromium.org/chromiumos/config/go/test/api"
)

const (
	connectionTimeout = 10 // How many seconds to wait for a docker container to load.
)

// TestLibsServer represents a Test Libs Service Server.
type TestLibsServer struct {
	port      string
	listener  *net.Listener
	server    *grpc.Server
	logger    *log.Logger
	libsList  []*LibReg              // List of all registered libs.
	running   map[string]*RunningLib // Map of running libs indexed by id.
	dockerCli *client.Client
}

// RunningLib represents a running docker container.
type RunningLib struct {
	info     *LibReg // Info as provided by the registration.
	id       string  // Subset of the full docker id used for local identification.
	logger   *log.Logger
	dockerID string // Docker id.
	port     string // Port through which to contact this container.
}

// newRunningLib starts a new docker container from the given info, and ensures
// that it is up and running.
func (s *TestLibsServer) newRunningLib(ctx context.Context, info *LibReg) (*RunningLib, error) {
	s.logger.Println("Load request for", info.Name)

	// Create container struct which maps this lib's port to a
	// to-be-assigned port on the host machine.
	dockerPort, err := nat.NewPort("tcp", info.Port)
	if err != nil {
		return nil, errors.New("unable to get lib port")
	}
	hostBinding := nat.PortBinding{
		HostIP:   "0.0.0.0",
		HostPort: "0",
	}
	portBindings := nat.PortMap{
		dockerPort: []nat.PortBinding{hostBinding},
	}
	exposedPorts := nat.PortSet{
		dockerPort: struct{}{},
	}

	cont, err := s.dockerCli.ContainerCreate(
		ctx,
		&container.Config{
			Image:        info.Image,
			ExposedPorts: exposedPorts,
		},
		&container.HostConfig{
			PortBindings: portBindings,
			AutoRemove:   true, // Enable ephemeral container.
		},
		nil, // network.NetworkingConfig
		nil, // v1.Platform
		"",  // Name (use randomly assigned name)
	)
	if err != nil {
		s.logger.Println("Failed container parameters:")
		s.logger.Println(info.Image)
		s.logger.Println(exposedPorts)
		s.logger.Println(portBindings)
		return nil, fmt.Errorf("could not create container: %s", err)
	}

	// Start container.
	err = s.dockerCli.ContainerStart(ctx, cont.ID, types.ContainerStartOptions{})
	if err != nil {
		return nil, fmt.Errorf("could not start container: %s", err)
	}

	// Get running container info and determine assigned port.
	contInfo, err := s.dockerCli.ContainerInspect(ctx, cont.ID)
	if err != nil {
		s.killFromID(ctx, cont.ID)
		return nil, fmt.Errorf("could not get container info: %s", err)
	}
	binding, ok := contInfo.NetworkSettings.Ports[dockerPort]
	if !ok {
		s.killFromID(ctx, cont.ID)
		return nil, errors.New("expected port was not mapped in lib container")
	}
	if len(binding) != 1 {
		s.killFromID(ctx, cont.ID)
		s.dockerCli.ContainerKill(ctx, cont.ID, "")
		return nil, fmt.Errorf("found invalid port bindings: %s", binding)
	}
	port := binding[0].HostPort

	// Store the information about the running container.
	rl := &RunningLib{
		id:       cont.ID[:10],
		info:     info,
		logger:   s.logger,
		dockerID: cont.ID,
		port:     port,
	}
	s.running[rl.id] = rl

	// Attempt to run a command on the service and poll for response.
	ticker := time.NewTicker(1 * time.Second)
	lastErr := error(nil)
poll:
	for {
		select {
		case <-time.After(connectionTimeout * time.Second):
			s.killFromID(ctx, rl.id)
			ticker.Stop()
			return nil, fmt.Errorf("could not ping lib %s: %s", rl.info.Name, lastErr)
		case <-ticker.C:
			resp, err := rl.Run(ctx, info.Ping, "")
			if resp != nil && err == nil {
				ticker.Stop()
				break poll
			}
			s.logger.Printf("Failed poll!")
			s.logger.Printf(string(resp))
			lastErr = err
		}
	}

	s.logger.Printf("Finished startup of %s (%s) on port %s\n", rl.info.Name, rl.id, rl.port)
	return rl, nil
}

// Run runs the given command on this docker container.
func (l *RunningLib) Run(ctx context.Context, cmd string, args string) ([]byte, error) {
	var resp *http.Response
	var err error
	if args != "" {
		resp, err = http.Get(fmt.Sprintf("http://localhost:%s/%s", l.port, cmd))
	} else {
		resp, err = http.Post(fmt.Sprintf("http://localhost:%s/%s", l.port, cmd), "application/json", strings.NewReader(args))
	}
	if err != nil {
		return nil, err
	}
	if resp.Body != nil {
		defer resp.Body.Close()
	}
	out, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	return out, nil
}

//NewTestLibsServer creates a new server to listen to rpc requests.
func NewTestLibsServer(libsListFilepath, port string, logger *log.Logger) (*TestLibsServer, error) {
	dockerCli, err := client.NewClientWithOpts(client.WithAPIVersionNegotiation())
	if err != nil {
		logger.Println("Could not run docker:", err)
		return nil, err
	}

	// Load pre-computed list of registered libs.
	bytes, err := ioutil.ReadFile(libsListFilepath)
	if err != nil {
		logger.Println("Could not read in registered libs:", err)
		return nil, err
	}
	var libsList []*LibReg
	err = json.Unmarshal(bytes, &libsList)
	if err != nil {
		logger.Println("Could not parse registered libs:", err)
		return nil, err
	}

	s := &TestLibsServer{
		port:      port,
		logger:    logger,
		running:   make(map[string]*RunningLib),
		dockerCli: dockerCli,
		libsList:  libsList,
	}

	logger.Println("Successfully created TestLibsServer")
	return s, nil
}

// Serve creates and runs a grpc server with predefined parameters.
func (s *TestLibsServer) Serve() error {
	l, err := net.Listen("tcp", fmt.Sprintf(":%s", s.port))
	if err != nil {
		log.Fatalln(err)
	}
	s.listener = &l

	if s.server != nil {
		s.server.Stop()
	}
	server := grpc.NewServer()
	pb.RegisterTestLibsServiceServer(server, s)
	s.server = server

	s.logger.Println("Running TestLibsServer on port", s.port)
	return server.Serve(*s.listener)
}

// Stop stops a Test Libs Server, including killing all running docker containers.
func (s *TestLibsServer) Stop(ctx context.Context) {
	for id := range s.running {
		s.killFromID(ctx, id)
		defer delete(s.running, id)
	}

	s.listener = nil
	if s.server != nil {
		s.server.Stop()
		s.server = nil
	}

	s.logger.Println("TestLibsServer has been stopped.")
}

// StartLib takes in a request and starts the given library.
func (s *TestLibsServer) StartLib(ctx context.Context, req *pb.GetLibRequest) (*pb.GetLibResponse, error) {
	s.logger.Println("Received start request", req.Name, req.Version)

	for _, lInfo := range s.libsList {
		if lInfo.Name == req.Name {
			rl, err := s.newRunningLib(ctx, lInfo)
			if err != nil {
				s.logger.Println("Startup error:", err)
				return getFailure(pb.GetLibFailure_REASON_CONTAINER_START_ERROR), err
			}
			return getSuccess(rl.id, rl.port), nil
		}
	}
	return getFailure(pb.GetLibFailure_REASON_UNREGISTERED_LIB), errors.New("could not find library to load")
}

// FindLib takes in a request and looks up the given library (or starts one if
// it is not already running).
func (s *TestLibsServer) FindLib(ctx context.Context, req *pb.GetLibRequest) (*pb.GetLibResponse, error) {
	s.logger.Println("Received find request", req.Name, req.Version)

	for _, r := range s.running {
		if r.info.Name == req.Name {
			return getSuccess(r.id, r.port), nil
		}
	}
	return s.StartLib(ctx, req)
}

func (s *TestLibsServer) killFromID(ctx context.Context, id string) {
	s.dockerCli.ContainerKill(ctx, id, "")
	if _, ok := s.running[id]; ok {
		delete(s.running, id)
	}
}

// KillLib handles a KillLibRequest to stop the given library.
func (s *TestLibsServer) KillLib(ctx context.Context, req *pb.KillLibRequest) (*pb.KillLibResponse, error) {
	s.logger.Println("Kill request", req.Id)

	lib, ok := s.running[req.Id]
	if ok {
		s.killFromID(ctx, lib.dockerID)
	}

	response := &pb.KillLibResponse{}
	return response, nil
}
