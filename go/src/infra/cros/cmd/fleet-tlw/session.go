// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

import (
	"context"
	"net"
	"sync"
	"time"

	"github.com/google/uuid"
	"go.chromium.org/chromiumos/config/go/api/test/tls"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/emptypb"
	"google.golang.org/protobuf/types/known/timestamppb"

	"infra/cros/fleet/access"
)

// A sessionContext wraps a session struct with the cancellation context.
// A sessionContext struct is safe to copy.
type sessionContext struct {
	ctx         context.Context
	cancelFunc  context.CancelFunc
	cancelTimer *time.Timer
	session
}

// A session contains the data needed to track a session.
// A session struct is safe to copy.
type session struct {
	listener   net.Listener
	tlwServer  *grpc.Server
	expiration time.Time
}

// toProto converts the internal session representation to the public
// protobuf representation.
func (s session) toProto(name string) *access.Session {
	return &access.Session{
		Name:           name,
		TlwAddress:     s.listener.Addr().String(),
		ExpirationTime: timestamppb.New(s.expiration),
	}
}

type sessionServer struct {
	access.UnimplementedFleetServer
	wg sync.WaitGroup
	mu sync.Mutex
	// sessions intentionally doesn't use pointers to make
	// concurrent ownership easier to reason about.
	sessions map[string]sessionContext
}

func newSessionServer() *sessionServer {
	return &sessionServer{
		sessions: make(map[string]sessionContext),
	}
}

// CreateSession implements access.FleetServer.
func (s *sessionServer) CreateSession(ctx context.Context, req *access.CreateSessionRequest) (*access.Session, error) {
	reqSes := req.GetSession()
	expire := reqSes.GetExpirationTime().AsTime()
	if !validExpiration(expire) {
		return nil, status.Errorf(codes.InvalidArgument, "expiration time %s too soon", expire)
	}
	l, err := net.Listen("tcp", "0.0.0.0:0")
	if err != nil {
		return nil, status.Errorf(codes.FailedPrecondition, err.Error())
	}
	tlw := newTLWServer()
	// This goroutine is stopped by the session cancellation that
	// is set up below.
	go tlw.Serve(l)
	sc := s.setupSessionContext(session{
		listener:   l,
		tlwServer:  tlw,
		expiration: expire,
	})
	name := "sessions/" + uuid.New().String()
	s.mu.Lock()
	s.sessions[name] = sc
	s.mu.Unlock()
	return sc.toProto(name), nil
}

// setupSessionContext sets up the cancellation context for a new session.
func (s *sessionServer) setupSessionContext(ses session) sessionContext {
	sc := sessionContext{session: ses}
	sc.ctx, sc.cancelFunc = context.WithCancel(context.Background())
	sc.cancelTimer = time.NewTimer(ses.expiration.Sub(time.Now()))
	s.wg.Add(1)
	go func() {
		defer s.wg.Done()
		select {
		case <-sc.ctx.Done():
		case <-sc.cancelTimer.C:
		}
		sc.tlwServer.Stop()
		sc.cancelFunc()
		sc.cancelTimer.Stop()
	}()
	return sc
}

// GetSession implements access.FleetServer.
func (s *sessionServer) GetSession(ctx context.Context, req *access.GetSessionRequest) (*access.Session, error) {
	name := req.GetName()
	s.mu.Lock()
	sc, ok := s.sessions[name]
	s.mu.Unlock()
	if !ok {
		return nil, status.Errorf(codes.NotFound, "no session named %s", name)
	}
	return sc.toProto(name), nil
}

// UpdateSession implements access.FleetServer.
func (s *sessionServer) UpdateSession(ctx context.Context, req *access.UpdateSessionRequest) (*access.Session, error) {
	ses := req.GetSession()
	name := ses.GetName()
	s.mu.Lock()
	defer s.mu.Unlock()
	sc, ok := s.sessions[name]
	if !ok {
		return nil, status.Errorf(codes.NotFound, "no session named %s", name)
	}
	var (
		badPaths    []string
		updateTimer bool
	)
	for _, p := range req.GetUpdateMask().GetPaths() {
		switch p {
		case "expiration_time":
			expire := ses.GetExpirationTime().AsTime()
			if !validExpiration(expire) {
				return nil, status.Errorf(codes.InvalidArgument, "expiration time %s too soon", expire)
			}
			sc.expiration = expire
			// We can't update the timer until we are sure
			// there are no errors, so we set a flag for
			// later.
			updateTimer = true
		default:
			badPaths = append(badPaths)
		}
	}
	if len(badPaths) > 0 {
		return nil, status.Errorf(codes.InvalidArgument, "bad update_mask paths: %v", badPaths)
	}
	if updateTimer {
		if !sc.cancelTimer.Stop() {
			return nil, status.Errorf(codes.Aborted, "session already expired")
		}
		sc.cancelTimer.Reset(sc.expiration.Sub(time.Now()))
	}
	s.sessions[name] = sc
	return sc.toProto(name), nil
}

// DeleteSession implements access.FleetServer.
func (s *sessionServer) DeleteSession(ctx context.Context, req *access.DeleteSessionRequest) (*emptypb.Empty, error) {
	name := req.GetName()
	s.mu.Lock()
	sc, ok := s.sessions[name]
	delete(s.sessions, name)
	s.mu.Unlock()
	if !ok {
		return nil, status.Errorf(codes.NotFound, "no session named %s", name)
	}
	sc.cancelFunc()
	return &emptypb.Empty{}, nil
}

// validExpiration returns whether the time is a valid expiration time.
// A time is invalid if it's too soon.
func validExpiration(t time.Time) bool {
	return t.After(time.Now().Add(5 * time.Second))
}

func newTLWServer() *grpc.Server {
	s := grpc.NewServer()
	tls.RegisterWiringServer(s, &server{})
	return s
}
