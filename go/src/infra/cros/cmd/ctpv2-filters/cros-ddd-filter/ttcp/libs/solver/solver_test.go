// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package solver

import (
	"log"
	"os"
	"path"
	"path/filepath"
	"strings"
	"testing"

	ttcpSyntax "go.chromium.org/infra/cros/cmd/ctpv2-filters/cros-ddd-filter/protos/ttcp/syntax"
	"go.chromium.org/infra/cros/cmd/ctpv2-filters/cros-ddd-filter/ttcp/libs/datasets"
	buildmetadata "go.chromium.org/infra/cros/cmd/ctpv2-filters/cros-ddd-filter/ttcp/libs/datasets/buildmetadata"
	"go.chromium.org/infra/cros/cmd/ctpv2-filters/cros-ddd-filter/ttcp/libs/datasets/dlmmetadata"
	"go.chromium.org/infra/cros/cmd/ctpv2-filters/cros-ddd-filter/ttcp/libs/datasets/hwid/db"
	"go.chromium.org/infra/cros/cmd/ctpv2-filters/cros-ddd-filter/ttcp/libs/inventory/croslab"
	"go.chromium.org/infra/cros/cmd/ctpv2-filters/cros-ddd-filter/ttcp/libs/inventory/deviceinfo"
	"go.chromium.org/infra/cros/cmd/ctpv2-filters/cros-ddd-filter/ttcp/libs/testingtools"
)

var devicesInfo = getDeviceInfo()

func GetResourceInWorkspaceDir(resoureRelPath string) string {
	cwd, err := os.Getwd()
	if err != nil {
		log.Fatalf("error:%v", err)
	}
	token := ".runfiles"
	tokenIndex := strings.LastIndex(cwd, token)
	workspaceDir := cwd[:tokenIndex+len(token)]
	filePath := path.Join(workspaceDir, resoureRelPath)

	if _, err := os.Stat(filePath); err != nil {
		log.Println("Workspace ressource is not present:", resoureRelPath)
		log.Println("                     Absolute path:", filePath)
		log.Fatal()
	}
	return filePath
}

func GetResourceGlobInWorkspaceDir(resourePattern string) []string {
	cwd, err := os.Getwd()
	if err != nil {
		log.Fatalf("error:%v", err)
	}
	token := ".runfiles"
	tokenIndex := strings.LastIndex(cwd, token)
	workspaceDir := cwd[:tokenIndex+len(token)]
	rootedGlob := path.Join(workspaceDir, resourePattern)

	files, err := filepath.Glob(rootedGlob)
	if err != nil {
		log.Println("Error in evaluating resource glob in workspace dir:", resourePattern)
		log.Println("The glob as trasformed into:", rootedGlob)
		log.Fatal()
	}
	return files
}

func getDeviceInfo() []deviceinfo.TargetVariant {
	inventory, err := croslab.GetInventory("", "", nil)
	if err != nil {
		log.Fatal("Could not retrieve swarming inventory:", err)
	}
	return croslab.GeneratePropertiesFromInventory(inventory, LoadFixtureDatasets(), nil)
}

func LoadFixtureDatasets() datasets.AllDatasetsResources {
	return datasets.AllDatasetsResources{
		HwidDB: db.HwidDbResources{
			DescriptorsPaths: GetResourceGlobInWorkspaceDir("/go_chromium_org_chromiumos_config_ttcp/external/hwid_db/v3/*.internal"),
			ProjectIndexPath: GetResourceInWorkspaceDir("/go_chromium_org_chromiumos_config_ttcp/external/hwid_db/projects.yaml"),
		},
		Buildmetadata: buildmetadata.BuildMetadataResources{
			Path: GetResourceInWorkspaceDir("/build_metadata/generated/build_metadata.jsonproto"),
		},
		Dlmmetadata: dlmmetadata.DlmResources{
			Path: GetResourceInWorkspaceDir("/dlm_devices_metadata/generated/dlm_devices.json"),
		},
	}
}

