// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package commands

import (
	"context"
	"fmt"
	"log"
	"os"
	"strings"

	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/common/logging"
	"go.chromium.org/luci/luciexe/build"

	androidapi "infra/cros/cmd/common_lib/android_api"
	"infra/cros/cmd/common_lib/ants/androidbuildinternal/v3"
	"infra/cros/cmd/common_lib/common"
	"infra/cros/cmd/common_lib/interfaces"
	"infra/cros/cmd/common_lib/tools/outputprops"
	"infra/cros/cmd/ctpv2/data"
)

// TODO(juahurta): Remove this once I figure out the luci logging package. In
// the meantime this will provide line and file information so that the outputs
// are similar.
var (
	Stdout = log.New(os.Stdout, "", log.Lshortfile|log.LstdFlags)
	Stderr = log.New(os.Stderr, "", log.Lshortfile|log.LstdFlags)
)

// AlStatusUpdateCmd represents al state update cmd.
type AlStatusUpdateCmd struct {
	*interfaces.AbstractSingleCmdByNoExecutor

	BuildState *build.State

	BuildsMap map[string]*data.BuildRequest

	// Deps
	AlStateInfo *data.AlStateInfo
}

// ExtractDependencies extracts all the command dependencies from state keeper.
func (cmd *AlStatusUpdateCmd) ExtractDependencies(
	ctx context.Context,
	ski interfaces.StateKeeperInterface) error {

	var err error
	switch sk := ski.(type) {
	case *data.PrePostFilterStateKeeper:
		err = cmd.extractDepsFromPrePostStateKeeper(ctx, sk)
	case *data.FilterStateKeeper:
		err = cmd.extractDepsFromFilterStateKeeper(ctx, sk)

	default:
		return fmt.Errorf("StateKeeper '%T' is not supported by cmd type %s.", sk, cmd.GetCommandType())
	}

	if err != nil {
		return errors.Annotate(err, "error during extracting dependencies for command %s: ", cmd.GetCommandType()).Err()
	}

	return nil
}

// UpdateStateKeeper updates the state keeper with info from the cmd.
func (cmd *AlStatusUpdateCmd) UpdateStateKeeper(
	ctx context.Context,
	ski interfaces.StateKeeperInterface) error {

	var err error
	switch sk := ski.(type) {
	case *data.FilterStateKeeper:
		err = cmd.updateScheduleStateKeeper(ctx, sk)
	}

	if err != nil {
		return errors.Annotate(err, "error during updating for command %s: ", cmd.GetCommandType()).Err()
	}

	return nil
}

func (cmd *AlStatusUpdateCmd) updateScheduleStateKeeper(ctx context.Context, sk *data.FilterStateKeeper) error {
	sk.AlStateInfo = cmd.AlStateInfo

	return nil
}

func (cmd *AlStatusUpdateCmd) extractDepsFromFilterStateKeeper(
	ctx context.Context,
	sk *data.FilterStateKeeper) error {

	if sk.AlStateInfo == nil {
		logging.Warningf(ctx, "cmd %q missing optional dependency: AlStateInfo", cmd.GetCommandType())
	}

	if sk.BuildState == nil {
		return fmt.Errorf("cmd %q missing dependency: BuildState", cmd.GetCommandType())
	}

	cmd.AlStateInfo = sk.AlStateInfo
	cmd.BuildState = sk.BuildState
	cmd.BuildsMap = sk.BuildsMap

	return nil
}

func (cmd *AlStatusUpdateCmd) extractDepsFromPrePostStateKeeper(
	ctx context.Context,
	sk *data.PrePostFilterStateKeeper) error {

	if sk.AlStateInfo == nil {
		logging.Warningf(ctx, "cmd %q missing optional dependency: AlStateInfo", cmd.GetCommandType())
	}

	cmd.AlStateInfo = sk.AlStateInfo

	return nil
}

func (cmd *AlStatusUpdateCmd) getWorkUnitTree() *androidapi.WorkUnitTree {
	if cmd.AlStateInfo == nil {
		return nil
	}

	if cmd.AlStateInfo.WorkUnitTrees == nil {
		return nil
	}

	if tree, ok := cmd.AlStateInfo.WorkUnitTrees["test"]; ok {
		return tree
	}

	return nil
}

