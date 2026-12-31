package poststack

import (
	"encoding/json"
	"testing"
)

func TestSegmentGroupMarshalsAsNestedGroup(t *testing.T) {
	rules := SegmentRules{
		Operator: SegmentOperatorAnd,
		Conditions: []SegmentCondition{
			{Field: "topic", Comparator: SegmentEquals, Value: "top_1"},
			SegmentGroup(SegmentOperatorOr,
				SegmentCondition{Field: "segment", Comparator: SegmentEquals, Value: "seg_1"},
				SegmentCondition{Field: "clickedUrl", Comparator: SegmentContains, Value: "/p"},
			),
		},
	}
	got, err := json.Marshal(rules)
	if err != nil {
		t.Fatal(err)
	}
	want := `{"operator":"and","conditions":[{"field":"topic","comparator":"equals","value":"top_1"},{"operator":"or","conditions":[{"field":"segment","comparator":"equals","value":"seg_1"},{"field":"clickedUrl","comparator":"contains","value":"/p"}]}]}`
	if string(got) != want {
		t.Fatalf("got %s\nwant %s", got, want)
	}
	var back SegmentRules
	if err := json.Unmarshal(got, &back); err != nil {
		t.Fatal(err)
	}
	if back.Conditions[1].Operator != SegmentOperatorOr || len(back.Conditions[1].Conditions) != 2 {
		t.Fatalf("group did not round-trip: %+v", back.Conditions[1])
	}
}
