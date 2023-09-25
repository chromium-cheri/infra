// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

import (
	"go/ast"
	"go/parser"
	"go/token"
	"infra/cros/cmd/cros-ast/internal"
	astloader "infra/cros/cmd/cros-ast/internal/ast-loader"
	"log"
	"reflect"
	"strings"
	"time"
)

func main() {
	start := time.Now()
	defer func() {
		log.Println(time.Now().Sub(start).Seconds())
	}()

	// local := "/usr/local/google/home/cdelagarza/temptesting/tast-tests/src/chromiumos/tast/local/bundles/cros/"
	// remote := "/usr/local/google/home/cdelagarza/temptesting/tast-tests/src/chromiumos/tast/remote/bundles/cros/"

	log.SetFlags(log.LstdFlags | log.Lshortfile)

	sk := internal.NewStateKeeper("/usr/local/google/home/cdelagarza/temptesting/tast-tests/src/")
	sk.Initialize()

	// tastTests := map[string]TastTestFileInfo{}
	// for k, v := range mapTastTests(local) {
	// 	if _, ok := tastTests[k]; ok {
	// 		log.Fatal("Tast test already mapped: ", k, " ", v.Path)
	// 	}
	// 	tastTests[k] = v
	// }
	// for k, v := range mapTastTests(remote) {
	// 	if t, ok := tastTests[k]; ok {
	// 		log.Fatal("Tast test already mapped: ", k, " ", t.Path, " ", v.Path)
	// 	}
	// 	tastTests[k] = v
	// }

	// for k, _ := range tastTests {
	// 	log.Println(k)
	// }

	// filepath.Walk(path, func(path string, info os.FileInfo, err error) error {
	// 	if err != nil {
	// 		log.Fatalf(err.Error())
	// 	}
	// 	if info.IsDir() {
	// 		numDirs += 1
	// 	} else {
	// 		numFiles += 1
	// 		if filepath.Ext(info.Name()) == ".go" {
	// 			log.Printf("File Name: %s\n", path)
	// 			numGoFiles += 1
	// 			analyzeTastTestFile(path)
	// 		}
	// 	}
	// 	return nil
	// })
	// log.Println(numDirs)
	// log.Println(numFiles)
	// log.Println(numGoFiles)

	// fixtures := []string{}
	// for _, untypedDecl := range tree.Decls {
	// 	switch dcl := untypedDecl.(type) {
	// 	case *ast.FuncDecl:
	// 		if dcl.Name.Name == "init" {
	// 			call := findCallWithinFunc(dcl, &SelectorDetail{Selector: "testing", Identity: "AddTest"})
	// 			if call == nil {
	// 				log.Fatal("Failed to find testing.AddTest within init()")
	// 			}
	// 			doThingsWithCall(call)
	// 		}
	// 	default:
	// 		continue
	// 	}
	// }
	// for _, fixture := range fixtures {
	// 	fmt.Println(fixture)
	// }
}

type TastTestFileInfo struct {
	Path string
}

func mapTastTests(root string) map[string]TastTestFileInfo {
	infos := make(map[string]TastTestFileInfo)

	loader := astloader.NewFileLoader(root)
	loader.WalkASTs(func(path string, fset *token.FileSet, file *ast.File) {
		if ok, testFuncNames := hasTestingAddTest(file); ok {
			dirs := strings.Split(path, "/")
			tastGroup := dirs[len(dirs)-2]
			for _, testFuncName := range testFuncNames {
				infos[tastGroup+"."+testFuncName] = TastTestFileInfo{
					Path: path,
				}
			}
		}
	})

	return infos
}

func hasTestingAddTest(tree *ast.File) (bool, []string) {
	found := false
	testFuncNames := []string{}
	if decl, ok := extractFuncDecls(tree)["init"]; ok {
		if _, ok := extractCallExprsFromFunc(decl)["testing.AddTest"]; ok {
			found = true
			params := extractAddTestParams(decl)
			testFuncName := parseIdentityFromExpr(params["Func"]).ToString()
			if paramsArg, ok := params["Params"]; ok {
				for _, params_ := range extractTestingParams(paramsArg) {
					if name, ok := params_["Name"]; ok {
						name_ := parseIdentityFromExpr(name)
						testFuncNames = append(testFuncNames, testFuncName+"."+name_.ToString())
					} else {
						testFuncNames = append(testFuncNames, testFuncName)
					}
				}
			} else {
				testFuncNames = append(testFuncNames, testFuncName)
			}
		}
	}
	return found, testFuncNames
}

func extractTestingParams(node ast.Expr) []map[string]ast.Expr {
	paramsList := []map[string]ast.Expr{}

	params := map[string]ast.Expr{}
	ast.Inspect(node, func(n ast.Node) bool {
		switch node := n.(type) {
		case *ast.CompositeLit:
			params = map[string]ast.Expr{}
		case *ast.KeyValueExpr:
			k, v := extractKeyValue(node)
			params[k] = v
			return false
		default:
		}
		return true
	})
	paramsList = append(paramsList, params)

	return paramsList
}

