package live

import (
	"encoding/json"
	"fmt"
	"slices"
	"strconv"
	"strings"
)

// JSON Patch (RFC 6902) for live reads: a stream.patch event's operations applied to the answer the
// stream holds. Every operation is supported: add, remove, replace, move, copy and test.
//
// A document is JSON as encoding/json decodes it into an any with UseNumber: nil, bool, json.Number,
// string, []any and map[string]any. applyPatch never changes the document it is given. The patched
// document is a new value that shares every object and array the patch did not touch with the one it
// came from; each object or array on a changed path is copied once per patch however many operations
// touch it. A patch that cannot be applied (a path that does not exist, a failed test, an operation
// that is not one of the six) returns a *patchError.

// patchError is why a patch could not be applied.
type patchError struct {
	message string
}

func (e *patchError) Error() string { return e.message }

func patchErrorf(format string, args ...any) error {
	return &patchError{message: fmt.Sprintf(format, args...)}
}

// applyPatch returns document with operations applied in order, as a new value.
func applyPatch(document, operations any) (any, error) {
	list, ok := operations.([]any)
	if !ok {
		return nil, patchErrorf("a patch is an array of operations")
	}
	d := &draft{root: document}
	for index, operation := range list {
		if err := d.apply(operation); err != nil {
			return nil, patchErrorf("operation %d: %s", index, err)
		}
	}
	return released(d.root), nil
}

// The objects and arrays a patch copied, which its later operations may change in place. Each one
// lives only in the draft, so its type is what marks it as the patch's own.
type (
	ownedObject map[string]any
	ownedArray  struct{ items []any }
)

// container is an object or array the patch owns. Each method takes the whole path to the member or
// item, whose last token is the container's own key.
type container interface {
	add(tokens []string, value any) error
	remove(tokens []string) (any, error)
	replace(tokens []string, value any) error
	// child makes the member or item the patch's own, in its place, and returns it.
	child(tokens []string) (container, error)
}

type draft struct {
	root any
}

func (d *draft) apply(operation any) error {
	fields, ok := operation.(map[string]any)
	if !ok {
		return patchErrorf("an operation is an object")
	}
	target, err := pointer(fields["path"], "path")
	if err != nil {
		return err
	}
	switch op := fields["op"]; op {
	case "add":
		value, err := required(fields)
		if err != nil {
			return err
		}
		return d.add(target, value)
	case "remove":
		_, err := d.remove(target)
		return err
	case "replace":
		value, err := required(fields)
		if err != nil {
			return err
		}
		return d.replace(target, value)
	case "move":
		source, err := pointer(fields["from"], "from")
		if err != nil {
			return err
		}
		if isPrefix(source, target) {
			if len(source) != len(target) {
				return patchErrorf("a value cannot move into one of its own children")
			}
			_, err = d.get(source)
			return err
		}
		value, err := d.remove(source)
		if err != nil {
			return err
		}
		return d.add(target, value)
	case "copy":
		source, err := pointer(fields["from"], "from")
		if err != nil {
			return err
		}
		value, err := d.get(source)
		if err != nil {
			return err
		}
		return d.add(target, cloned(value))
	case "test":
		actual, err := d.get(target)
		if err != nil {
			return err
		}
		value, err := required(fields)
		if err != nil {
			return err
		}
		if !equal(actual, value) {
			return patchErrorf("the value at %s is not the one the test expects", fields["path"])
		}
		return nil
	default:
		return patchErrorf("%q is not an operation", fmt.Sprint(op))
	}
}

func (d *draft) get(tokens []string) (any, error) {
	node := d.root
	for _, token := range tokens {
		list, isArray := itemsOf(node)
		object, isObject := membersOf(node)
		switch {
		case isArray:
			index, err := existingIndex(list, token)
			if err != nil {
				return nil, err
			}
			node = list[index]
		case isObject && has(object, token):
			node = object[token]
		default:
			return nil, patchErrorf("%s does not exist", format(tokens))
		}
	}
	return node, nil
}

func (d *draft) add(tokens []string, value any) error {
	if len(tokens) == 0 {
		d.root = value
		return nil
	}
	parent, err := d.parentOf(tokens)
	if err != nil {
		return err
	}
	return parent.add(tokens, value)
}

