package utilities

import (
	"reflect"
	"strings"
	"testing"
)

// func TestToLower(t *testing.T) {
// 	input := strings.Fields("It was the worst of TIMES (low)")
// 	want := strings.Fields("It was the worst of times")

// 	got := ToLower(input)

// 	if !reflect.DeepEqual(got, want) {
// 		t.Errorf("ToLower() = %v, want %v", got, want)
// 	}
// }

// func TestToLowerNoTag(t *testing.T) {
// 	input := strings.Fields("Nothing should change here")
// 	want := strings.Fields("Nothing should change here")

// 	got := ToLower(input)

// 	if !reflect.DeepEqual(got, want) {
// 		t.Errorf("ToLower() = %v, want %v", got, want)
// 	}
// }

// func TestToLowerAtStart(t *testing.T) {
// 	input := strings.Fields("(low) WORD")
// 	want := strings.Fields("WORD")

// 	got := ToLower(input)

// 	if !reflect.DeepEqual(got, want) {
// 		t.Errorf("ToLower() = %v, want %v", got, want)
// 	}
// }

func TestFixPuncBasic(t *testing.T) {
	input := strings.Fields("Hello , world !")
	want  := strings.Fields("Hello, world!")

	got := FixPunc(input)

	if !reflect.DeepEqual(got, want) {
		t.Errorf("FixPunc() = %v, want %v", got, want)
	}
}

func TestFixPuncSentence(t *testing.T) {
	input := strings.Fields(
		"Don not be sad ,because sad backwards is das . And das not good",
	)

	want := strings.Fields(
		"Don not be sad, because sad backwards is das. And das not good",
	)

	got := FixPunc(input)

	if !reflect.DeepEqual(got, want) {
		t.Errorf("FixPunc() = %v, want %v", got, want)
	}
}