func TestExpressionTrue(t *testing.T) {
	// need to correct glob expression
	categoriesAndClassesCollection, err := ParseTtcpCategoryAndClassCollection([]string{
		testingtools.GetResourceInWorkspaceDir(t, "/go_chromium_org_chromiumos_config_ttcp/named_ttcp_classes_and_categories_dataset.zip")}, nil)
	if err != nil {
		t.Fatal(err)
	}

	expression := ttcpSyntax.CategoryExpression{
		Body: &ttcpSyntax.CategoryExpression_Value{
			Value: &ttcpSyntax.Category{
				Category: &ttcpSyntax.Category_Enumerated{
					Enumerated: &ttcpSyntax.EnumeratedCategory{
						Classes: []*ttcpSyntax.ClassExpression{
							{
								Body: &ttcpSyntax.ClassExpression_Value{
									Value: &ttcpSyntax.Class{
										Name: "c1",
										Expression: &ttcpSyntax.Expression{
											Operator: &ttcpSyntax.Expression_True{
												True: &ttcpSyntax.True{},
											},
										},
									},
								},
							},
						},
					},
				},
			},
		},
	}
	solution, err := EvalExpression(
		expression,
		ClassFilterNone,
		devicesInfo,
		nil,
		nil,
		categoriesAndClassesCollection,
		nil,
		nil,
		true,
		"")
	if err != nil {
		t.Fatalf(err.Error())
	}
	t.Log(solution)
}

func TestExpressionNotTrue(t *testing.T) {
	categoriesAndClassesCollection, err := ParseTtcpCategoryAndClassCollection([]string{
		testingtools.GetResourceInWorkspaceDir(t, "/go_chromium_org_chromiumos_config_ttcp/named_ttcp_classes_and_categories_dataset.zip")},
		nil)
	if err != nil {
		t.Fatal(err)
	}

	expression := ttcpSyntax.CategoryExpression{
		Body: &ttcpSyntax.CategoryExpression_Value{
			Value: &ttcpSyntax.Category{
				Category: &ttcpSyntax.Category_Enumerated{
					Enumerated: &ttcpSyntax.EnumeratedCategory{
						Classes: []*ttcpSyntax.ClassExpression{
							{
								Body: &ttcpSyntax.ClassExpression_Value{
									Value: &ttcpSyntax.Class{
										Name: "c1",
										Expression: &ttcpSyntax.Expression{
											Operator: &ttcpSyntax.Expression_Not{
												Not: &ttcpSyntax.Not{
													SubExpression: &ttcpSyntax.Expression{
														Operator: &ttcpSyntax.Expression_True{
															True: &ttcpSyntax.True{},
														},
													},
												},
											},
										},
									},
								},
							},
						},
					},
				},
			},
		},
	}
	solution, err := EvalExpression(
		expression,
		ClassFilterNone,
		devicesInfo,
		nil,
		nil,
		categoriesAndClassesCollection,
		nil,
		nil,
		true,
		"")
	if err != nil {
		t.Fatalf(err.Error())
	}
	t.Log(solution)
}

