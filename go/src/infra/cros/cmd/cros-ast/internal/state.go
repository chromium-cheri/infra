// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package internal

import (
	"go/ast"
	"go/token"
	"infra/cros/cmd/cros-ast/internal/astloader"
	"infra/cros/cmd/cros-ast/internal/helpers"
	"log"
	"path/filepath"
	"reflect"
	"strings"
	"unicode"
)

var NUMFIXTURESFOUND = 0
var NUMTESTSFOUND = 0

type StateKeeper struct {
	Tests    map[string]*File
	Fixtures map[string]*File

	PackageTree *PackageTree
	Loader      astloader.ASTLoader
}

func NewStateKeeper(rootDir string) StateKeeper {
	return StateKeeper{
		Tests:       map[string]*File{},
		Fixtures:    map[string]*File{},
		PackageTree: NewPackageTree(rootDir),
		Loader:      astloader.NewFileLoader(rootDir),
	}
}

func (sk *StateKeeper) Initialize() {
	sk.initializeDecls()
	sk.initializeTestsAndFixtures()
	// a := "chromiumos/tast/local/audio"
	// packageTree := sk.PackageTree
	// for _, b := range strings.Split(a, "/") {
	// 	packageTree, _ = packageTree.SubPackages[b]
	// }
	log.Println("Num tests: ", len(sk.Tests), " ", NUMTESTSFOUND)
	log.Println("Num fixtures: ", len(sk.Fixtures), " ", NUMFIXTURESFOUND)

	sk.AnalyzeTestForHardwareDependency("example.Pass")
}

func (sk *StateKeeper) AnalyzeTestForHardwareDependency(testName string) bool {
	log.Println(testName)
	test := sk.Tests[testName]
	_ = NewTestAnalzer(sk, test)
	// _, testFileAst, _ := sk.Loader.GetAST(test.Path)
	for functionName, _ := range test.PublicFunctions {
		log.Println(functionName)
	}
	for functionName, _ := range test.PrivateFunctions {
		log.Println(functionName)
	}
	return false
}

func (sk *StateKeeper) AnalyzeFunctionForHardwareDependency(function *Function, decl *ast.FuncDecl) bool {

	return false
}

func (sk *StateKeeper) initializeTestsAndFixtures() {
	sk.findTestsAndFixtures(sk.PackageTree)
}

func (sk *StateKeeper) findTestsAndFixtures(packageTree *PackageTree) {
	for _, file := range packageTree.Files {
		if _, ok := file.PrivateFunctions["init"]; ok {
			_, fileAST, err := sk.Loader.GetAST(file.Path)
			if err != nil {
				log.Fatal("Could not find file: ", file.Path)
			}
			calls := helpers.ExtractCallExprsFromFunc(
				helpers.ExtractFuncDeclsFromFile(fileAST)["init"],
			)
			if call, ok := calls["testing.AddTest"]; ok {
				sk.addTestFile(file, call)
			} else if call, ok := calls["testing.AddFixture"]; ok {
				sk.addFixtureFile(file, fileAST, call)
			}
		}
	}
	for _, subPackageTree := range packageTree.SubPackages {
		sk.findTestsAndFixtures(subPackageTree)
	}
}

func (sk *StateKeeper) addTestFile(file *File, addTestCall *ast.CallExpr) {
	NUMTESTSFOUND += 1
	paramsMap := helpers.ExtractParamsForAddTestAndAddFixture(addTestCall)
	testNames := []string{}
	testFuncName := helpers.ParseIdentityFromExpr(paramsMap["Func"]).ToString()
	if paramsArg, ok := paramsMap["Params"]; ok {
		for _, params := range helpers.ExtractTestingParams(paramsArg) {
			if name, ok := params["Name"]; ok {
				name_ := helpers.ParseIdentityFromExpr(name)
				testNames = append(testNames, testFuncName+"."+name_.ToString())
			} else {
				testNames = append(testNames, testFuncName)
			}
		}
	} else {
		testNames = append(testNames, testFuncName)
	}

	dirs := strings.Split(file.Path, "/")
	tastGroup := dirs[len(dirs)-2]
	for _, testName := range testNames {
		longTestName := tastGroup + "." + testName
		if _, ok := sk.Tests[longTestName]; ok {
			log.Fatal("Duplicate Name: ", longTestName)
		}
		sk.Tests[longTestName] = file
	}
}