func (d *draft) remove(tokens []string) (any, error) {
	if len(tokens) == 0 {
		return nil, patchErrorf("the whole document cannot be removed")
	}
	parent, err := d.parentOf(tokens)
	if err != nil {
		return nil, err
	}
	return parent.remove(tokens)
}

func (d *draft) replace(tokens []string, value any) error {
	if len(tokens) == 0 {
		d.root = value
		return nil
	}
	parent, err := d.parentOf(tokens)
	if err != nil {
		return err
	}
	return parent.replace(tokens, value)
}

// parentOf is the container that holds the member or item tokens names, made the patch's own along
// the way.
func (d *draft) parentOf(tokens []string) (container, error) {
	parent, err := owned(d.root, nil)
	if err != nil {
		return nil, err
	}
	d.root = parent
	for depth := 1; depth < len(tokens); depth++ {
		if parent, err = parent.child(tokens[:depth]); err != nil {
			return nil, err
		}
	}
	return parent, nil
}

func (o ownedObject) add(tokens []string, value any) error {
	o[last(tokens)] = value
	return nil
}

func (o ownedObject) remove(tokens []string) (any, error) {
	key := last(tokens)
	removed, ok := o[key]
	if !ok {
		return nil, patchErrorf("%s does not exist", format(tokens))
	}
	delete(o, key)
	return removed, nil
}

func (o ownedObject) replace(tokens []string, value any) error {
	key := last(tokens)
	if !has(o, key) {
		return patchErrorf("%s does not exist", format(tokens))
	}
	o[key] = value
	return nil
}

func (o ownedObject) child(tokens []string) (container, error) {
	key := last(tokens)
	value, ok := o[key]
	if !ok {
		return nil, patchErrorf("%s does not exist", format(tokens))
	}
	child, err := owned(value, tokens)
	if err != nil {
		return nil, err
	}
	o[key] = child
	return child, nil
}

func (a *ownedArray) add(tokens []string, value any) error {
	index, err := insertionIndex(a.items, last(tokens))
	if err != nil {
		return err
	}
	a.items = slices.Insert(a.items, index, value)
	return nil
}

func (a *ownedArray) remove(tokens []string) (any, error) {
	index, err := existingIndex(a.items, last(tokens))
	if err != nil {
		return nil, err
	}
	removed := a.items[index]
	a.items = slices.Delete(a.items, index, index+1)
	return removed, nil
}

func (a *ownedArray) replace(tokens []string, value any) error {
	index, err := existingIndex(a.items, last(tokens))
	if err != nil {
		return err
	}
	a.items[index] = value
	return nil
}

func (a *ownedArray) child(tokens []string) (container, error) {
	index, err := existingIndex(a.items, last(tokens))
	if err != nil {
		return nil, err
	}
	child, err := owned(a.items[index], tokens)
	if err != nil {
		return nil, err
	}
	a.items[index] = child
	return child, nil
}

// owned is node as a container the patch may change in place: itself once copied, otherwise a copy.
func owned(node any, tokens []string) (container, error) {
	switch node := node.(type) {
	case container:
		return node, nil
	case map[string]any:
		copied := make(ownedObject, len(node))
		for key, value := range node {
			copied[key] = value
		}
		return copied, nil
	case []any:
		return &ownedArray{items: slices.Clone(node)}, nil
	}
	return nil, patchErrorf("%s is not an object or an array", format(tokens))
}

// released is node with the containers the patch owns as plain ones again. Only an owned container
// holds owned ones, since an operation changes nothing else.
func released(node any) any {
	switch node := node.(type) {
	case ownedObject:
		for key, value := range node {
			node[key] = released(value)
		}
		return map[string]any(node)
	case *ownedArray:
		for index, value := range node.items {
			node.items[index] = released(value)
		}
		return node.items
	}
	return node
}

// cloned is a deep copy of node as plain containers, so changing the copy leaves the original.
func cloned(node any) any {
	if object, ok := membersOf(node); ok {
		copied := make(map[string]any, len(object))
		for key, value := range object {
			copied[key] = cloned(value)
		}
		return copied
	}
	if list, ok := itemsOf(node); ok {
		copied := make([]any, len(list))
		for index, value := range list {
			copied[index] = cloned(value)
		}
		return copied
	}
	return node
}

