//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//      http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package fleet

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"infra/appengine/crosskylabadmin/app/config"
)

// Validate returns an error if r is invalid.
func (r *BalancePoolsRequest) Validate() error {
	if r.DutSelector != nil {
		if err := r.DutSelector.Validate(); err != nil {
			return err
		}
	}
	if r.SparePool == "" {
		return errors.New("must set spare_pool")
	}
	if r.TargetPool == "" {
		return errors.New("must set target_pool")
	}
	if r.GetMaxUnhealthyDuts() < 0 {
		return errors.New("must set positive max_unhealthy_duts")
	}
	return nil
}

// Validate returns an error if r is invalid.
func (r *EnsurePoolHealthyRequest) Validate() error {
	if r.DutSelector == nil {
		return errors.New("must set dut_selector")
	}
	if err := r.DutSelector.Validate(); err != nil {
		return err
	}
	if r.SparePool == "" {
		return errors.New("must set spare_pool")
	}
	if r.TargetPool == "" {
		return errors.New("must set target_pool")
	}
	return nil
}

// Validate returns an error if r is invalid.
func (r *EnsurePoolHealthyForAllModelsRequest) Validate() error {
	if r.SparePool == "" {
		return errors.New("must set spare_pool")
	}
	if r.TargetPool == "" {
		return errors.New("must set target_pool")
	}
	return nil
}

// Validate returns an error if r is invalid.
func (r *ResizePoolRequest) Validate() error {
	if r.DutSelector == nil {
		return errors.New("must set dut_selector")
	}
	if err := r.DutSelector.Validate(); err != nil {
		return err
	}
	if r.SparePool == "" {
		return errors.New("must set spare_pool")
	}
	if r.TargetPool == "" {
		return errors.New("must set target_pool")
	}
	return nil
}

// Validate returns an error if r is invalid.
func (r *RemoveDutsFromDronesRequest) Validate() error {
	for _, item := range r.Removals {
		if item.DutId == "" && item.DutHostname == "" {
			return errors.New("must specify one of DutId or DutHostname")
		}
		if item.DutId != "" && item.DutHostname != "" {
			return errors.New("must specify only one of DutId and DutHostname")
		}
	}
	return nil
}

// Validate returns an error if r is invalid.
func (r *AssignDutsToDronesRequest) Validate() error {
	for _, item := range r.Assignments {
		if item.DutId == "" && item.DutHostname == "" {
			return errors.New("must specify one of DutId or DutHostname")
		}
		if item.DutId != "" && item.DutHostname != "" {
			return errors.New("must specify only one of DutId and DutHostname")
		}
	}
	return nil
}

// Validate returns an error if r is invalid.
func (r *GetDutInfoRequest) Validate() error {
	if r.Id == "" && r.Hostname == "" {
		return errors.New("one of id or hostname is required")
	}
	return nil
}

// Validate returns an error if r is invalid.
func (r *DutSelector) Validate() error {
	if r.Id == "" && r.Hostname == "" && r.Model == "" {
		return errors.New("dut_selector must not be empty")
	}
	return nil
}

// Validate returns an error if r is invalid.
func (r *DeployDutRequest) Validate() error {
	if r.NewSpecs == nil {
		return status.Errorf(codes.InvalidArgument, "new_specs must be set")
	}
	a := r.Actions
	if a.GetSkipDeployment() {
		if a.GetInstallTestImage() {
			return status.Errorf(codes.InvalidArgument, "skip-deployment and install-test-image are incompatible")
		}
		if a.GetInstallFirmware() {
			return status.Errorf(codes.InvalidArgument, "skip-deployment and install-firmware are incompatible")
		}
		if a.GetStageImageToUsb() {
			return status.Errorf(codes.InvalidArgument, "skip-deployment and stage-image-to-usb are incompatible")
		}
		if a.GetSetupLabstation() {
			return status.Errorf(codes.InvalidArgument, "skip-deployment and setup-labstation are incompatible")
		}
	}
	if a.GetSetupLabstation() {
		if a.GetInstallTestImage() {
			return status.Errorf(codes.InvalidArgument, "setup-labstation and install-test-image are incompatible")
		}
		if a.GetInstallFirmware() {
			return status.Errorf(codes.InvalidArgument, "setup-labstation and install-firmware are incompatible")
		}
		if a.GetStageImageToUsb() {
			return status.Errorf(codes.InvalidArgument, "setup-labstation and stage-image-to-usb are incompatible")
		}
	}
	return nil
}

// Validate returns an error if r is invalid.
func (r *RedeployDutRequest) Validate() error {
	if r.OldSpecs == nil {
		return status.Errorf(codes.InvalidArgument, "old_specs must be set")
	}
	if r.NewSpecs == nil {
		return status.Errorf(codes.InvalidArgument, "new_specs must be set")
	}
	return nil
}

// Validate returns an error if r is invalid.
func (r *GetDeploymentStatusRequest) Validate() error {
	if r.DeploymentId == "" {
		return status.Errorf(codes.InvalidArgument, "deployment_id is required")
	}
	return nil
}

// Validate returns an error if r is invalid.
func (r *DeleteDutsRequest) Validate() error {
	if len(r.Hostnames) == 0 {
		return status.Errorf(codes.InvalidArgument, "must specify at least one hostname")
	}
	return nil
}

// UserAgent is a wrapper of user-agent checking.
type UserAgent struct {
	userAgent string
}

// NewUserAgent creates a new user agent.
func NewUserAgent(userAgent string) *UserAgent {
	return &UserAgent{userAgent: userAgent}
}

// Validate validates the user agent against pre-defined requirements.
func (u *UserAgent) Validate(ctx context.Context) error {
	clientRequirements := config.Get(ctx).GetClientRequirements()
	if len(clientRequirements) == 0 {
		return nil
	}
	r, found := clientRequirements[u.getName()]
	if !found {
		return nil
	}
	if err := u.builtNoEarlierThan(r.GetEarlistBuiltTime()); err != nil {
		return fmt.Errorf("%s\nUpdate Instruction: %s", err.Error(), r.GetUpdateInstruction())
	}
	return nil
}

func (u *UserAgent) getName() string {
	return strings.SplitN(u.userAgent, "/", 2)[0]
}

func (u *UserAgent) getUpdatedTime() (time.Time, error) {
	slice := strings.SplitN(u.userAgent, "@", 3)
	if len(slice) < 2 {
		return time.Time{}, fmt.Errorf("wrong fromat of User-Agent: %s", u.userAgent)
	}
	timeStr := slice[1]
	bt, err := time.Parse("2006-01-02 15:04:05 +0000 UTC", timeStr)
	if err != nil {
		return time.Time{}, fmt.Errorf("cannot parse built time: %s: %s", timeStr, err.Error())
	}
	return bt, nil
}

func (u *UserAgent) builtNoEarlierThan(requiredTime string) error {
	if requiredTime == "" {
		return nil
	}
	rt, err := time.Parse("2006-01-02 15:04:05 +0000 UTC", requiredTime)
	if err != nil {
		return err
	}

	bt, err := u.getUpdatedTime()
	if err != nil {
		return err
	}
	if bt.Before(rt) {
		return fmt.Errorf("The client was built on '%s', older than required '%s'", bt, rt)
	}
	return nil
}