func (cmd *AlStatusUpdateCmd) initRunAndShards(ctx context.Context) error {
	if cmd.BuildsMap == nil {
		return nil
	}

	tree := cmd.getWorkUnitTree()
	if tree == nil {
		return fmt.Errorf("WU tree was not initialized")
	}

	head := tree.Head

	runs, err := head.FetchRunLayer()
	if err != nil {
		return err
	}

	// Only run this command once.
	if len(runs) > 0 {
		return nil
	}

	Stdout.Printf("TOP Parent %s-%s#%d: %+v\n", head.GetWorkUnit().Id, head.GetWorkUnit().Name, head.GetIndex(), head)

	// Generate and insert the Run Node into the WU tree.
	runNode, err := androidapi.NewWorkUnitNode(head.GetWorkUnit().Id, head.GetWorkUnit().InvocationId, androidapi.WULayerRun, head, common.GetCTPEnvironment(cmd.BuildState.Build().GetBuilder()))
	if err != nil {
		return err
	}
	Stdout.Printf("NEW RUN Node %s-%s#%d: %+v\n", runNode.GetWorkUnit().Id, runNode.GetWorkUnit().Name, runNode.GetIndex(), runNode)

	for key := range cmd.BuildsMap {
		// NOTE: Shards are unique for a given tree/run. When we migrate to
		// multiple runs this will not collide since they'll be in separate
		// trees.
		if _, ok := tree.ShardsByKey[key]; !ok {
			Stdout.Printf("Run Parent %s-%s#%d: %+v\n", runNode.GetWorkUnit().Id, runNode.GetWorkUnit().Name, runNode.GetIndex(), head)

			// Generate and insert the Run Node into the WU tree.
			shardNode, err := androidapi.NewWorkUnitNode(runNode.GetWorkUnit().Id, runNode.GetWorkUnit().InvocationId, androidapi.WULayerShard, runNode, common.GetCTPEnvironment(cmd.BuildState.Build().GetBuilder()))
			if err != nil {
				return err
			}

			Stdout.Printf("NEW SHARD Node %s-%s#%d: %+v\n", shardNode.GetWorkUnit().Id, shardNode.GetWorkUnit().Name, shardNode.GetIndex(), shardNode)
			tree.ShardsByKey[key] = shardNode
		}
	}

	return nil
}

// updateAllNodes recursively iterates through the tree updating the status of
// each node from the bottom layers upward.
//
// NOTE: This leverages the fact that we set the state for the attempt nodes
// inside the schedule_tasks command.
func updateAllNodes(ctx context.Context, service *androidapi.Service, head *androidapi.WorkUnitNode) error {
	children := head.GetChildren()
	// Once we've reached the attempt layer update the WU and return.
	if children.Len() == 0 {
		newWU, err := service.WorkUnitService.Update(head.GetWorkUnit().Id, head.GetWorkUnit())
		if err != nil {
			return err
		}
		head.SetWorkUnit(newWU)

		return nil
	}

	// Determine if all child nodes passed.
	allPassed := true
	for _, child := range children {
		// Recursively call on all children so they can update their statuses
		err := updateAllNodes(ctx, service, child)
		if err != nil {
			return err
		}

		if strings.ToLower(child.GetWorkUnit().State) != strings.ToLower(androidapi.WorkUnitCompleted.String()) {
			Stdout.Printf("%s-%s: child %s-%s in state %s, allPassed set to FALSE\n", head.GetWorkUnit().Id, head.GetWorkUnit().Name, child.GetWorkUnit().Id, child.GetWorkUnit().Name, child.GetWorkUnit().State)
			allPassed = false
		}
	}

	// If the WU changed in anyway inside TestRunner then our current WU
	// is going to be outdated. This will refresh the CTP WU so that we
	// can make updates without conflict.
	refreshedWU, err := head.Service.Get(head.GetWorkUnit().Id)
	if err != nil {
		return err
	}
	head.SetWorkUnit(refreshedWU)

	// Update the state of the current node based on the child nodes.
	if allPassed {
		head.GetWorkUnit().State = common.TaskCompletedState
		Stdout.Printf("WU %s-%s set as %s, all children passed\n", head.GetWorkUnit().Id, head.GetWorkUnit().Name, head.GetWorkUnit().State)
	} else {
		head.GetWorkUnit().State = common.TaskErrorState
		Stdout.Printf("WU %s-%s set as %s, not all children passed\n", head.GetWorkUnit().Id, head.GetWorkUnit().Name, head.GetWorkUnit().State)
		head.GetWorkUnit().DebugInfo = &androidbuildinternal.DebugInfo{
			ErrorCode:    1,
			ErrorMessage: "Not all children WUs passed",
			ErrorName:    "Failed Children",
		}
		Stdout.Printf("WU %s-%s completed testing in %s status\n", head.GetWorkUnit().Id, head.GetWorkUnit().Name, head.GetWorkUnit().State)
	}

	// Send the WU to the ATP API to be updated.
	newWU, err := service.WorkUnitService.Update(head.GetWorkUnit().Id, head.GetWorkUnit())
	if err != nil {
		return err
	}

	// Insert the returned (updated) WU into the current node.
	head.SetWorkUnit(newWU)

	return nil
}