func membersOf(node any) (map[string]any, bool) {
	switch node := node.(type) {
	case map[string]any:
		return node, true
	case ownedObject:
		return node, true
	}
	return nil, false
}

func itemsOf(node any) ([]any, bool) {
	switch node := node.(type) {
	case []any:
		return node, true
	case *ownedArray:
		return node.items, true
	}
	return nil, false
}

func last(tokens []string) string {
	return tokens[len(tokens)-1]
}

func has(object map[string]any, key string) bool {
	_, ok := object[key]
	return ok
}

func required(fields map[string]any) (any, error) {
	value, ok := fields["value"]
	if !ok {
		return nil, patchErrorf("the operation has no value")
	}
	return value, nil
}

// pointer is a JSON Pointer (RFC 6901) as its reference tokens: "" is the whole document.
func pointer(value any, member string) ([]string, error) {
	text, ok := value.(string)
	if !ok {
		return nil, patchErrorf("the operation's %s is not a JSON Pointer", member)
	}
	if text == "" {
		return nil, nil
	}
	if !strings.HasPrefix(text, "/") {
		return nil, patchErrorf("%s is not a JSON Pointer", text)
	}
	tokens := strings.Split(text[1:], "/")
	for index, token := range tokens {
		if hasBadEscape(token) {
			return nil, patchErrorf("%s has an escape that is neither ~0 nor ~1", text)
		}
		tokens[index] = strings.ReplaceAll(strings.ReplaceAll(token, "~1", "/"), "~0", "~")
	}
	return tokens, nil
}

func hasBadEscape(token string) bool {
	for index := 0; index < len(token); index++ {
		if token[index] == '~' && (index+1 == len(token) || (token[index+1] != '0' && token[index+1] != '1')) {
			return true
		}
	}
	return false
}

func isPrefix(prefix, tokens []string) bool {
	return len(prefix) <= len(tokens) && slices.Equal(prefix, tokens[:len(prefix)])
}

func format(tokens []string) string {
	if len(tokens) == 0 {
		return `""`
	}
	var formatted strings.Builder
	for _, token := range tokens {
		formatted.WriteString("/" + strings.ReplaceAll(strings.ReplaceAll(token, "~", "~0"), "/", "~1"))
	}
	return formatted.String()
}

func existingIndex(list []any, token string) (int, error) {
	if !isIndex(token) {
		return 0, patchErrorf("%q is not an array index", token)
	}
	index, err := strconv.Atoi(token)
	if err != nil || index >= len(list) {
		return 0, patchErrorf("index %s is past the array's end", token)
	}
	return index, nil
}

func insertionIndex(list []any, token string) (int, error) {
	if token == "-" {
		return len(list), nil
	}
	if !isIndex(token) {
		return 0, patchErrorf("%q is not an array index", token)
	}
	index, err := strconv.Atoi(token)
	if err != nil || index > len(list) {
		return 0, patchErrorf("index %s is past the array's end", token)
	}
	return index, nil
}

// isIndex is whether token is an array index: digits, without a leading zero.
func isIndex(token string) bool {
	if token == "" || (token[0] == '0' && token != "0") {
		return false
	}
	for _, digit := range token {
		if digit < '0' || digit > '9' {
			return false
		}
	}
	return true
}

// equal is JSON equality: numbers by value, objects whatever their members' order.
func equal(left, right any) bool {
	if leftNumber, ok := left.(json.Number); ok {
		rightNumber, ok := right.(json.Number)
		return ok && sameNumber(leftNumber, rightNumber)
	}
	if leftObject, ok := membersOf(left); ok {
		rightObject, ok := membersOf(right)
		if !ok || len(leftObject) != len(rightObject) {
			return false
		}
		for key, value := range leftObject {
			if other, ok := rightObject[key]; !ok || !equal(value, other) {
				return false
			}
		}
		return true
	}
	if leftList, ok := itemsOf(left); ok {
		rightList, ok := itemsOf(right)
		return ok && slices.EqualFunc(leftList, rightList, equal)
	}
	return left == right
}

func sameNumber(left, right json.Number) bool {
	if left == right {
		return true
	}
	leftValue, leftErr := left.Float64()
	rightValue, rightErr := right.Float64()
	return leftErr == nil && rightErr == nil && leftValue == rightValue
}
