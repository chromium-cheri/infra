// Copyright 2022 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package service

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"
	"testing"
	"time"

	. "infra/appengine/poros/api/entities"
	proto "infra/appengine/poros/api/proto"

	"github.com/google/uuid"
	. "github.com/smartystreets/goconvey/convey"
	"google.golang.org/protobuf/types/known/fieldmaskpb"

	"go.chromium.org/luci/gae/impl/memory"
	"go.chromium.org/luci/gae/service/datastore"
	"go.chromium.org/luci/server/auth"
)

func mockCreateAssetInstanceRequest(assetId string, statusValue int32) *proto.CreateAssetInstanceRequest {
	return &proto.CreateAssetInstanceRequest{
		AssetId: assetId,
		Status:  proto.DeploymentStatus_name[statusValue],
	}
}

func TestAssetInstanceCreateWithValidData(t *testing.T) {
	t.Parallel()
	request := mockCreateAssetInstanceRequest("Test AssetId", 0)
	Convey("Create an AssetInstance in datastore", t, func() {
		ctx := memory.Use(context.Background())
		handler := &AssetInstanceHandler{}
		response, err := handler.Create(ctx, request)
		model := &proto.AssetInstanceModel{}
		json.Unmarshal([]byte(response.Data), model)
		So(err, ShouldBeNil)
		want := []string{request.GetAssetId(), request.GetStatus()}
		get := []string{model.GetAssetId(), model.GetStatus()}
		So(get, ShouldResemble, want)
	})
}

func TestAssetInstanceCreateWithInvalidAssetId(t *testing.T) {
	t.Parallel()
	request := mockCreateAssetInstanceRequest("", 0)
	Convey("Create an AssetInstance with invalid assetId in datastore", t, func() {
		ctx := memory.Use(context.Background())
		handler := &AssetInstanceHandler{}
		_, err := handler.Create(ctx, request)
		So(err, ShouldNotBeNil)
	})
}

func TestAssetInstanceCreateWithInvalidStatus(t *testing.T) {
	t.Parallel()
	request := mockCreateAssetInstanceRequest("Test Asset Id", -1)
	Convey("Create an AssetInstance with invalid status in datastore", t, func() {
		ctx := memory.Use(context.Background())
		handler := &AssetInstanceHandler{}
		_, err := handler.Create(ctx, request)
		So(err, ShouldNotBeNil)
	})
}

func TestAssetInstanceUpdateWithValidData(t *testing.T) {
	t.Parallel()
	createRequest := mockCreateAssetInstanceRequest("Test AssetId", 0)
	Convey("Update an AssetInstance with valid data in datastore", t, func() {
		ctx := memory.Use(context.Background())
		handler := &AssetInstanceHandler{}
		response, err := handler.Create(ctx, createRequest)
		So(err, ShouldBeNil)
		entity := &proto.AssetInstanceModel{}
		json.Unmarshal([]byte(response.Data), entity)

		// Update AssetInstance with some new value and the operation should not throw any error
		entity.AssetId = "Test AssetId Updated"
		entity.Status = proto.DeploymentStatus(1).String()

		updateRequest := &proto.UpdateAssetInstanceRequest{
			AssetInstance: entity,
			UpdateMask:    &fieldmaskpb.FieldMask{Paths: []string{"asset_id", "status"}},
		}
		_, err = handler.Update(ctx, updateRequest)
		So(err, ShouldBeNil)

		// Retrieve the updated AssetInstance and make sure that the values were correctly updated
		getRequest := &proto.GetAssetInstanceRequest{
			AssetInstanceId: entity.GetAssetInstanceId(),
		}
		readEntity, err := handler.Get(ctx, getRequest)
		want := []string{"Test AssetId Updated", proto.DeploymentStatus_name[1]}
		get := []string{readEntity.GetAssetId(), readEntity.GetStatus()}
		So(get, ShouldResemble, want)
	})
}

func TestAssetInstanceUpdateWithInvalidAssetId(t *testing.T) {
	t.Parallel()
	createRequest := mockCreateAssetInstanceRequest("Test AssetId", 0)
	Convey("Update an AssetInstance with invalid assetId in datastore", t, func() {
		ctx := memory.Use(context.Background())
		handler := &AssetInstanceHandler{}
		response, err := handler.Create(ctx, createRequest)
		So(err, ShouldBeNil)
		entity := &proto.AssetInstanceModel{}
		json.Unmarshal([]byte(response.Data), entity)
		entity.AssetId = ""
		entity.Status = proto.DeploymentStatus(1).String()

		updateRequest := &proto.UpdateAssetInstanceRequest{
			AssetInstance: entity,
			UpdateMask:    &fieldmaskpb.FieldMask{Paths: []string{"asset_id", "status"}},
		}
		_, err = handler.Update(ctx, updateRequest)
		// should not save the AssetInstance as AssetId is empty
		So(err, ShouldNotBeNil)
	})
}