func extractFuncDecls(tree *ast.File) map[string]*ast.FuncDecl {
	decls := map[string]*ast.FuncDecl{}

	ast.Inspect(tree, func(n ast.Node) bool {
		switch node := n.(type) {
		case *ast.FuncDecl:
			decls[node.Name.Name] = node
			return false
		default:
			return true
		}
	})

	return decls
}

func extractCallExprsFromFunc(decl *ast.FuncDecl) map[string]*ast.CallExpr {
	calls := map[string]*ast.CallExpr{}

	ast.Inspect(decl, func(n ast.Node) bool {
		switch node := n.(type) {
		case *ast.CallExpr:
			call := parseIdentityFromExpr(node.Fun)
			calls[call.ToString()] = node
			return false
		default:
			return true
		}
	})

	return calls
}

func extractAddTestParams(decl *ast.FuncDecl) map[string]ast.Expr {
	params := make(map[string]ast.Expr)

	ast.Inspect(decl, func(n ast.Node) bool {
		switch node := n.(type) {
		case *ast.KeyValueExpr:
			k, v := extractKeyValue(node)
			params[k] = v
			return false
		default:
			return true
		}
		return true
	})

	return params
}

func analyzeTastTestFile(path string) {
	fset := token.NewFileSet()
	tree, err := parser.ParseFile(fset, path, nil, 0)
	if err != nil {
		panic(err)
	}

	decls := map[string]*ast.FuncDecl{}

	ast.Inspect(tree, func(n ast.Node) bool {
		switch node := n.(type) {
		case *ast.FuncDecl:
			decls[node.Name.Name] = node
		default:
			return true
		}
		return true
	})

	for declName, v := range decls {
		if declName == "init" {
			calls := map[string]*ast.CallExpr{}
			execCalls := []*ast.CallExpr{}
			testexecCalls := []*ast.CallExpr{}
			// vars := map[string]ast.Node{}
			ast.Inspect(v, func(n ast.Node) bool {
				switch node := n.(type) {
				case *ast.CallExpr:
					call := parseIdentityFromExpr(node.Fun)
					switch call.ToString() {
					case "exec.Command":
						execCalls = append(execCalls, node)
					case "testexec.CommandContext":
						testexecCalls = append(testexecCalls, node)
					case "":
						// log.Println("FuncLit")
					default:
						calls[call.ToString()] = node
					}
				// case *ast.ValueSpec:
				// 	for _, name := range node.Names {
				// 		value := parseIdentityFromExpr(name)
				// 		vars[value.ToString()] = node
				// 	}
				// case *ast.AssignStmt:
				// 	for _, untypedExpr := range node.Lhs {
				// 		value := parseIdentityFromExpr(untypedExpr)
				// 		vars[value.ToString()] = node
				// 	}
				default:
					return true
				}
				return true
			})

			call, ok := calls["testing.AddTest"]
			if ok {
				analyzeAddTestCall(call)
			}
		}
	}
}

func analyzeAddTestCall(call *ast.CallExpr) {
	for _, arg := range call.Args {
		testArgs := map[string]ast.Node{}
		argName := ""
		ast.Inspect(arg, func(n ast.Node) bool {
			switch typeNode := n.(type) {
			case *ast.KeyValueExpr:
				k, v := extractKeyValue(typeNode)
				testArgs[k] = v
				return false
			case *ast.UnaryExpr:
			case *ast.CompositeLit:
				argName = parseIdentityFromExpr(typeNode.Type).ToString()
				return argName == "testing.Test"
			case *ast.SelectorExpr:
			case *ast.Ident:
			case nil:
			default:
				log.Println("Unhandled element within AddTest:", reflect.TypeOf(typeNode))
			}
			return true
		})

		if argName == "testing.Test" {
			if _, ok := testArgs["HardwareDeps"]; ok {
				log.Println("HardwareDeps present")
			}
			if params, ok := testArgs["Params"]; ok {
				fixtures := map[string]struct{}{}
				ast.Inspect(params, func(n ast.Node) bool {
					switch typedNode := n.(type) {
					case *ast.CompositeLit:
					case *ast.ArrayType:
					case *ast.SelectorExpr:
					case *ast.Ident:
					case *ast.KeyValueExpr:
						k, v := extractKeyValue(typedNode)
						if k == "Fixture" {
							switch fixture := v.(type) {
							case *ast.BasicLit:
								fixtures[fixture.Value] = struct{}{}
							default:
							}
						}
						return false
					case nil:
					default:
						log.Println("Unhandled param in Test.Params:", reflect.TypeOf(typedNode))
					}
					return true
				})
				for fixture, _ := range fixtures {
					log.Println("Fixture:", fixture)
				}
			}
		}
	}
}

