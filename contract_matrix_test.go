package zabbix

import (
	"encoding/csv"
	"encoding/json"
	"errors"
	"go/ast"
	"go/parser"
	"go/token"
	"maps"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"testing"
)

func readMatrix(t *testing.T, name string) map[string][]string {
	t.Helper()
	f, err := os.Open("testdata/contracts/" + name + ".tsv")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	reader := csv.NewReader(f)
	reader.Comma = '\t'
	reader.FieldsPerRecord = 4
	rows, err := reader.ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	data := make(map[string][]string)
	for _, row := range rows[1:] {
		if _, ok := data[row[0]]; ok {
			t.Fatalf("duplicate matrix row %q", row[0])
		}
		data[row[0]] = row[1:]
	}
	return data
}

func TestMethodMatrix(t *testing.T) {
	t.Parallel()
	data := readMatrix(t, "methods")
	if len(data) != 241 || len(methodVersions) != len(data) {
		t.Fatal("public method inventory changed")
	}
	counts := make(map[Version]int)
	for method, row := range data {
		for _, version := range []Version{Version74, Version80} {
			supported := row[0] == "both" || row[0] == string(version)
			if version.Supports(method) != supported {
				t.Errorf("%s for %s", method, version)
			}
			if supported {
				counts[version]++
			}
		}
		namespace, operation, _ := strings.Cut(row[1], ".")
		receiver := reflect.TypeFor[*Client]()
		if namespace != "Client" {
			factory, ok := receiver.MethodByName(namespace)
			if !ok || factory.Type.NumOut() != 1 {
				t.Fatalf("missing namespace %q", namespace)
			}
			receiver = factory.Type.Out(0)
		}
		api, ok := receiver.MethodByName(operation)
		if !ok {
			t.Fatalf("missing binding %s for %s", row[1], method)
		}
		if operation == "Get" {
			checkQueryContract(t, method, api, row[2])
		}
	}
	if counts[Version74] != 229 || counts[Version80] != 231 {
		t.Errorf("method counts %v", counts)
	}
}

func checkQueryContract(t *testing.T, method string, get reflect.Method, keys string) {
	t.Helper()
	receiver := get.Type.In(0)
	fields := make(map[string]bool)
	if get.Type.NumIn() > 2 {
		for _, f := range reflect.VisibleFields(get.Type.In(2)) {
			name, _, _ := strings.Cut(f.Tag.Get("json"), ",")
			fields[name] = true
			if strings.HasPrefix(name, "select") && f.Type == reflect.TypeFor[any]() {
				if _, ok := querySelectors[method][name]; !ok {
					t.Errorf("%s missing selector %s", method, name)
				}
			}
		}
	} else {
		_, fields["output"] = receiver.MethodByName("GetFields")
	}
	_, fields["countOutput"] = receiver.MethodByName("Count")
	_, fields["preservekeys"] = receiver.MethodByName("GetMap")
	_, fields["groupBy"] = receiver.MethodByName("CountByObject")
	_, fields["globalmacro"] = receiver.MethodByName("GetGlobal")
	fields["globalmacroids"] = fields["globalmacro"]
	declared := make(map[string]bool)
	for key := range strings.SplitSeq(keys, ",") {
		param, version, _ := strings.Cut(key, "@")
		declared[param] = true
		if !fields[param] {
			t.Errorf("%s missing parameter %s", method, key)
		}
		if (version == "8") != slices.Contains(addedArguments[method], param) {
			t.Errorf("%s version guard for %s", method, key)
		}
	}
	// Two filters are implemented by both pinned services but absent from
	// their manual tables. A service default alone is not proof of filtering.
	for key, present := range fields {
		if !present || declared[key] || method == "triggerprototype.get" && key == "itemids" || method == "valuemap.get" && key == "hostids" {
			continue
		}
		t.Errorf("%s exposes undocumented parameter %q", method, key)
	}
	for key := range querySelectors[method] {
		if !fields[key] {
			t.Errorf("%s has stale selector %q", method, key)
		}
	}
	if count, ok := receiver.MethodByName("Count"); ok {
		for _, f := range reflect.VisibleFields(count.Type.In(2)) {
			key, _, _ := strings.Cut(f.Tag.Get("json"), ",")
			if !fields[key] || strings.HasPrefix(key, "select") || key == "output" {
				t.Errorf("%s count has invalid filter %q", method, key)
			}
		}
	}
}

func TestWireFieldMatrix(t *testing.T) {
	t.Parallel()
	data := readMatrix(t, "fields")
	paths, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	for _, path := range paths {
		if strings.HasSuffix(path, "_test.go") {
			continue
		}
		file, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.SkipObjectResolution)
		if err != nil {
			t.Fatal(err)
		}
		for decl := range ast.Preorder(file) {
			spec, ok := decl.(*ast.TypeSpec)
			if !ok || !spec.Name.IsExported() {
				continue
			}
			model, ok := spec.Type.(*ast.StructType)
			if !ok {
				continue
			}
			keys := wireKeys(t, model)
			if len(keys) == 0 {
				continue
			}
			name := spec.Name.Name
			var want []string
			for _, column := range data[name] {
				if column != "-" {
					want = append(want, strings.Split(column, ",")...)
				}
			}
			slices.Sort(want)
			if !slices.Equal(keys, want) {
				t.Errorf("%s.%s: check fields.tsv against JSON tags", path, name)
			}
			delete(data, name)
		}
	}
	if len(data) != 0 {
		t.Errorf("stale models %v", slices.Sorted(maps.Keys(data)))
	}
}

func wireKeys(t *testing.T, model *ast.StructType) []string {
	t.Helper()
	var keys []string
	for _, field := range model.Fields.List {
		if field.Tag == nil {
			continue
		}
		raw, err := strconv.Unquote(field.Tag.Value)
		if err != nil {
			t.Fatal(err)
		}
		name, _, _ := strings.Cut(reflect.StructTag(raw).Get("json"), ",")
		if name != "" && name != "-" {
			keys = append(keys, name)
		}
	}
	slices.Sort(keys)
	return keys
}

// Use the independent field inventory to cover object properties inherited
// from create/update, as well as the direct arguments listed in the manual.
func TestVersionedParameterMatrix(t *testing.T) {
	t.Parallel()
	models := readMatrix(t, "fields")
	for method, row := range readMatrix(t, "methods") {
		if row[0] != "both" {
			continue
		}
		for key := range strings.SplitSeq(row[2], ",") {
			if field, ok := strings.CutSuffix(key, "@8"); ok {
				checkParameterGuard(t, method, field)
			}
		}
		name, op, _ := strings.Cut(row[1], ".")
		checkModelGuards(t, method, models[name+op+"Params"])
		if op == "Get" {
			checkModelGuards(t, method, models[name+"CountParams"])
		}
	}
}

func checkModelGuards(t *testing.T, method string, row []string) {
	t.Helper()
	if len(row) == 0 || row[2] == "-" {
		return
	}
	for field := range strings.SplitSeq(row[2], ",") {
		checkParameterGuard(t, method, field)
	}
}

func checkParameterGuard(t *testing.T, method, field string) {
	t.Helper()
	// A present null must not be mistaken for omission.
	body, err := json.Marshal(map[string]any{field: nil})
	if err != nil {
		t.Fatal(err)
	}
	err = checkVersionedParams(Version74, method, body)
	compat, ok := errors.AsType[*CompatibilityError](err)
	if !needsParameterCheck(Version74, method) || !ok || !errors.Is(err, ErrUnsupportedParameter) || compat.Parameter != field {
		t.Errorf("7.4 missing guard for %s.%s", method, field)
	}
}
