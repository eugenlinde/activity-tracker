package workout

import (
	"strconv"

	"activitytracker/internal/web"
)

type WorkoutSet struct {
	Weight web.Double `json:"weight"`
	Reps   web.Int    `json:"reps"`
}

type Exercise struct {
	Name           web.String   `json:"name"`
	TargetReps     web.String   `json:"targetReps"`
	RepsInReserve  web.String   `json:"repsInReserve"`
	TargetSets     web.Int      `json:"targetSets"`
	Comment        web.String   `json:"comment"`
	VideoURL       web.String   `json:"videoUrl"`
	WorkoutSetList []WorkoutSet `json:"workoutSetList"`
}

type Session struct {
	Version      web.String `json:"version"`
	ExerciseList []Exercise `json:"exerciseList"`
}

func Validate(v web.Violations, prefix string, s *Session) {
	if s == nil {
		return
	}
	if s.Version.V == nil || web.Blank(*s.Version.V) {
		v.Add(prefix+"version", web.MsgNotBlank)
	}
	if len(s.ExerciseList) > 12 {
		v.Add(prefix+"exerciseList", web.SizeMessage(0, 12))
	}
	for i, e := range s.ExerciseList {
		p := prefix + "exerciseList[" + strconv.Itoa(i) + "]."
		if e.Name.V == nil || web.Blank(*e.Name.V) {
			v.Add(p+"name", web.MsgNotBlank)
		}
		if e.TargetSets.V != nil && *e.TargetSets.V < 1 {
			v.Add(p+"targetSets", web.MinMessage(1))
		}
		if e.TargetSets.V != nil && *e.TargetSets.V > 12 {
			v.Add(p+"targetSets", web.MaxMessage(12))
		}
		if len(e.WorkoutSetList) > 12 {
			v.Add(p+"workoutSetList", web.SizeMessage(0, 12))
		}
		for j, set := range e.WorkoutSetList {
			sp := p + "workoutSetList[" + strconv.Itoa(j) + "]."
			if set.Weight.V != nil && *set.Weight.V < 0 {
				v.Add(sp+"weight", web.MinMessage(0))
			}
			if set.Reps.V != nil && *set.Reps.V < 0 {
				v.Add(sp+"reps", web.MinMessage(0))
			}
		}
	}
}
