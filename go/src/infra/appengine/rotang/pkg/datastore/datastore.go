// Package datastore implements the Storer interface using Cloud Datastore.
package datastore

import (
	"time"

	"infra/appengine/rotang"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"go.chromium.org/gae/service/datastore"
	"golang.org/x/net/context"
	"golang.org/x/oauth2"
)

const (
	rotaKind       = "DsRotaConfig"
	memberKind     = "DsMember"
	rootKind       = "DsRoot"
	root           = "root"
	shiftEntryKind = "DsShiftEntry"
	shiftKind      = "DsShifts"
)

// DsRoot identifies the root of the Rota datastore.
type DsRoot struct {
	ID string `gae:"$id"`
}

// DsRotaConfig is used to store a RotaConfiguration in Datastore.
type DsRotaConfig struct {
	Key     *datastore.Key `gae:"$parent"`
	ID      string         `gae:"$id"`
	Cfg     rotang.Config
	Members []rotang.ShiftMember
}

// DsMember is used to store a rotang.Member in Datastore.
type DsMember struct {
	Key    *datastore.Key `gae:"$parent"`
	Email  string         `gae:"$id"`
	Member rotang.Member
	TZ     string
}

// DsToken represents a Oauth2 token.
type DsToken struct {
	Key   *datastore.Key `gae:"$parent"`
	Email string         `gae:"$id"`
	Token oauth2.Token
}

// DsShifts is the parent entry used for DsShiftEntry.
type DsShifts struct {
	Key  *datastore.Key `gae:"$parent"`
	Name string         `gae:"$id"`
}

// DsShiftEntry represents a single shift entry.
type DsShiftEntry struct {
	Key       *datastore.Key `gae:"$parent"`
	Name      string
	ID        int `gae:"$id"`
	StartTime time.Time
	EndTime   time.Time
	OnCall    []rotang.ShiftMember
	Comment   string
}

// _ make sure Store confirms with the Storer and TokenStore interfaces.
var (
	_ rotang.ConfigStorer = &Store{}
	_ rotang.MemberStorer = &Store{}
	_ rotang.ShiftStorer  = &Store{}
)

// Store represents a datatore entity.
type Store struct {
}

func rootKey(ctx context.Context) *datastore.Key {
	return datastore.NewKey(ctx, rootKind, root, 0, datastore.KeyForObj(ctx, &DsRoot{ID: root}))
}

// New creates a new Datastore backed store.
func New(ctx context.Context) (*Store, error) {
	root := &DsRoot{
		ID: root,
	}
	if err := datastore.RunInTransaction(ctx, func(ctx context.Context) error {
		if err := datastore.Get(ctx, root); err != nil {
			if err == datastore.ErrNoSuchEntity {
				return datastore.Put(ctx, root)
			}
			return err
		}
		return nil
	}, nil); err != nil {
		return nil, err
	}
	return &Store{}, nil
}

// Member fetches the matching Member from datastore.
func (s *Store) Member(ctx context.Context, email string) (*rotang.Member, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	if email == "" {
		return nil, status.Errorf(codes.InvalidArgument, "email needs to be set")
	}
	dsMember := &DsMember{
		Key:   rootKey(ctx),
		Email: email,
	}
	if err := datastore.Get(ctx, dsMember); err != nil {
		if err == datastore.ErrNoSuchEntity {
			return nil, status.Errorf(codes.NotFound, "member not found")
		}
		return nil, err
	}
	m, err := convertMembers([]DsMember{
		*dsMember,
	})
	if err != nil {
		return nil, err
	}
	if len(m) != 1 {
		return nil, status.Errorf(codes.NotFound, "wrong number of members returned from datastore")
	}
	member := m[0]
	return &member, nil
}

// CreateMember stores a new member in datastore.
func (s *Store) CreateMember(ctx context.Context, member *rotang.Member) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if member.Email == "" {
		return status.Errorf(codes.InvalidArgument, "Email must be set")
	}
	dsMember := DsMember{
		Key:    rootKey(ctx),
		Email:  member.Email,
		Member: *member,
		TZ:     member.TZ.String(),
	}

	return datastore.RunInTransaction(ctx, func(ctx context.Context) error {

		if err := datastore.Get(ctx, &dsMember); err != datastore.ErrNoSuchEntity {
			if err != nil {
				return err
			}
			return status.Errorf(codes.AlreadyExists, "member key: %q already exist", member.Email)
		}
		return datastore.Put(ctx, &dsMember)
	}, nil)
}