func TestExpressionOr(t *testing.T) {
	categoriesAndClassesCollection, err := ParseTtcpCategoryAndClassCollection([]string{
		testingtools.GetResourceInWorkspaceDir(t, "/go_chromium_org_chromiumos_config_ttcp/named_ttcp_classes_and_categories_dataset.zip")}, nil)
	if err != nil {
		t.Fatal(err)
	}

	expression := ttcpSyntax.CategoryExpression{
		Body: &ttcpSyntax.CategoryExpression_Value{
			Value: &ttcpSyntax.Category{
				Category: &ttcpSyntax.Category_Enumerated{
					Enumerated: &ttcpSyntax.EnumeratedCategory{
						Classes: []*ttcpSyntax.ClassExpression{
							{
								Body: &ttcpSyntax.ClassExpression_Value{
									Value: &ttcpSyntax.Class{
										Name: "c1",
										Expression: &ttcpSyntax.Expression{
											Operator: &ttcpSyntax.Expression_Or{
												Or: &ttcpSyntax.Or{
													SubExpressions: []*ttcpSyntax.Expression{
														{
															Operator: &ttcpSyntax.Expression_True{
																True: &ttcpSyntax.True{},
															},
														},
														{
															Operator: &ttcpSyntax.Expression_Property{
																Property: &ttcpSyntax.Condition{
																	PropertyPath: "test_prop",
																	Condition: &ttcpSyntax.Condition_Present{
																		Present: true,
																	},
																},
															},
														},
													},
												},
											},
										},
									},
								},
							},
						},
					},
				},
			},
		},
	}
	solution, err := EvalExpression(
		expression,
		ClassFilterNone,
		devicesInfo,
		nil,
		nil,
		categoriesAndClassesCollection,
		nil,
		nil,
		true,
		"")
	if err != nil {
		t.Fatalf(err.Error())
	}
	t.Log(solution)
}

func TestExpressionAnd(t *testing.T) {
	categoriesAndClassesCollection, err := ParseTtcpCategoryAndClassCollection([]string{
		testingtools.GetResourceInWorkspaceDir(t, "/go_chromium_org_chromiumos_config_ttcp/named_ttcp_classes_and_categories_dataset.zip")}, nil)
	if err != nil {
		t.Fatal(err)
	}

	expression := ttcpSyntax.CategoryExpression{
		Body: &ttcpSyntax.CategoryExpression_Value{
			Value: &ttcpSyntax.Category{
				Category: &ttcpSyntax.Category_Enumerated{
					Enumerated: &ttcpSyntax.EnumeratedCategory{
						Classes: []*ttcpSyntax.ClassExpression{
							{
								Body: &ttcpSyntax.ClassExpression_Value{
									Value: &ttcpSyntax.Class{
										Name: "c1",
										Expression: &ttcpSyntax.Expression{
											Operator: &ttcpSyntax.Expression_And{
												And: &ttcpSyntax.And{
													SubExpressions: []*ttcpSyntax.Expression{
														{
															Operator: &ttcpSyntax.Expression_True{
																True: &ttcpSyntax.True{},
															},
														},
														{
															Operator: &ttcpSyntax.Expression_Property{
																Property: &ttcpSyntax.Condition{
																	PropertyPath: "test_prop",
																	Condition: &ttcpSyntax.Condition_Present{
																		Present: true,
																	},
																},
															},
														},
													},
												},
											},
										},
									},
								},
							},
						},
					},
				},
			},
		},
	}
	solution, err := EvalExpression(
		expression,
		ClassFilterNone,
		devicesInfo,
		nil,
		nil,
		categoriesAndClassesCollection,
		nil,
		nil,
		true,
		"")
	if err != nil {
		t.Fatalf(err.Error())
	}
	t.Log(solution)
}