func TestAssetInstanceUpdateWithInvalidStatus(t *testing.T) {
	t.Parallel()
	createRequest := mockCreateAssetInstanceRequest("Test AssetId", 0)
	Convey("Update an AssetInstance with invalid deployment status in datastore", t, func() {
		ctx := memory.Use(context.Background())
		handler := &AssetInstanceHandler{}
		response, err := handler.Create(ctx, createRequest)
		So(err, ShouldBeNil)
		entity := &proto.AssetInstanceModel{}
		json.Unmarshal([]byte(response.Data), entity)
		entity.AssetId = "Test AssetId Updated"
		entity.Status = proto.DeploymentStatus(-1).String()

		updateRequest := &proto.UpdateAssetInstanceRequest{
			AssetInstance: entity,
			UpdateMask:    &fieldmaskpb.FieldMask{Paths: []string{"asset_id", "status"}},
		}
		readEntity, err := handler.Update(ctx, updateRequest)
		// should not save the AssetInstance as DeploymentStatus is invalid
		So(readEntity, ShouldBeNil)
		So(err, ShouldNotBeNil)
	})
}

func TestGetAssetInstanceWithValidData(t *testing.T) {
	createRequest := mockCreateAssetInstanceRequest("Test RAssetId", 0)
	Convey("Get a AssetInstance based on id from datastore", t, func() {
		ctx := memory.Use(context.Background())
		handler := &AssetInstanceHandler{}
		response, err := handler.Create(ctx, createRequest)
		So(err, ShouldBeNil)
		entity := &proto.AssetInstanceModel{}
		json.Unmarshal([]byte(response.Data), entity)
		getRequest := &proto.GetAssetInstanceRequest{
			AssetInstanceId: entity.GetAssetInstanceId(),
		}
		readEntity, err := handler.Get(ctx, getRequest)
		So(err, ShouldBeNil)

		want := []string{entity.GetAssetId(), entity.GetStatus()}
		get := []string{readEntity.GetAssetId(), readEntity.GetStatus()}
		So(get, ShouldResemble, want)
	})
}

func TestListAssetInstance(t *testing.T) {
	t.Parallel()
	createRequest1 := mockCreateAssetInstanceRequest("Test AssetId1", 0)
	createRequest2 := mockCreateAssetInstanceRequest("Test AssetId2", 1)
	Convey("Get all AssetInstances from datastore", t, func() {
		ctx := memory.Use(context.Background())
		datastore.GetTestable(ctx).Consistent(true)
		handler := &AssetInstanceHandler{}
		_, err := handler.Create(ctx, createRequest1)
		So(err, ShouldBeNil)
		_, err = handler.Create(ctx, createRequest2)
		So(err, ShouldBeNil)
		// Verify
		response, err := handler.List(ctx, &proto.ListAssetInstancesRequest{})
		So(err, ShouldBeNil)
		So(response.GetAssetInstances(), ShouldHaveLength, 2)
		asset_instances := response.GetAssetInstances()
		want := []string{"Test AssetId1", "Test AssetId2"}
		get := []string{asset_instances[0].GetAssetId(), asset_instances[1].GetAssetId()}
		sort.Strings(get)
		So(get, ShouldResemble, want)
		want = []string{"STATUS_PENDING", "STATUS_RUNNING"}
		get = []string{asset_instances[0].GetStatus(), asset_instances[1].GetStatus()}
		sort.Strings(get)
		So(get, ShouldResemble, want)
	})
}

func TestDeploymentProject(t *testing.T) {
	t.Parallel()
	projectList := gcpProjectList()
	createData := [][]string{
		{"Test AssetId1", "STATUS_PENDING", ""},
		{"Test AssetId2", "STATUS_RUNNING", projectList[0][1]},
		{"Test AssetId3", "STATUS_COMPLETED", projectList[1][1]},
		{"Test AssetId4", "STATUS_READY_FOR_DESTROY", projectList[2][1]},
	}

	Convey("Select a project for deployment", t, func() {
		ctx := memory.Use(context.Background())
		datastore.GetTestable(ctx).Consistent(true)
		for _, data := range createData {
			id := uuid.New().String()
			entity := &AssetInstanceEntity{
				AssetInstanceId: id,
				AssetId:         data[0],
				Status:          data[1],
				ProjectId:       data[2],
				CreatedBy:       auth.CurrentUser(ctx).Email,
				CreatedAt:       time.Now().UTC(),
			}
			err := datastore.Put(ctx, entity)
			So(err, ShouldBeNil)
		}

		project, err := deploymentProject(ctx)
		So(err, ShouldBeNil)

		So(project[1], ShouldEqual, projectList[3][1])
		So(project[0], ShouldEqual, projectList[3][0])
	})
}

func TestDeploymentProject_NoAvailableProject(t *testing.T) {
	t.Parallel()
	projectList := gcpProjectList()
	Convey("Should throw an error since all projects are deployed at the moment", t, func() {
		ctx := memory.Use(context.Background())
		datastore.GetTestable(ctx).Consistent(true)
		for i, project := range projectList {
			id := uuid.New().String()
			entity := &AssetInstanceEntity{
				AssetInstanceId: id,
				AssetId:         fmt.Sprintf("Test AssetId %v", i),
				Status:          "STATUS_RUNNING",
				ProjectId:       project[1],
				CreatedBy:       auth.CurrentUser(ctx).Email,
				CreatedAt:       time.Now().UTC(),
			}
			err := datastore.Put(ctx, entity)
			So(err, ShouldBeNil)
		}

		project, err := deploymentProject(ctx)
		So(project, ShouldBeNil)
		So(err.Error(), ShouldEqual, "No Projects available at the moment")
	})
}