// DeleteMember deletes a member from datastore.
func (s *Store) DeleteMember(ctx context.Context, email string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	return datastore.Delete(ctx, &DsMember{
		Key:   rootKey(ctx),
		Email: email,
	})
}

// UpdateMember updates an existing member.
func (s *Store) UpdateMember(ctx context.Context, member *rotang.Member) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if member.Email == "" {
		return status.Errorf(codes.InvalidArgument, "member Email must be set")
	}
	dsMember := DsMember{
		Key:   rootKey(ctx),
		Email: member.Email,
	}
	return datastore.RunInTransaction(ctx, func(ctx context.Context) error {
		if err := datastore.Get(ctx, &dsMember); err != nil {
			if err == datastore.ErrNoSuchEntity {
				return status.Errorf(codes.NotFound, "member: %q not found", dsMember.Email)
			}
			return err
		}
		return datastore.Put(ctx, &DsMember{
			Key:    rootKey(ctx),
			Email:  member.Email,
			Member: *member,
			TZ:     member.TZ.String(),
		})
	}, nil)
}

func convertMembers(dsMembers []DsMember) ([]rotang.Member, error) {
	var members []rotang.Member
	for _, m := range dsMembers {
		loc, err := time.LoadLocation(m.TZ)
		if err != nil {
			return nil, err
		}
		m.Member.TZ = *loc
		members = append(members, m.Member)
	}
	return members, nil
}

// AddShifts adds shift entries.
func (s *Store) AddShifts(ctx context.Context, rota string, entries []rotang.ShiftEntry) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	dsShifts := &DsShifts{
		Key:  rootKey(ctx),
		Name: rota,
	}
	dsRota := &DsRotaConfig{
		Key: rootKey(ctx),
		ID:  rota,
	}

	return datastore.RunInTransaction(ctx, func(ctx context.Context) error {
		if err := datastore.Get(ctx, dsRota); err != nil {
			return err
		}
		memberSet := make(map[string]struct{})
		for _, m := range dsRota.Members {
			memberSet[m.Email] = struct{}{}
		}

		if err := datastore.Get(ctx, dsShifts); err != nil {
			if err == datastore.ErrNoSuchEntity {
				if err := datastore.Put(ctx, dsShifts); err != nil {
					return err
				}
			}
		}

		current, err := s.AllShifts(ctx, rota)
		if err != nil && status.Code(err) != codes.NotFound {
			return err
		}
		shiftSet := make(map[int64]struct{})
		for _, e := range current {
			shiftSet[e.StartTime.Unix()] = struct{}{}
		}

		for _, e := range entries {
			if _, ok := shiftSet[e.StartTime.Unix()]; ok {
				return status.Errorf(codes.AlreadyExists, "shift already exists at time: %v", e.StartTime)
			}
			for _, o := range e.OnCall {
				if _, ok := memberSet[o.Email]; !ok {
					return status.Errorf(codes.NotFound, "shift member: %q not a member of rota: %q", o.Email, rota)
				}

			}
			shiftEntry := &DsShiftEntry{
				Key:       datastore.NewKey(ctx, shiftKind, rota, 0, datastore.KeyForObj(ctx, dsShifts)),
				Name:      e.Name,
				StartTime: e.StartTime.UTC(),
				EndTime:   e.EndTime.UTC(),
				Comment:   e.Comment,
				OnCall:    e.OnCall,
			}
			if err := datastore.Put(ctx, shiftEntry); err != nil {
				return err
			}
			shiftSet[e.StartTime.Unix()] = struct{}{}
		}
		return nil
	}, nil)
}

// DeleteShift deletes the identified shift.
func (s *Store) DeleteShift(ctx context.Context, rota string, start time.Time) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	queryShift := datastore.NewQuery(shiftEntryKind).Eq("StartTime", start.UTC()).Ancestor(datastore.KeyForObj(ctx, &DsShifts{
		Key:  rootKey(ctx),
		Name: rota,
	}))
	var dsEntries []DsShiftEntry
	if err := datastore.GetAll(ctx, queryShift, &dsEntries); err != nil {
		return err
	}
	if len(dsEntries) != 1 {
		return status.Errorf(codes.NotFound, "shift entry for time: %v, not found", start)
	}

	return nil
}