func TestExpressionPropertyStringSet(t *testing.T) {
	categoriesAndClassesCollection, err := ParseTtcpCategoryAndClassCollection([]string{
		testingtools.GetResourceInWorkspaceDir(t, "/go_chromium_org_chromiumos_config_ttcp/named_ttcp_classes_and_categories_dataset.zip")}, nil)
	if err != nil {
		t.Fatal(err)
	}

	expression := ttcpSyntax.CategoryExpression{
		Body: &ttcpSyntax.CategoryExpression_Value{
			Value: &ttcpSyntax.Category{
				Category: &ttcpSyntax.Category_Enumerated{
					Enumerated: &ttcpSyntax.EnumeratedCategory{
						Classes: []*ttcpSyntax.ClassExpression{
							{
								Body: &ttcpSyntax.ClassExpression_Value{
									Value: &ttcpSyntax.Class{
										Name: "c1",
										Expression: &ttcpSyntax.Expression{
											Operator: &ttcpSyntax.Expression_Property{
												Property: &ttcpSyntax.Condition{
													PropertyPath: "test_prop",
													Condition: &ttcpSyntax.Condition_StrInSet{
														StrInSet: &ttcpSyntax.StringSet{
															Values: []string{"test1", "test2"},
														},
													},
												},
											},
										},
									},
								},
							},
						},
					},
				},
			},
		},
	}
	solution, err := EvalExpression(
		expression,
		ClassFilterNone,
		devicesInfo,
		nil,
		nil,
		categoriesAndClassesCollection,
		nil,
		nil,
		true,
		"")
	if err != nil {
		t.Fatalf(err.Error())
	}
	t.Log(solution)
}

func TestExpressionPropertyIntEqual(t *testing.T) {
	categoriesAndClassesCollection, err := ParseTtcpCategoryAndClassCollection([]string{
		testingtools.GetResourceInWorkspaceDir(t, "/go_chromium_org_chromiumos_config_ttcp/named_ttcp_classes_and_categories_dataset.zip")}, nil)
	if err != nil {
		t.Fatal(err)
	}

	expression := ttcpSyntax.CategoryExpression{
		Body: &ttcpSyntax.CategoryExpression_Value{
			Value: &ttcpSyntax.Category{
				Category: &ttcpSyntax.Category_Enumerated{
					Enumerated: &ttcpSyntax.EnumeratedCategory{
						Classes: []*ttcpSyntax.ClassExpression{
							{
								Body: &ttcpSyntax.ClassExpression_Value{
									Value: &ttcpSyntax.Class{
										Name: "test_prop_class",
										Expression: &ttcpSyntax.Expression{
											Operator: &ttcpSyntax.Expression_Property{
												Property: &ttcpSyntax.Condition{
													PropertyPath: "test_prop",
													Condition: &ttcpSyntax.Condition_IntEqual{
														IntEqual: 2,
													},
												},
											},
										},
									},
								},
							},
						},
					},
				},
			},
		},
	}
	solution, err := EvalExpression(
		expression,
		ClassFilterNone,
		devicesInfo,
		nil,
		nil,
		categoriesAndClassesCollection,
		nil,
		nil,
		true,
		"")
	if err != nil {
		t.Fatalf(err.Error())
	}
	t.Log(solution)
}
func TestExpressionPropertyIntLess(t *testing.T) {
	categoriesAndClassesCollection, err := ParseTtcpCategoryAndClassCollection([]string{
		testingtools.GetResourceInWorkspaceDir(t, "/go_chromium_org_chromiumos_config_ttcp/named_ttcp_classes_and_categories_dataset.zip")}, nil)
	if err != nil {
		t.Fatal(err)
	}

	expression := ttcpSyntax.CategoryExpression{
		Body: &ttcpSyntax.CategoryExpression_Value{
			Value: &ttcpSyntax.Category{
				Category: &ttcpSyntax.Category_Enumerated{
					Enumerated: &ttcpSyntax.EnumeratedCategory{
						Classes: []*ttcpSyntax.ClassExpression{
							{
								Body: &ttcpSyntax.ClassExpression_Value{
									Value: &ttcpSyntax.Class{
										Name: "c1",
										Expression: &ttcpSyntax.Expression{
											Operator: &ttcpSyntax.Expression_Property{
												Property: &ttcpSyntax.Condition{
													PropertyPath: "test_prop",
													Condition: &ttcpSyntax.Condition_IntLess{
														IntLess: 2,
													},
												},
											},
										},
									},
								},
							},
						},
					},
				},
			},
		},
	}
	solution, err := EvalExpression(
		expression,
		ClassFilterNone,
		devicesInfo,
		nil,
		nil,
		categoriesAndClassesCollection,
		nil,
		nil,
		true,
		"")
	if err != nil {
		t.Fatalf(err.Error())
	}
	t.Log(solution)
}