// sealInvocation updates the top level Work Unit and Invocation once before
// sealing them with a terminal state status.
func (cmd *AlStatusUpdateCmd) sealInvocation(tree *androidapi.WorkUnitTree, service *androidapi.Service) error {
	var err error

	// Refresh the work unit in case we are not using the most up-to-date
	// revision.
	cmd.AlStateInfo.ATPWorkUnit, err = service.WorkUnitService.Get(cmd.AlStateInfo.ATPWorkUnit.Id)
	if err != nil {
		return err
	}

	// Set the top level WU to the same status as the tree's head.
	cmd.AlStateInfo.ATPWorkUnit.State = tree.Head.GetWorkUnit().State
	Stdout.Printf("updating Work Unit %s-%s to state %s\n", cmd.AlStateInfo.ATPWorkUnit.Name, cmd.AlStateInfo.ATPWorkUnit.Id, cmd.AlStateInfo.ATPWorkUnit.State)

	_, err = service.WorkUnitService.Update(cmd.AlStateInfo.ATPWorkUnit.Id, cmd.AlStateInfo.ATPWorkUnit)
	if err != nil {
		return err
	}

	// Refresh the invocation in case we are not using the most up-to-date
	// revision.
	cmd.AlStateInfo.ATPInvocation, err = service.InvocationService.Get(cmd.AlStateInfo.ATPInvocation.InvocationId)
	if err != nil {
		return err
	}

	// Set the invocation to the same status as the tree's head.
	cmd.AlStateInfo.ATPInvocation.SchedulerState = tree.Head.GetWorkUnit().State
	Stdout.Printf("updating Invocation %s to state %s\n", cmd.AlStateInfo.ATPInvocation.InvocationId, cmd.AlStateInfo.ATPInvocation.SchedulerState)

	_, err = service.InvocationService.Update(cmd.AlStateInfo.ATPInvocation.InvocationId, cmd.AlStateInfo.ATPInvocation)
	if err != nil {
		return err
	}
	return nil
}

func (cmd *AlStatusUpdateCmd) closeWUTree(ctx context.Context) error {
	tree := cmd.getWorkUnitTree()
	if tree == nil {
		return fmt.Errorf("wu tree was removed unexpectedly")
	}

	service, err := androidapi.NewAndroidBuildService(context.Background(), androidapi.SERVICEACCOUNT, common.GetCTPEnvironment(cmd.BuildState.Build().GetBuilder()))
	if err != nil {
		return err
	}

	// Update the status of each WU.
	err = updateAllNodes(ctx, service, tree.Head)
	if err != nil {
		return err
	}

	// If we generated the invocation and the starting ATP WorkUnit then close
	// out the work unit and invocation to fully seal the run.
	//
	// NOTE: ATP would normally handle this but because we are handing the
	// creation of the invocation we now in charge.
	if cmd.AlStateInfo.ATPWorkUnit != nil {
		return cmd.sealInvocation(tree, service)
	}

	return nil
}