// UpdateShift updates the information in the identified shift.
func (s *Store) UpdateShift(ctx context.Context, rota string, shift *rotang.ShiftEntry) error {
	return nil
}

// AllShifts fetches all shifts from rota.
func (s *Store) AllShifts(ctx context.Context, rota string) ([]rotang.ShiftEntry, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	dsShifts := DsShifts{
		Key:  rootKey(ctx),
		Name: rota,
	}
	if err := datastore.Get(ctx, &dsShifts); err != nil {
		if err == datastore.ErrNoSuchEntity {
			return nil, status.Errorf(codes.NotFound, "shifts not found")
		}
		return nil, err
	}
	queryShifts := datastore.NewQuery(shiftEntryKind).Ancestor(datastore.KeyForObj(ctx, &DsShifts{
		Key:  rootKey(ctx),
		Name: rota,
	}))
	var dsEntries []DsShiftEntry
	if err := datastore.GetAll(ctx, queryShifts, &dsEntries); err != nil {
		return nil, err
	}

	var shifts []rotang.ShiftEntry
	for _, shift := range dsEntries {
		shifts = append(shifts, rotang.ShiftEntry{
			Name:      shift.Name,
			StartTime: shift.StartTime,
			EndTime:   shift.EndTime,
			Comment:   shift.Comment,
			OnCall:    shift.OnCall,
		})
	}

	return shifts, nil
}

// Shift returns the requested shift.
func (s *Store) Shift(ctx context.Context, start time.Time) (*rotang.ShiftEntry, error) {
	return nil, nil
}

// DeleteAllShifts deletes all shifts from the specified rota.
func (s *Store) DeleteAllShifts(ctx context.Context, rota string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	shiftKey, err := datastore.KeyForObjErr(ctx, &DsShifts{
		Key:  rootKey(ctx),
		Name: rota,
	})
	if err != nil {
		return err
	}
	var shifts []DsShiftEntry
	if err := datastore.GetAll(ctx, datastore.NewQuery(shiftEntryKind).Ancestor(shiftKey), &shifts); err != nil {
		return err
	}

	return datastore.Delete(ctx, shifts, &DsShifts{
		Key:  rootKey(ctx),
		Name: rota,
	})
}

// CreateRotaConfig stores a rotang.Configuration in Datastore.
func (s *Store) CreateRotaConfig(ctx context.Context, rotation *rotang.Configuration) error {
	// The datastore doesn't seem to check the context so might as well do it here.
	if err := ctx.Err(); err != nil {
		return err
	}

	if rotation == nil {
		return status.Errorf(codes.InvalidArgument, "rotation can not be nil")
	}

	rotation.Config.Shifts.StartTime = rotation.Config.Shifts.StartTime.UTC()

	cfg := DsRotaConfig{
		Key:     rootKey(ctx),
		ID:      rotation.Config.Name,
		Cfg:     rotation.Config,
		Members: rotation.Members,
	}

	return datastore.RunInTransaction(ctx, func(ctx context.Context) error {
		for _, m := range rotation.Members {
			if _, err := s.Member(ctx, m.Email); err != nil {
				return err
			}
		}

		if err := datastore.Get(ctx, &cfg); err != nil {
			if err == datastore.ErrNoSuchEntity {
				return datastore.Put(ctx, &DsRotaConfig{
					Key:     rootKey(ctx),
					ID:      rotation.Config.Name,
					Cfg:     rotation.Config,
					Members: rotation.Members,
				})
			}
		}
		return status.Errorf(codes.AlreadyExists, "rota already exists")
	}, nil)
}

// UpdateRotaConfig updates an existing Configuration entry.
func (s *Store) UpdateRotaConfig(ctx context.Context, rotation *rotang.Configuration) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	rotation.Config.Shifts.StartTime = rotation.Config.Shifts.StartTime.UTC()

	cfg := DsRotaConfig{
		Key: rootKey(ctx),
		ID:  rotation.Config.Name,
	}

	return datastore.RunInTransaction(ctx, func(ctx context.Context) error {
		if err := datastore.Get(ctx, &cfg); err != nil {
			return err
		}
		return datastore.Put(ctx, &DsRotaConfig{
			Key:     rootKey(ctx),
			ID:      rotation.Config.Name,
			Cfg:     rotation.Config,
			Members: rotation.Members,
		})
	}, nil)

}