func TestExpressionPropertyIntLessOrEqual(t *testing.T) {
	categoriesAndClassesCollection, err := ParseTtcpCategoryAndClassCollection([]string{
		testingtools.GetResourceInWorkspaceDir(t, "/go_chromium_org_chromiumos_config_ttcp/named_ttcp_classes_and_categories_dataset.zip")}, nil)
	if err != nil {
		t.Fatal(err)
	}

	expression := ttcpSyntax.CategoryExpression{
		Body: &ttcpSyntax.CategoryExpression_Value{
			Value: &ttcpSyntax.Category{
				Category: &ttcpSyntax.Category_Enumerated{
					Enumerated: &ttcpSyntax.EnumeratedCategory{
						Classes: []*ttcpSyntax.ClassExpression{
							{
								Body: &ttcpSyntax.ClassExpression_Value{
									Value: &ttcpSyntax.Class{
										Name: "c1",
										Expression: &ttcpSyntax.Expression{
											Operator: &ttcpSyntax.Expression_Property{
												Property: &ttcpSyntax.Condition{
													PropertyPath: "test_prop",
													Condition: &ttcpSyntax.Condition_IntLessOrEqual{
														IntLessOrEqual: 2,
													},
												},
											},
										},
									},
								},
							},
						},
					},
				},
			},
		},
	}
	solution, err := EvalExpression(
		expression,
		ClassFilterNone,
		devicesInfo,
		nil,
		nil,
		categoriesAndClassesCollection,
		nil,
		nil,
		true,
		"")
	if err != nil {
		t.Fatalf(err.Error())
	}
	t.Log(solution)
}

func TestExpressionPropertyIntGreater(t *testing.T) {
	categoriesAndClassesCollection, err := ParseTtcpCategoryAndClassCollection([]string{
		testingtools.GetResourceInWorkspaceDir(t, "/go_chromium_org_chromiumos_config_ttcp/named_ttcp_classes_and_categories_dataset.zip")}, nil)
	if err != nil {
		t.Fatal(err)
	}
	expression := ttcpSyntax.CategoryExpression{
		Body: &ttcpSyntax.CategoryExpression_Value{
			Value: &ttcpSyntax.Category{
				Category: &ttcpSyntax.Category_Enumerated{
					Enumerated: &ttcpSyntax.EnumeratedCategory{
						Classes: []*ttcpSyntax.ClassExpression{
							{
								Body: &ttcpSyntax.ClassExpression_Value{
									Value: &ttcpSyntax.Class{
										Name: "c1",
										Expression: &ttcpSyntax.Expression{
											Operator: &ttcpSyntax.Expression_Property{
												Property: &ttcpSyntax.Condition{
													PropertyPath: "test_prop",
													Condition: &ttcpSyntax.Condition_IntGreater{
														IntGreater: 2,
													},
												},
											},
										},
									},
								},
							},
						},
					},
				},
			},
		},
	}
	solution, err := EvalExpression(
		expression,
		ClassFilterNone,
		devicesInfo,
		nil,
		nil,
		categoriesAndClassesCollection,
		nil,
		nil,
		true,
		"")
	if err != nil {
		t.Fatalf(err.Error())
	}
	t.Log(solution)
}

