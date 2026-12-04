package workout

import (
	"encoding/json"
	"strings"
	"testing"

	"activitytracker/internal/web"
)

func TestValidate(t *testing.T) {
	cases := []struct {
		name, body string
		want       []string
	}{
		{"valid", `{"version":"1","exerciseList":[{"name":"Squat","targetSets":3,"workoutSetList":[{"weight":60,"reps":8}]}]}`, nil},
		{"no list", `{"version":"1"}`, nil},
		{"blank version", `{"version":" "}`, []string{"d.version"}},
		{"missing version", `{}`, []string{"d.version"}},
		{"bad exercise", `{"version":"1","exerciseList":[{"name":"","targetSets":0,"workoutSetList":[{"weight":-1,"reps":-1}]}]}`,
			[]string{"d.exerciseList[0].name", "d.exerciseList[0].targetSets", "d.exerciseList[0].workoutSetList[0].reps", "d.exerciseList[0].workoutSetList[0].weight"}},
		{"too many exercises", `{"version":"1","exerciseList":[` + strings.TrimSuffix(strings.Repeat(`{"name":"a"},`, 13), ",") + `]}`, []string{"d.exerciseList"}},
		{"too many sets", `{"version":"1","exerciseList":[{"name":"a","workoutSetList":[` + strings.TrimSuffix(strings.Repeat(`{},`, 13), ",") + `]}]}`, []string{"d.exerciseList[0].workoutSetList"}},
	}
	for _, c := range cases {
		var s Session
		if err := json.Unmarshal([]byte(c.body), &s); err != nil {
			t.Fatalf("%s: %v", c.name, err)
		}
		v := web.Violations{}
		Validate(v, "d.", &s)
		var got []string
		for k := range v {
			got = append(got, k)
		}
		if len(got) != len(c.want) {
			t.Errorf("%s: %v", c.name, v)
			continue
		}
		for _, k := range c.want {
			if _, ok := v[k]; !ok {
				t.Errorf("%s: missing %s in %v", c.name, k, v)
			}
		}
	}
	Validate(web.Violations{}, "", nil)
}

func TestSessionRoundTripKeepsJavaShape(t *testing.T) {
	in := `{"version":"1","exerciseList":[{"name":"Squat","workoutSetList":[{"weight":60,"reps":8}]}]}`
	var s Session
	_ = json.Unmarshal([]byte(in), &s)
	out, _ := json.Marshal(s)
	want := `{"version":"1","exerciseList":[{"name":"Squat","targetReps":null,"repsInReserve":null,"targetSets":null,"comment":null,"videoUrl":null,"workoutSetList":[{"weight":60.0,"reps":8}]}]}`
	if string(out) != want {
		t.Errorf("got %s", out)
	}
}
