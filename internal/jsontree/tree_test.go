package jsontree

import (
	"reflect"
	"slices"
	"testing"
)

type visit struct {
	loc string
	val Value
}

func walkAll(root Value) []visit {
	var got []visit
	Walk(root, func(p Path, v Value) {
		got = append(got, visit{loc: p.String(), val: v})
	})
	return got
}

// JTR-002.01
func TestWalkLocations(t *testing.T) {
	root := Object{{Key: "a", Value: Array{Bool(true)}}}
	got := walkAll(root)
	want := []visit{
		{"$", root},
		{"$['a']", Array{Bool(true)}},
		{"$['a'][0]", Bool(true)},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("walk = %v, want %v", got, want)
	}
}

func TestWalkLocationsAsSteps(t *testing.T) {
	root := Object{{Key: "a", Value: Array{Bool(true)}}}
	var got []Path
	Walk(root, func(p Path, _ Value) { got = append(got, slices.Clone(p)) })
	want := []Path{
		{},
		{{Name: "a"}},
		{{Name: "a"}, {Index: 0, IsIndex: true}},
	}
	if len(got) != len(want) {
		t.Fatalf("got %d paths, want %d", len(got), len(want))
	}
	for i := range want {
		if len(got[i]) != len(want[i]) || !slices.Equal(got[i], want[i]) {
			t.Errorf("path %d = %v, want %v", i, got[i], want[i])
		}
	}
}

func TestWalkOrder(t *testing.T) {
	// Pre-order, with members and items in input order. Member b comes before member a.
	root := Object{
		{Key: "b", Value: Array{Number("1"), Array{String("x")}}},
		{Key: "a", Value: Object{{Key: "z", Value: Null{}}, {Key: "y", Value: Null{}}}},
	}
	var locs []string
	for _, v := range walkAll(root) {
		locs = append(locs, v.loc)
	}
	want := []string{
		"$",
		"$['b']", "$['b'][0]", "$['b'][1]", "$['b'][1][0]",
		"$['a']", "$['a']['z']", "$['a']['y']",
	}
	if !slices.Equal(locs, want) {
		t.Errorf("locations = %v, want %v", locs, want)
	}
}

func TestWalkScalarRootAndNil(t *testing.T) {
	got := walkAll(Number("7"))
	if len(got) != 1 || got[0].loc != "$" || got[0].val != Number("7") {
		t.Errorf("walk of a scalar root = %v", got)
	}
	if got := walkAll(nil); len(got) != 0 {
		t.Errorf("walk of nil = %v, want no nodes", got)
	}
	if got := walkAll(Array{}); len(got) != 1 {
		t.Errorf("walk of an empty array = %v, want the root only", got)
	}
}
