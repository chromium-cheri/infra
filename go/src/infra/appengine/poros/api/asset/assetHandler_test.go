// Copyright 2022 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package asset

import (
	"context"
	reflect "reflect"
	"testing"

	"go.chromium.org/luci/gae/impl/memory"
)

func TestAssetCreateWithValidData(t *testing.T) {
	ctx := memory.Use(context.Background())
	req := &CreateAssetRequest{
		Name:        "Test Asset",
		Description: "Test Asset description",
	}

	handler := &AssetHandler{}
	entity, err := handler.Create(ctx, req)
	if err != nil {
		t.Errorf("TestAssetCreateWithValidData error = %v", err)
	}
	if entity.GetName() != req.GetName() ||
		entity.GetDescription() != req.GetDescription() {
		t.Errorf("TestAssetCreateWithValidData() = recieved %v, send %v", entity, req)
	}
}

func TestAssetCreateWithInvalidName(t *testing.T) {
	ctx := memory.Use(context.Background())
	req := &CreateAssetRequest{
		Name:        "",
		Description: "Test Asset description",
	}

	handler := &AssetHandler{}
	entity, err := handler.Create(ctx, req)
	if err == nil {
		t.Errorf("TestAssetCreateWithInvalidName created entity = %v", entity)
	}
}

func TestAssetCreateWithInvalidDescription(t *testing.T) {
	ctx := memory.Use(context.Background())
	req := &CreateAssetRequest{
		Name:        "Test Asset",
		Description: "",
	}

	handler := &AssetHandler{}
	entity, err := handler.Create(ctx, req)
	if err == nil {
		t.Errorf("TestAssetCreateWithInvalidDescription created entity = %v", entity)
	}
}

func TestGetAssetWithValidData(t *testing.T) {
	ctx := memory.Use(context.Background())
	createRequest := &CreateAssetRequest{
		Name:        "Test Asset",
		Description: "Test Asset description",
	}

	handler := &AssetHandler{}
	entity, err := handler.Create(ctx, createRequest)
	if err != nil {
		t.Errorf("TestGetAssetWithValidData error = %v", err)
	}
	getRequest := &GetAssetRequest{
		AssetId: entity.GetAssetId(),
	}
	readEntity, err := handler.Get(ctx, getRequest)

	if err != nil {
		t.Errorf("TestGetAssetWithValidData error = %v", err)
	}
	if !reflect.DeepEqual(readEntity, entity) {
		t.Errorf("TestGetAssetWithValidData() = recieved %v, send %v", readEntity, entity)
	}
}

