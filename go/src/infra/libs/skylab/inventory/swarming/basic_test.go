package swarming

import (
	"testing"
)

func Test_assignLastBoolValueAndDropKey_WhenKeyIsNotExist(t *testing.T) {
	t.Parallel()

	dims := Dimensions{
		"SomeKey": {"True"},
	}
	field := true
	newDims := assignLastBoolValueAndDropKey(dims, &field, "NotExistKey")

	if len(newDims) != 1 {
		t.Error("Collection changed unexpected")
	}
	if !field {
		t.Error("Value changed unexpected")
	}

	field = false
	newDims = assignLastBoolValueAndDropKey(dims, &field, "NotExistKey2")

	if len(newDims) != 1 {
		t.Error("Collection changed unexpected")
	}
	if field {
		t.Error("Value changed unexpected")
	}
}

func Test_assignLastBoolValueAndDropKey_WhenKeyIsExist(t *testing.T) {
	t.Parallel()

	dims := Dimensions{
		"TestKey": {"False"},
		"SomeKey": {"True"},
	}
	field := true
	newDims := assignLastBoolValueAndDropKey(dims, &field, "TestKey")

	if len(newDims) != 1 {
		t.Error("Collection did not changed. Expected only left SomeKey")
	}
	if field {
		t.Error("Value did not changed. Expected field equal 'False'")
	}

	dims["TestKey"] = []string{"True"}
	field = false
	newDims = assignLastBoolValueAndDropKey(dims, &field, "TestKey")

	if len(newDims) != 1 {
		t.Error("Collection did not changed. Expected only left SomeKey")
	}
	if !field {
		t.Error("Value did not changed. Expected field equal 'True'")
	}
}

func Test_assignLastBoolValue_WhenKeyIsNotExist(t *testing.T) {
	t.Parallel()

	dims := Dimensions{
		"SomeKey": {"True"},
	}
	field := true
	newDims := assignLastBoolValue(dims, &field, "NotExistKey")

	if len(newDims) != 1 {
		t.Error("Collection changed unexpected")
	}
	if !field {
		t.Error("Value changed unexpected")
	}

	field = false
	newDims = assignLastBoolValue(dims, &field, "NotExistKey2")

	if len(newDims) != 1 {
		t.Error("Collection changed unexpected")
	}
	if field {
		t.Error("Value changed unexpected")
	}
}

func Test_assignLastBoolValue_WhenKeyIsExist(t *testing.T) {
	t.Parallel()

	dims := Dimensions{
		"TestKey": {"False"},
		"SomeKey": {"True"},
	}
	field := true
	newDims := assignLastBoolValue(dims, &field, "TestKey")

	if len(newDims) != 2 {
		t.Error("Collection did not changed. Expected only left SomeKey")
	}
	if field {
		t.Error("Value did not changed. Expected field equal 'False'")
	}

	dims["TestKey"] = []string{"True"}
	field = false
	newDims = assignLastBoolValue(dims, &field, "TestKey")

	if len(newDims) != 2 {
		t.Error("Collection did not changed. Expected only left SomeKey")
	}
	if !field {
		t.Error("Value did not changed. Expected field equal 'True'")
	}
}