func (sk *StateKeeper) addFixtureFile(file *File, fileAst *ast.File, addFixtureCall *ast.CallExpr) {
	NUMFIXTURESFOUND += 1
	fixtureName := sk.getFixtureName(file, fileAst, addFixtureCall)
	if fixtureName != "" {
		sk.Fixtures[fixtureName] = file
	}
}

func (sk *StateKeeper) getFixtureName(file *File, fileAst *ast.File, addFixtureCall *ast.CallExpr) string {
	paramsMap := helpers.ExtractParamsForAddTestAndAddFixture(addFixtureCall)
	fixtureName := paramsMap["Name"]
	switch nameExpr := fixtureName.(type) {
	case *ast.BasicLit:
		return nameExpr.Value
	case *ast.Ident:
		// Variable within the file/package.
		identName := nameExpr.Name
		if constant, ok := file.PrivateConstants[identName]; ok {
			return constant.Value
		} else if constant, ok := file.PublicConstants[identName]; ok {
			return constant.Value
		} else if constant, ok := sk.FetchPackage(file.Path).Constants[identName]; ok {
			return constant.Value
		}
	case *ast.SelectorExpr:
		// Assume pattern of <import>.<ident>
		// eg. X and one Sel
		selectorString := helpers.ParseIdentityFromExpr(nameExpr).ToString()
		parts := strings.Split(selectorString, ".")
		if len(parts) > 1 {
			if imp, ok := file.Imports[parts[0]]; ok {
				return sk.FetchConstant(imp.Path, parts[1]).Value
			}
		}
	default:
	}
	return ""
}

func (sk *StateKeeper) FetchPackage(path string) *PackageTree {
	dirs := strings.Split(path, "/")
	if filepath.Ext(dirs[len(dirs)-1]) == ".go" {
		dirs = dirs[0 : len(dirs)-1]
	}
	packageTree := sk.PackageTree
	for _, dir := range dirs {
		nextPackage, ok := packageTree.SubPackages[dir]
		if !ok {
			next// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package = NewPackageTree(dir)
			packageTree.SubPackages[dir] = nextPackage
		}
		packageTree = nextPackage
	}
	return packageTree
}

func (sk *StateKeeper) FetchConstant(path, identifier string) *Constant {
	return sk.FetchPackage(path).Constants[identifier]
}

func (sk *StateKeeper) initializeDecls() {
	sk.Loader.WalkASTs(func(path string, fest *token.FileSet, file *ast.File) {
		parts := strings.Split(path, "/")
		dirs := parts[0 : len(parts)-1]
		filename := parts[len(parts)-1]
		packageTree := sk.PackageTree
		for _, dir := range dirs {
			nextPackage, ok := packageTree.SubPackages[dir]
			if !ok {
				next// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package = NewPackageTree(dir)
				packageTree.SubPackages[dir] = nextPackage
			}
			packageTree = nextPackage
		}
		// log.Println(packageTree.Name, " ", filename)
		file_ := NewFile(packageTree, path)
		packageTree.Files[filename] = file_
		for _, untypeDecl := range file.Decls {
			switch decl := untypeDecl.(type) {
			case *ast.FuncDecl:
				function := NewFunction(file_)
				functionName := decl.Name.Name
				receiver := helpers.ExtractFuncReceiver(decl)
				if receiver != "" {
					functionName = receiver + "." + functionName
				}
				for _, r := range decl.Name.Name {
					if unicode.IsLower(r) {
						file_.PrivateFunctions[functionName] = function
					} else {
						file_.PublicFunctions[functionName] = function
						packageTree.Functions[functionName] = function
					}
					break
				}
			case *ast.GenDecl:
				switch decl.Tok {
				case token.IMPORT:
					for _, spec := range decl.Specs {
						imp := NewImport(file_, spec)
						file_.Imports[imp.Identifier] = imp
					}
				case token.CONST:
					for _, spec := range decl.Specs {
						constants := NewConstants(file_, spec)
						for _, constant := range constants {
							for _, r := range constant.Name {
								if unicode.IsLower(r) {
									file_.PrivateConstants[constant.Name] = constant
								} else {
									file_.PublicConstants[constant.Name] = constant
									packageTree.Constants[constant.Name] = constant
								}
								break
							}
						}
					}
				case token.TYPE:
				case token.VAR:
				default:
					log.Fatal("Unexpected GenDecl.Tok type encountered:", reflect.TypeOf(decl.Tok))
				}
			default:
				log.Fatal("Unexpected Decl type encountered:", reflect.TypeOf(decl))
			}
		}
	})
}