/* unit test commented out for now
func TestListAssetWithValidFilter(t *testing.T) {
	ctx := memory.Use(context.Background())
	handler := &AssetHandler{}
	createRequest1 := &CreateAssetRequest{
		Name:        "Test Asset1",
		Description: "Test Asset description1",
	}
	entity1, err1 := handler.Create(ctx, createRequest1)
	if err1 != nil {
		t.Errorf("TestListAssetWithValidFilter error = %v", err1)
	}
	createRequest2 := &CreateAssetRequest{
		Name:        "Test Asset2",
		Description: "Test Asset description2",
	}
	_, err2 := handler.Create(ctx, createRequest2)
	if err2 != nil {
		t.Errorf("TestListAssetWithValidFilter error = %v", err2)
	}
	filter := "Name = " + entity1.GetName() + " AND " + "Description = " + entity1.GetDescription()
	listRequest := &ListAssetsRequest{
		Filter: filter,
	}
	listResponse, err := handler.List(ctx, listRequest)
	readEntity := listResponse.GetAssets()

	if err != nil {
		t.Errorf("TestListAssetWithValidFilter error = %v", err)
	}
	expected := [1]*proto.AssetEntity{entity1}
	if !reflect.DeepEqual(expected, readEntity) {
		t.Errorf("TestListAssetWithValidFilter() = recieved %v, expected %v", readEntity, expected)
	}
}

func TestListAssetWithNoFilter(t *testing.T) {
	ctx := memory.Use(context.Background())
	handler := &AssetHandler{}
	createRequest1 := &CreateAssetRequest{
		Name:        "Test Asset1",
		Description: "Test Asset description1",
	}
	entity1, err1 := handler.Create(ctx, createRequest1)
	if err1 != nil {
		t.Errorf("TestListAssetWithNoFilter error = %v", err1)
	}
	createRequest2 := &CreateAssetRequest{
		Name:        "Test Asset2",
		Description: "Test Asset description2",
	}
	entity2, err2 := handler.Create(ctx, createRequest2)
	if err2 != nil {
		t.Errorf("TestListAssetWithNoFilter error = %v", err2)
	}
	filter := ""
	listRequest := &ListAssetsRequest{
		Filter: filter,
	}
	listResponse, err := handler.List(ctx, listRequest)
	readEntity := listResponse.GetAssets()

	if err != nil {
		t.Errorf("TestListAssetWithNoFilter error = %v", err)
	}
	expected := [2]*proto.AssetEntity{entity1, entity2}
	if !reflect.DeepEqual(expected, readEntity) {
		t.Errorf("TestListAssetWithNoFilter() = recieved %v, expected %v", readEntity, expected)
	}
}

func TestListAssetWithValidOrderBy(t *testing.T) {
	ctx := memory.Use(context.Background())
	handler := &AssetHandler{}
	createRequest1 := &CreateAssetRequest{
		Name:        "Test Asset1",
		Description: "Test Asset description1",
	}
	entity1, err1 := handler.Create(ctx, createRequest1)
	if err1 != nil {
		t.Errorf("TestListAssetWithValidOrderBy error = %v", err1)
	}
	createRequest2 := &CreateAssetRequest{
		Name:        "Test Asset2",
		Description: "Test Asset description2",
	}
	entity2, err2 := handler.Create(ctx, createRequest2)
	if err2 != nil {
		t.Errorf("TestListAssetWithValidOrderBy error = %v", err2)
	}
	orderBy := "Name desc"
	listRequest := &ListAssetsRequest{
		OrderBy: orderBy,
	}
	listResponse, err := handler.List(ctx, listRequest)
	readEntity := listResponse.GetAssets()

	if err != nil {
		t.Errorf("TestListAssetWithValidOrderBy error = %v", err)
	}
	expected := [2]*proto.AssetEntity{entity2, entity1}
	if !reflect.DeepEqual(expected, readEntity) {
		t.Errorf("TestListAssetWithValidOrderBy() = recieved %v, expected %v", readEntity, expected)
	}
}

func TestListAssetWithNoOrderBy(t *testing.T) {
	ctx := memory.Use(context.Background())
	handler := &AssetHandler{}
	createRequest1 := &CreateAssetRequest{
		Name:        "Test Asset1",
		Description: "Test Asset description1",
	}
	entity1, err1 := handler.Create(ctx, createRequest1)
	if err1 != nil {
		t.Errorf("TestListAssetWithNoOrderBy error = %v", err1)
	}
	createRequest2 := &CreateAssetRequest{
		Name:        "Test Asset2",
		Description: "Test Asset description2",
	}
	entity2, err2 := handler.Create(ctx, createRequest2)
	if err2 != nil {
		t.Errorf("TestListAssetWithNoOrderBy error = %v", err2)
	}
	orderBy := ""
	listRequest := &ListAssetsRequest{
		OrderBy: orderBy,
	}
	listResponse, err := handler.List(ctx, listRequest)
	readEntity := listResponse.GetAssets()

	if err != nil {
		t.Errorf("TestListAssetWithNoOrderBy error = %v", err)
	}
	expected := [2]*proto.AssetEntity{entity1, entity2}
	if !reflect.DeepEqual(expected, readEntity) {
		t.Errorf("TestListAssetWithNoOrderBy() = recieved %v, expected %v", readEntity, expected)
	}
}
*/
