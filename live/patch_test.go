package live

import (
	"encoding/json"
	"reflect"
	"testing"

	"github.com/stretchr/testify/require"
)

func document(t *testing.T, encoded string) any {
	t.Helper()
	value, err := parsed([]byte(encoded))
	require.NoError(t, err)
	return value
}

func encoded(t *testing.T, value any) string {
	t.Helper()
	body, err := json.Marshal(value)
	require.NoError(t, err)
	return string(body)
}

// patchedAs applies patch to original and checks that original is as it was.
func patchedAs(t *testing.T, original, patch string) (any, error) {
	t.Helper()
	before := document(t, original)
	patched, err := applyPatch(before, document(t, patch))
	require.JSONEq(t, original, encoded(t, before), "applyPatch changed the document it was given")
	return patched, err
}

func TestAppliesRFC6902AppendixA(t *testing.T) {
	t.Parallel()
	for _, example := range []struct {
		name, document, patch, expected string
	}{
		{"A.1 adds an object member", `{"foo":"bar"}`, `[{"op":"add","path":"/baz","value":"qux"}]`, `{"baz":"qux","foo":"bar"}`},
		{"A.2 adds an array element", `{"foo":["bar","baz"]}`, `[{"op":"add","path":"/foo/1","value":"qux"}]`, `{"foo":["bar","qux","baz"]}`},
		{"A.3 removes an object member", `{"baz":"qux","foo":"bar"}`, `[{"op":"remove","path":"/baz"}]`, `{"foo":"bar"}`},
		{"A.4 removes an array element", `{"foo":["bar","qux","baz"]}`, `[{"op":"remove","path":"/foo/1"}]`, `{"foo":["bar","baz"]}`},
		{"A.5 replaces a value", `{"baz":"qux","foo":"bar"}`, `[{"op":"replace","path":"/baz","value":"boo"}]`, `{"baz":"boo","foo":"bar"}`},
		{
			"A.6 moves a value",
			`{"foo":{"bar":"baz","waldo":"fred"},"qux":{"corge":"grault"}}`,
			`[{"op":"move","from":"/foo/waldo","path":"/qux/thud"}]`,
			`{"foo":{"bar":"baz"},"qux":{"corge":"grault","thud":"fred"}}`,
		},
		{
			"A.7 moves an array element",
			`{"foo":["all","grass","cows","eat"]}`,
			`[{"op":"move","from":"/foo/1","path":"/foo/3"}]`,
			`{"foo":["all","cows","eat","grass"]}`,
		},
		{
			"A.8 passes a test",
			`{"baz":"qux","foo":["a",2,"c"]}`,
			`[{"op":"test","path":"/baz","value":"qux"},{"op":"test","path":"/foo/1","value":2}]`,
			`{"baz":"qux","foo":["a",2,"c"]}`,
		},
		{"A.10 adds a nested member object", `{"foo":"bar"}`, `[{"op":"add","path":"/child","value":{"grandchild":{}}}]`, `{"foo":"bar","child":{"grandchild":{}}}`},
		{"A.11 ignores unrecognized members of an operation", `{"foo":"bar"}`, `[{"op":"add","path":"/baz","value":"qux","xyz":123}]`, `{"foo":"bar","baz":"qux"}`},
		{"A.14 unescapes ~01 as ~1", `{"/":9,"~1":10}`, `[{"op":"test","path":"/~01","value":10}]`, `{"/":9,"~1":10}`},
		{"A.16 appends an array value", `{"foo":["bar"]}`, `[{"op":"add","path":"/foo/-","value":["abc","def"]}]`, `{"foo":["bar",["abc","def"]]}`},
	} {
		example := example
		t.Run(example.name, func(t *testing.T) {
			t.Parallel()
			patched, err := patchedAs(t, example.document, example.patch)
			require.NoError(t, err)
			require.JSONEq(t, example.expected, encoded(t, patched))
		})
	}
}

func TestFailsRFC6902AppendixA(t *testing.T) {
	t.Parallel()
	for _, example := range []struct {
		name, document, patch string
	}{
		{"A.9 fails a test", `{"baz":"qux"}`, `[{"op":"test","path":"/baz","value":"bar"}]`},
		{"A.12 adds to a member that does not exist", `{"foo":"bar"}`, `[{"op":"add","path":"/baz/bat","value":"qux"}]`},
		{"A.15 compares a string with a number", `{"/":9,"~1":10}`, `[{"op":"test","path":"/~01","value":"10"}]`},
	} {
		example := example
		t.Run(example.name, func(t *testing.T) {
			t.Parallel()
			_, err := patchedAs(t, example.document, example.patch)
			var notApplied *patchError
			require.ErrorAs(t, err, &notApplied)
		})
	}
}

func TestCopiesAValueSoChangingTheCopyLeavesTheOriginal(t *testing.T) {
	t.Parallel()
	patched, err := patchedAs(t, `{"a":{"b":[1]}}`, `[{"op":"copy","from":"/a","path":"/c"},{"op":"add","path":"/c/b/-","value":2}]`)

	require.NoError(t, err)
	require.JSONEq(t, `{"a":{"b":[1]},"c":{"b":[1,2]}}`, encoded(t, patched))
}

func TestMovesAValueOntoItselfUnchanged(t *testing.T) {
	t.Parallel()
	patched, err := patchedAs(t, `{"a":1}`, `[{"op":"move","from":"/a","path":"/a"}]`)

	require.NoError(t, err)
	require.JSONEq(t, `{"a":1}`, encoded(t, patched))
}