func doThingsWithCall(call *ast.CallExpr) {
	for _, untypedArg := range call.Args {
		switch arg := untypedArg.(type) {
		case *ast.UnaryExpr:
			doThingsWithExpr(arg.X)
		default:
			log.Println("Unhandled argument expression:", reflect.TypeOf(arg))
		}
	}
}

func buildElementMapFromComposite(composite *ast.CompositeLit) map[string]ast.Expr {
	elems := map[string]ast.Expr{}
	switch t := composite.Type.(type) {
	case *ast.SelectorExpr:
		for _, elt := range composite.Elts {
			k, v := extractKeyValue(elt)
			// log.Println("Key:", k)
			elems[k] = v
		}
	case *ast.ArrayType:
		log.Println(isElementStruct(t.Elt))
		// for _, elt := range composite.Elts {
		// }
	default:
		log.Println("Unhandled composite type:", reflect.TypeOf(t))
	}
	return elems
}

func isElementStruct(untypedExpr ast.Expr) bool {
	switch expr := untypedExpr.(type) {
	case *ast.SelectorExpr:
		log.Println("selector")
		return isElementStruct(expr.Sel)
	case *ast.Ident:
		if expr.Obj == nil {
			return false
		}
		return reflect.ValueOf(*expr.Obj).Kind() == reflect.Struct
	default:
		log.Println("Unhandled element:", reflect.TypeOf(expr))
	}
	return false
}

func extractKeyValue(untypedExpr ast.Expr) (string, ast.Expr) {
	switch expr := untypedExpr.(type) {
	case *ast.KeyValueExpr:
		key, _ := extractKeyValue(expr.Key)
		return key, expr.Value
	case *ast.Ident:
		return expr.Name, nil
	default:
		log.Println("Unhandled expression:", reflect.TypeOf(expr))
	}
	return "", nil
}

func doThingsWithExpr(untypedExpr ast.Expr) {
	switch expr := untypedExpr.(type) {
	case *ast.CompositeLit:
		elems := buildElementMapFromComposite(expr)
		if elem, ok := elems["Vars"]; ok {
			doThingsWithExpr(elem)
		}
	default:
		log.Println("Unhandled expression:", reflect.TypeOf(expr))
	}
}

func findCallWithinFunc(fun *ast.FuncDecl, lookupCall *SelectorDetail) *ast.CallExpr {
	for _, untypedStmt := range fun.Body.List {
		switch stmt := untypedStmt.(type) {
		case *ast.ExprStmt:
			switch expr := stmt.X.(type) {
			case *ast.CallExpr:
				call := parseIdentityFromExpr(expr.Fun)
				if call.Identity == lookupCall.Identity && call.Selector == lookupCall.Selector {
					return expr
				}
			default:
				log.Println("Unhandled expression:", reflect.TypeOf(expr))
			}
		default:
			log.Println("Unhandled statement:", reflect.TypeOf(stmt))
		}
	}

	return nil
}

type SelectorDetail struct {
	Selector *SelectorDetail
	Identity string
}

func (sd *SelectorDetail) ToString() string {
	str := sd.Identity
	if sd.Selector != nil {
		str = sd.Selector.ToString() + "." + str
	}
	return str
}

func parseIdentityFromExpr(untypedExpr ast.Expr) *SelectorDetail {
	selectorDetail := &SelectorDetail{}
	switch expr := untypedExpr.(type) {
	case *ast.CallExpr:
		return parseIdentityFromExpr(expr.Fun)
	case *ast.SelectorExpr:
		selectorDetail.Selector = parseIdentityFromExpr(expr.X)
		selectorDetail.Identity = expr.Sel.Name
	case *ast.Ident:
		selectorDetail.Identity = expr.Name
	case *ast.IndexExpr:
		return parseIdentityFromExpr(expr.X)
	case *ast.FuncLit:
		return selectorDetail
	case *ast.ArrayType:
		return parseIdentityFromExpr(expr.Elt)
	case *ast.TypeAssertExpr:
		return parseIdentityFromExpr(expr.X)
	case *ast.ParenExpr:
		log.Fatal(expr.X)
	case *ast.BasicLit:
		if expr.Kind == token.STRING {
			selectorDetail.Identity = expr.Value[1 : len(expr.Value)-1]
		} else {
			selectorDetail.Identity = expr.Value
		}
	default:
		log.Fatal("Expected type:", reflect.TypeOf(ast.Ident{}), "|", reflect.TypeOf(ast.SelectorExpr{}), " Got type:", reflect.TypeOf(expr))
	}
	return selectorDetail
}

func parseArrayCompositeLiteral(array *ast.CompositeLit) {

}