func (cmd *AlStatusUpdateCmd) generateInvocation(ctx context.Context) error {
	// ************** DO NOT SUBMIT: TEST CODE **************
	// This is filling in for missing data. Essentially we should not run this
	// inv-creation code until we have received the proper information from the
	// filter.

	// TODO: Fetch the buildID from filter results (end of filter)
	buildID := "3602278"

	// TODO: Fetch the target from filter results (end of filter).
	//
	// NOTE: build is the only functional. target for dev but that will soon be
	// fixed. This should not be merged with a hardcoded value and the passed in
	// value's presence is a requirement for generating an invocation.
	buildTarget := "build"

	runTarget := "brya"
	// ************** DO NOT SUBMIT: TEST CODE **************

	if !cmd.AlStateInfo.GenerateInvocation {
		return nil
	}

	isReady := true
	if !isReady {
		return nil
	}

	service, err := androidapi.NewAndroidBuildService(ctx, androidapi.SERVICEACCOUNT, common.GetCTPEnvironment(cmd.BuildState.Build().GetBuilder()))
	if err != nil {
		return err
	}
	cmd.AlStateInfo.ATP = service

	inv, err := service.InvocationService.Insert(&androidbuildinternal.Invocation{
		PrimaryBuild: &androidbuildinternal.BuildDescriptor{BuildId: buildID, BuildTarget: buildTarget},
		Properties: []*androidbuildinternal.Property{
			{
				Name:  "cluster_id",
				Value: "skylab",
			},
			{
				Name:  "postsubmit_failure_status",
				Value: "info",
			},
			{
				Name:  "presubmit_failure_status",
				Value: "disabled",
			},
			// TODO: fill this in with the board in the request.
			{
				Name:  "run_target",
				Value: runTarget,
			},
			// {
			// 	Name:  "test_bench_name",
			// 	Value: "<Kron config if available>",
			// },
		},
		Scheduler:      "juahurta-test",
		SchedulerState: androidapi.InvocationRunning.String(),
		Trigger:        "build",
	})
	if err != nil {
		return err
	}
	invocationID := inv.InvocationId
	Stdout.Printf("generated invocationID: %s\n", invocationID)

	// Generate the top of the tree node to begin the ATP WU tree.
	ctp, err := androidapi.NewWorkUnitNode("", invocationID, androidapi.WULayerCTP, nil, common.GetCTPEnvironment(cmd.BuildState.Build().GetBuilder()))
	if err != nil {
		return err
	}

	// Add the generated artifacts to AlStateInfo so that we can close them out
	// at the end of the run.
	cmd.AlStateInfo.ATPWorkUnit = ctp.GetWorkUnit()
	cmd.AlStateInfo.ATPInvocation = inv

	parentWUID := ctp.GetWorkUnit().Id
	Stdout.Printf("generated parentWUID: %s\n", parentWUID)

	// Generate the top of the tree node to begin the ATP WU tree.
	top, err := androidapi.NewWorkUnitNode(parentWUID, invocationID, androidapi.WULayerTestJob, nil, common.GetCTPEnvironment(cmd.BuildState.Build().GetBuilder()))
	if err != nil {
		return err
	}

	cmd.AlStateInfo.WorkUnitTrees["test"] = &androidapi.WorkUnitTree{
		Head:        top,
		ShardsByKey: map[string]*androidapi.WorkUnitNode{},
	}

	Stdout.Printf("TOP Node %s: %+v\n", top.GetWorkUnit().Id, top)

	// Once we have generated the invocation, CTP node, and TEST_JOB NODE then
	// we can unset this field so that we do not create another Invocation.
	cmd.AlStateInfo.GenerateInvocation = false

	return nil
}