func TestExpressionPropertyIntGreaterOrEqual(t *testing.T) {
	categoriesAndClassesCollection, err := ParseTtcpCategoryAndClassCollection([]string{
		testingtools.GetResourceInWorkspaceDir(t, "/go_chromium_org_chromiumos_config_ttcp/named_ttcp_classes_and_categories_dataset.zip")}, nil)
	if err != nil {
		t.Fatal(err)
	}

	expression := ttcpSyntax.CategoryExpression{
		Body: &ttcpSyntax.CategoryExpression_Value{
			Value: &ttcpSyntax.Category{
				Category: &ttcpSyntax.Category_Enumerated{
					Enumerated: &ttcpSyntax.EnumeratedCategory{
						Classes: []*ttcpSyntax.ClassExpression{
							{
								Body: &ttcpSyntax.ClassExpression_Value{
									Value: &ttcpSyntax.Class{
										Name: "c1",
										Expression: &ttcpSyntax.Expression{
											Operator: &ttcpSyntax.Expression_Property{
												Property: &ttcpSyntax.Condition{
													PropertyPath: "test_prop",
													Condition: &ttcpSyntax.Condition_IntGreaterOrEqual{
														IntGreaterOrEqual: 2,
													},
												},
											},
										},
									},
								},
							},
						},
					},
				},
			},
		},
	}
	solution, err := EvalExpression(
		expression,
		ClassFilterNone,
		devicesInfo,
		nil,
		nil,
		categoriesAndClassesCollection,
		nil,
		nil,
		true,
		"")
	if err != nil {
		t.Fatalf(err.Error())
	}
	t.Log(solution)
}

func TestExpressionPropertyIntSet(t *testing.T) {
	categoriesAndClassesCollection, err := ParseTtcpCategoryAndClassCollection([]string{
		testingtools.GetResourceInWorkspaceDir(t, "/go_chromium_org_chromiumos_config_ttcp/named_ttcp_classes_and_categories_dataset.zip")}, nil)
	if err != nil {
		t.Fatal(err)
	}

	expression := ttcpSyntax.CategoryExpression{
		Body: &ttcpSyntax.CategoryExpression_Value{
			Value: &ttcpSyntax.Category{
				Category: &ttcpSyntax.Category_Enumerated{
					Enumerated: &ttcpSyntax.EnumeratedCategory{
						Classes: []*ttcpSyntax.ClassExpression{
							{
								Body: &ttcpSyntax.ClassExpression_Value{
									Value: &ttcpSyntax.Class{
										Name: "c1",
										Expression: &ttcpSyntax.Expression{
											Operator: &ttcpSyntax.Expression_Property{
												Property: &ttcpSyntax.Condition{
													PropertyPath: "test_prop",
													Condition: &ttcpSyntax.Condition_IntInSet{
														IntInSet: &ttcpSyntax.IntSet{
															Values: []int64{2, 4},
														},
													},
												},
											},
										},
									},
								},
							},
						},
					},
				},
			},
		},
	}
	solution, err := EvalExpression(
		expression,
		ClassFilterNone,
		devicesInfo,
		nil,
		nil,
		categoriesAndClassesCollection,
		nil,
		nil,
		true,
		"")
	if err != nil {
		t.Fatalf(err.Error())
	}
	t.Log(solution)
}

