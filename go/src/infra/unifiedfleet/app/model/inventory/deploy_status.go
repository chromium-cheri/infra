package inventory

import (
	"context"

	"github.com/golang/protobuf/proto"
	"github.com/golang/protobuf/ptypes"
	"go.chromium.org/luci/common/errors"

	ufspb "infra/unifiedfleet/api/v1/models"
	ufsds "infra/unifiedfleet/app/model/datastore"
)

// DeployStatusKind is the datastore entity kind DeployStatusKind.
const DeployStatusKind string = "DeployStatus"

// DeployStatusEntity is a datastore entity that tracks DeployStatus.
type DeployStatusEntity struct {
	_kind       string `gae:"$kind,DeployStatus"`
	ID          string `gae:"$id"`
	MachineLSE  string `gae:"machine"`
	TriggeredBy string `gae:"triggered_by"`
	Status      []byte `gae:",noindex"`
}

// GetProto returns the proto stored in the entity
func (ds *DeployStatusEntity) GetProto() (proto.Message, error) {
	var dsp ufspb.DeployStatus
	if err := proto.Unmarshal(ds.Status, &dsp); err != nil {
		return nil, err
	}
	return &dsp, nil
}

func newDeployStatusEntity(ctx context.Context, pm proto.Message) (ufsds.FleetEntity, error) {
	status, ok := pm.(*ufspb.DeployStatus)
	if !ok {
		return nil, errors.Reason("newDeployStatusEntity - Not a DeployStatusproto message").Err()
	}
	if status.GetId() == "" {
		return nil, errors.Reason("newDeployStatusEntity - Missing ID").Err()
	}
	if status.GetMachineLse() == "" {
		return nil, errors.Reason("newDeployStatusEntity - Missing Machine").Err()
	}
	if status.GetTriggeredBy() == "" {
		return nil, errors.Reason("newDeployStatusEntity - Missing ldap or service id of trigger").Err()
	}
	marshalledStatus, err := proto.Marshal(status)
	if err != nil {
		return nil, errors.Annotate(err, "newDeployStatusEntity - Cannot marshall proto").Err()
	}
	return &DeployStatusEntity{
		ID:          status.GetId(),
		MachineLSE:  status.GetMachineLse(),
		TriggeredBy: status.GetTriggeredBy(),
		Status:      marshalledStatus,
	}, nil
}

// CreateDeployStatus adds DeployStatus to the database
func CreateDeployStatus(ctx context.Context, status *ufspb.DeployStatus) (*ufspb.DeployStatus, error) {
	status.UpdateTime = ptypes.TimestampNow()
	pm, err := ufsds.Put(ctx, status, newDeployStatusEntity, false)
	if err != nil {
		return nil, errors.Annotate(err, "CreateDeploy").Err()
	}
	return pm.(*ufspb.DeployStatus), nil
}
