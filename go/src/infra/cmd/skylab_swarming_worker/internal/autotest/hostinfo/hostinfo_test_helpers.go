package hostinfo

import (
	"encoding/json"
	"reflect"
)

// fromJSON wraps Unmarshal with a more convenient api for testing
func fromJSON(input string) *HostInfo {
	out, err := Unmarshal([]byte(input))
	if err != nil {
		panic(err)
	}
	return out
}

// toJSON wraps Marshal with a more convenient api for testing
func toJSON(hi *HostInfo) string {
	bytes, err := Marshal(hi)
	if err != nil {
		panic(err)
	}
	return string(bytes)
}

// eqJsonStr determines whether two strings are structurally equal
// as JSON
func eqJSONStr(a string, b string) bool {
	f := func(s string) interface{} {
		bytes := []byte(s)
		var out interface{}
		if err := json.Unmarshal(bytes, &out); err != nil {
			panic(err)
		}
		return out
	}
	return reflect.DeepEqual(f(a), f(b))
}

// hostinfoStructurallyEqual -- compare two normalized HostInfos for structural equality.
func hostinfoStructurallyEqual(a *HostInfo, b *HostInfo) bool {
	var aCopy HostInfo
	var bCopy HostInfo
	aCopy = *a
	bCopy = *b
	ensureDefaultFieldValues(&aCopy)
	ensureDefaultFieldValues(&bCopy)
	return reflect.DeepEqual(aCopy, bCopy)
}