func TestReplacesAndAddsAtTheWholeDocument(t *testing.T) {
	t.Parallel()
	replaced, err := patchedAs(t, `{"a":1}`, `[{"op":"replace","path":"","value":{"b":2}}]`)
	require.NoError(t, err)
	require.JSONEq(t, `{"b":2}`, encoded(t, replaced))

	added, err := patchedAs(t, `{"a":1}`, `[{"op":"add","path":"","value":[1]}]`)
	require.NoError(t, err)
	require.JSONEq(t, `[1]`, encoded(t, added))
}

func TestRollsAWindowAsOnePatch(t *testing.T) {
	t.Parallel()
	patched, err := patchedAs(t,
		`{"data":{"points":[{"day":1,"value":10},{"day":2,"value":20},{"day":3,"value":30},{"day":4,"value":40}],"total":100},"meta":{"currency":"usd"}}`,
		`[
			{"op":"remove","path":"/data/points/0"},
			{"op":"replace","path":"/data/points/2/value","value":45},
			{"op":"add","path":"/data/points/-","value":{"day":5,"value":50}},
			{"op":"replace","path":"/data/total","value":145}
		]`,
	)

	require.NoError(t, err)
	require.JSONEq(t,
		`{"data":{"points":[{"day":2,"value":20},{"day":3,"value":30},{"day":4,"value":45},{"day":5,"value":50}],"total":145},"meta":{"currency":"usd"}}`,
		encoded(t, patched),
	)
}

func TestSharesWhatThePatchDidNotTouchAndCopiesOnlyAlongThePathsItChanged(t *testing.T) {
	t.Parallel()
	original := document(t, `{"data":{"points":[{"value":1},{"value":2}],"untouched":{"deep":[1]}},"meta":{}}`)

	patched, err := applyPatch(original, document(t, `[
		{"op":"replace","path":"/data/points/1/value","value":3},
		{"op":"replace","path":"/data/points/0/value","value":4}
	]`))

	require.NoError(t, err)
	member := func(value any, key string) any {
		object, ok := value.(map[string]any)
		require.True(t, ok)
		return object[key]
	}
	same := func(left, right any) bool { return reflect.ValueOf(left).Pointer() == reflect.ValueOf(right).Pointer() }
	require.False(t, same(patched, original))
	require.False(t, same(member(patched, "data"), member(original, "data")))
	require.False(t, same(member(member(patched, "data"), "points"), member(member(original, "data"), "points")))
	require.True(t, same(member(member(patched, "data"), "untouched"), member(member(original, "data"), "untouched")))
	require.True(t, same(member(patched, "meta"), member(original, "meta")))
	require.JSONEq(t, `{"data":{"points":[{"value":4},{"value":3}],"untouched":{"deep":[1]}},"meta":{}}`, encoded(t, patched))
	require.JSONEq(t, `{"data":{"points":[{"value":1},{"value":2}],"untouched":{"deep":[1]}},"meta":{}}`, encoded(t, original))
}

func TestLeavesTheDocumentAsItWasWhenAnOperationFailsPartway(t *testing.T) {
	t.Parallel()
	_, err := patchedAs(t, `{"a":[1,2]}`, `[{"op":"add","path":"/a/-","value":3},{"op":"remove","path":"/missing"}]`)

	require.EqualError(t, err, "operation 1: /missing does not exist")
}

func TestNamesTheValueThatIsNotAContainerWhenAPathGoesThroughOne(t *testing.T) {
	t.Parallel()
	_, err := patchedAs(t, `{"a":{"b":1}}`, `[{"op":"add","path":"/a/b/c","value":2}]`)
	require.EqualError(t, err, "operation 0: /a/b is not an object or an array")

	_, err = patchedAs(t, `1`, `[{"op":"add","path":"/a","value":2}]`)
	require.EqualError(t, err, `operation 0: "" is not an object or an array`)
}

func TestComparesNumbersByValueAndKeepsTheirText(t *testing.T) {
	t.Parallel()
	patched, err := patchedAs(t, `{"id":9007199254740993,"n":1}`, `[{"op":"test","path":"/n","value":1.0},{"op":"replace","path":"/n","value":2}]`)

	require.NoError(t, err)
	require.Equal(t, `{"id":9007199254740993,"n":2}`, encoded(t, patched))
}

func TestRefusesAPatchThatIsNotOne(t *testing.T) {
	t.Parallel()
	for name, patch := range map[string]string{
		"a patch that is not an array":              `{"op":"add","path":"/a","value":1}`,
		"an operation that is not an object":        `["add"]`,
		"an unknown operation":                      `[{"op":"merge","path":"/a","value":1}]`,
		"an add without a value":                    `[{"op":"add","path":"/a"}]`,
		"a path that is not a JSON Pointer":         `[{"op":"add","path":"a","value":1}]`,
		"an index with a leading zero":              `[{"op":"replace","path":"/list/01","value":1}]`,
		"an index past the end":                     `[{"op":"add","path":"/list/3","value":1}]`,
		"a replace of a member that does not exist": `[{"op":"replace","path":"/missing","value":1}]`,
		"removing the whole document":               `[{"op":"remove","path":""}]`,
		"moving a value into its own child":         `[{"op":"move","from":"/list","path":"/list/0"}]`,
		"moving a missing value onto itself":        `[{"op":"move","from":"/missing","path":"/missing"}]`,
		"moving a missing element onto itself":      `[{"op":"move","from":"/list/2","path":"/list/2"}]`,
		"a bad escape":                              `[{"op":"add","path":"/a~2","value":1}]`,
	} {
		patch := patch
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			_, err := patchedAs(t, `{"list":[1,2]}`, patch)
			var notApplied *patchError
			require.ErrorAs(t, err, &notApplied)
		})
	}
}