// MemberOf returns the rotas the specified email is a member of.
func (s *Store) MemberOf(ctx context.Context, email string) ([]string, error) {
	cs, err := s.RotaConfig(ctx, "")
	if err != nil {
		return nil, err
	}
	var res []string
	for _, cfg := range cs {
		for _, m := range cfg.Members {
			if m.Email == email {
				res = append(res, cfg.Config.Name)
				break
			}
		}
	}
	return res, nil
}

// RotaConfig fetches the Rota specified in `name`. If name is left empty all the rotas in store is returned.
func (s *Store) RotaConfig(ctx context.Context, name string) ([]*rotang.Configuration, error) {
	// The datastore doesn't seem to check the context so migh as well do it here.
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	var rotas []DsRotaConfig
	if name == "" {
		rotas = []DsRotaConfig{}
		query := datastore.NewQuery(rotaKind)
		if err := datastore.GetAll(ctx, query, &rotas); err != nil {
			return nil, err
		}
		if len(rotas) < 1 {
			return nil, status.Errorf(codes.NotFound, "no rotas found in Datastore")
		}
	}
	if len(rotas) < 1 {
		r := DsRotaConfig{
			Key: rootKey(ctx),
			ID:  name,
		}
		if err := datastore.Get(ctx, &r); err != nil {
			return nil, err
		}
		rotas = append(rotas, r)
	}

	var res []*rotang.Configuration
	for _, rotaCfg := range rotas {
		res = append(res, &rotang.Configuration{
			Config:  rotaCfg.Cfg,
			Members: rotaCfg.Members,
		})
	}
	return res, nil
}

// DeleteRotaConfig deletes the named rota.
func (s *Store) DeleteRotaConfig(ctx context.Context, name string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	key, err := datastore.KeyForObjErr(ctx, &DsRotaConfig{
		Key: rootKey(ctx),
		ID:  name,
	})
	if err != nil {
		return err
	}
	var children []DsMember
	if err := datastore.GetAll(ctx, datastore.NewQuery(memberKind).Ancestor(key), &children); err != nil {
		return err
	}
	return datastore.Delete(ctx, &DsRotaConfig{
		Key: rootKey(ctx),
		ID:  name,
	}, children)
}

// AddRotaMember adds a members to the specified rota.
func (s *Store) AddRotaMember(ctx context.Context, rota string, member *rotang.ShiftMember) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	if _, err := s.Member(ctx, member.Email); err != nil {
		return err
	}

	cfg := DsRotaConfig{
		Key: rootKey(ctx),
		ID:  rota,
	}

	return datastore.RunInTransaction(ctx, func(ctx context.Context) error {
		if err := datastore.Get(ctx, &cfg); err != nil {
			return err
		}
		for _, m := range cfg.Members {
			if m.Email == member.Email {
				return status.Errorf(codes.AlreadyExists, "member already exist")
			}
		}
		cfg.Members = append(cfg.Members, *member)

		return datastore.Put(ctx, &cfg)
	}, nil)
}

// DeleteRotaMember deletes a member in a rotang.
func (s *Store) DeleteRotaMember(ctx context.Context, rota, email string) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	if rota == "" || email == "" {
		return status.Errorf(codes.InvalidArgument, "rota and email must be set")
	}

	return datastore.RunInTransaction(ctx, func(ctx context.Context) error {

		cfg := DsRotaConfig{
			Key: rootKey(ctx),
			ID:  rota,
		}
		if err := datastore.Get(ctx, &cfg); err != nil {
			return err
		}
		for i, m := range cfg.Members {
			if m.Email == email {
				cfg.Members = append(cfg.Members[:i], cfg.Members[i+1:]...)
				return datastore.Put(ctx, &cfg)
			}

		}
		return status.Errorf(codes.NotFound, "member not found")
	}, nil)
}

// TestTable is used to setup a consistent table for testing.
func TestTable(ctx context.Context) {
	tt := datastore.GetTestable(ctx)
	tt.Consistent(true)
	tt.AutoIndex(true)
}