// Execute executes the command.
func (cmd *AlStatusUpdateCmd) Execute(ctx context.Context) error {
	var err error
	// Skip the step completely for now if the event state is nil
	// TODO (azrahman:atp): undo this once output props support is added here
	if cmd.AlStateInfo == nil || cmd.AlStateInfo.CurrentTestJobEvent == nil {
		return nil
	}

	step, ctx := build.StartStep(ctx, "Al Status Update")
	defer func() { step.End(err) }()

	// ********** WORK UNIT MAINTENANCE **********
	err = cmd.generateInvocation(ctx)
	if err != nil {
		return err
	}

	err = cmd.initRunAndShards(ctx)
	if err != nil {
		Stdout.Printf("error while initing run layer: %s", err.Error())
		if !common.IsLedRun(cmd.BuildState.Build().GetBuilder()) {
			return err
		}
	}

	if cmd.AlStateInfo.DoneTesting {
		err = cmd.closeWUTree(ctx)
		if err != nil {
			logging.Errorf(ctx, "error while closing WU tree: %s", err.Error())

			// If this is being ran inside of a LED run then ignore the update
			// failures.
			if !common.IsLedRun(cmd.BuildState.Build().GetBuilder()) {
				return err
			}
		}
	}
	// ********** WORK UNIT MAINTENANCE **********

	currTestJobEvent := cmd.AlStateInfo.CurrentTestJobEvent

	// Publish to pub/sub
	common.WriteAnyObjectToStepLog(ctx, step, currTestJobEvent, "current test job event state")
	id, err := common.PublishToTestJobEventPubSub(ctx, cmd.AlStateInfo.TestJobEventPubSubClient, currTestJobEvent)
	if err != nil {
		common.WriteStringToStepLog(ctx, step, fmt.Sprintf("err while publishing with id %s: %s", id, err.Error()), "pubsub publish error")
		err = nil
	}

	updateItems := &outputprops.UpdateItems{}

	// Publish TestJobMsg
	if cmd.AlStateInfo.CurrentTestJobEvent.TestJob != nil {
		encodedTestJobMsg, err := common.EncodeAnyObj(cmd.AlStateInfo.CurrentTestJobEvent.TestJob)
		if err != nil {
			common.WriteStringToStepLog(ctx, step, fmt.Sprintf("err while encoding test job msg: %s", err.Error()), " testJobMsg encoding error")
			err = nil
		} else {
			common.WriteAnyObjectToStepLog(ctx, step, encodedTestJobMsg, "encoded testJobMsg")
			updateItems.EncodedTestJobMsg = encodedTestJobMsg
		}
	}

	// Publish TestJobEvent
	if cmd.AlStateInfo.CurrentTestJobEvent != nil {
		updateItems.TestJobEventMsgJson = cmd.AlStateInfo.CurrentTestJobEvent
		encodedTestJobEventMsg, err := common.EncodeAnyObj(cmd.AlStateInfo.CurrentTestJobEvent)
		if err != nil {
			common.WriteStringToStepLog(ctx, step, fmt.Sprintf("err while encoding test job event msg: %s", err.Error()), "testJobEventMsg encoding error")
			err = nil
		} else {
			common.WriteAnyObjectToStepLog(ctx, step, encodedTestJobEventMsg, "encoded testJobEventMsg")
			updateItems.EncodedTestJobEventMsg = encodedTestJobEventMsg
		}
	}

	// Update output props
	if updateItems.EncodedTestJobEventMsg != "" || updateItems.EncodedTestJobMsg != "" {
		// DO NOT CHANGE `TestJobInfo` key until multiple request support is added for ATP flow.
		// It will be changed to SuiteName when that support will be introduced. Currently, ATP depends on this key.
		outputprops.CTPv2AtpUpdate.SetOutput(ctx, outputprops.SummaryMap{"TestJobInfo": updateItems})
	}

	return err
}

// NewAlStatusUpdateCmd returns a new AlStatusUpdateCmd
func NewAlStatusUpdateCmd() *AlStatusUpdateCmd {
	abstractCmd := interfaces.NewAbstractCmd(AlStatusUpdateCmdType)
	abstractSingleCmdByNoExecutor := &interfaces.AbstractSingleCmdByNoExecutor{AbstractCmd: abstractCmd}
	return &AlStatusUpdateCmd{AbstractSingleCmdByNoExecutor: abstractSingleCmdByNoExecutor}
}