func TestExpressionCombinatorialCategory(t *testing.T) {
	categoriesAndClassesCollection, err := ParseTtcpCategoryAndClassCollection([]string{
		testingtools.GetResourceInWorkspaceDir(t, "/go_chromium_org_chromiumos_config_ttcp/named_ttcp_classes_and_categories_dataset.zip")}, nil)
	if err != nil {
		t.Fatal(err)
	}

	expression := ttcpSyntax.CategoryExpression{
		Body: &ttcpSyntax.CategoryExpression_Value{
			Value: &ttcpSyntax.Category{
				Category: &ttcpSyntax.Category_Combinatorial{
					Combinatorial: &ttcpSyntax.CombinatorialCategory{
						Subcategories: []*ttcpSyntax.CategoryExpression{
							{
								Body: &ttcpSyntax.CategoryExpression_Name{
									Name: "HWID:usb_hosts_field_revision_id:distinct_values",
								},
							},
							{
								Body: &ttcpSyntax.CategoryExpression_Name{
									Name: "HWID:tpm_field_compact_str:distinct_values_and_absent",
								},
							},
							{
								Body: &ttcpSyntax.CategoryExpression_Value{
									Value: &ttcpSyntax.Category{
										Category: &ttcpSyntax.Category_Enumerated{
											Enumerated: &ttcpSyntax.EnumeratedCategory{
												Classes: []*ttcpSyntax.ClassExpression{
													{
														Body: &ttcpSyntax.ClassExpression_Value{
															Value: &ttcpSyntax.Class{
																Name: "c1",
																Expression: &ttcpSyntax.Expression{
																	Operator: &ttcpSyntax.Expression_Property{
																		Property: &ttcpSyntax.Condition{
																			PropertyPath: "test_prop",
																			Condition: &ttcpSyntax.Condition_IntInSet{
																				IntInSet: &ttcpSyntax.IntSet{
																					Values: []int64{2, 4},
																				},
																			},
																		},
																	},
																},
															},
														},
													},
												},
											},
										},
									},
								},
							},
						},
					},
				},
			},
		},
	}
	solution, err := EvalExpression(
		expression,
		ClassFilterNone,
		devicesInfo,
		nil,
		nil,
		categoriesAndClassesCollection,
		nil,
		nil,
		true,
		"")
	if err != nil {
		t.Fatalf(err.Error())
	}
	t.Log(solution)
}

func TestExpressionUnionCategory(t *testing.T) {
	categoriesAndClassesCollection, err := ParseTtcpCategoryAndClassCollection([]string{
		testingtools.GetResourceInWorkspaceDir(t, "/go_chromium_org_chromiumos_config_ttcp/named_ttcp_classes_and_categories_dataset.zip")}, nil)
	if err != nil {
		t.Fatal(err)
	}

	expression := ttcpSyntax.CategoryExpression{
		Body: &ttcpSyntax.CategoryExpression_Value{
			Value: &ttcpSyntax.Category{
				Category: &ttcpSyntax.Category_Union{
					Union: &ttcpSyntax.UnionCategory{
						Subcategories: []*ttcpSyntax.CategoryExpression{
							{
								Body: &ttcpSyntax.CategoryExpression_Name{
									Name: "HWID:usb_hosts_field_revision_id:distinct_values",
								},
							},
							{
								Body: &ttcpSyntax.CategoryExpression_Name{
									Name: "HWID:tpm_field_compact_str:distinct_values_and_absent",
								},
							},
							{
								Body: &ttcpSyntax.CategoryExpression_Value{
									Value: &ttcpSyntax.Category{
										Category: &ttcpSyntax.Category_Enumerated{
											Enumerated: &ttcpSyntax.EnumeratedCategory{
												Classes: []*ttcpSyntax.ClassExpression{
													{
														Body: &ttcpSyntax.ClassExpression_Value{
															Value: &ttcpSyntax.Class{
																Name: "c1",
																Expression: &ttcpSyntax.Expression{
																	Operator: &ttcpSyntax.Expression_Property{
																		Property: &ttcpSyntax.Condition{
																			PropertyPath: "test_prop",
																			Condition: &ttcpSyntax.Condition_IntInSet{
																				IntInSet: &ttcpSyntax.IntSet{
																					Values: []int64{2, 4},
																				},
																			},
																		},
																	},
																},
															},
														},
													},
												},
											},
										},
									},
								},
							},
						},
					},
				},
			},
		},
	}
	t.Logf("0 - nb classes: %d", len(categoriesAndClassesCollection.Classes))
	t.Logf("0 - nb cat    : %d", len(categoriesAndClassesCollection.Categories))
	solution, err := EvalExpression(
		expression,
		ClassFilterNone,
		devicesInfo,
		nil,
		nil,
		categoriesAndClassesCollection,
		nil,
		nil,
		true,
		"")
	if err != nil {
		t.Fatalf(err.Error())
	}
	t.Log(solution)
}
