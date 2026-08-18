package domain

import (
	"reflect"
	"testing"
)

func TestSearchSamplesPreservesInputSlice(t *testing.T) {
	input := []Sample{{ID: "2", PlanID: "p", ExternalCode: "B"}, {ID: "1", PlanID: "p", ExternalCode: "A"}, {ID: "3", PlanID: "other", ExternalCode: "C"}}
	original := append([]Sample(nil), input...)
	result := SearchSamples(input, SearchRequest{Filter: SampleFilter{PlanID: "p"}, Sort: SortCode, Limit: 10})
	if !reflect.DeepEqual(input, original) {
		t.Fatalf("input changed from %+v to %+v", original, input)
	}
	result[0].ExternalCode = "changed"
	if !reflect.DeepEqual(input, original) {
		t.Fatalf("result shares input storage: %+v", input)
	}
}
