package importer

import (
	"crypto/sha256"
	"encoding/hex"
	"regexp"
	"strconv"
	"strings"

	"activitytracker/internal/javafmt"
	"activitytracker/internal/web"
	"activitytracker/internal/workout"
)

var javaWhitespace = regexp.MustCompile(`[ \t\n\x0B\f\r]+`)

func Fingerprint(session workout.Session) string {
	var canonical strings.Builder
	for _, exercise := range session.ExerciseList {
		name := javaWhitespace.ReplaceAllString(Strip(exercise.Name.Value()), " ")
		canonical.WriteString(strings.ToLower(name))
		canonical.WriteByte(0x1f)
		for _, set := range exercise.WorkoutSetList {
			canonical.WriteString(fingerprintWeight(set.Weight.V))
			canonical.WriteByte('x')
			if set.Reps.V == nil {
				canonical.WriteByte('-')
			} else {
				canonical.WriteString(strconv.FormatInt(*set.Reps.V, 10))
			}
			canonical.WriteByte(';')
		}
		canonical.WriteByte(0x1e)
	}
	sum := sha256.Sum256([]byte(canonical.String()))
	result := hex.EncodeToString(sum[:])
	return result
}

func fingerprintWeight(weight *float64) string {
	if weight == nil {
		return "0"
	}
	result := javafmt.DecimalFromDouble(*weight).StripTrailingZeros().PlainString()
	return result
}

func Strip(text string) string {
	result := strings.TrimFunc(text, isJavaWhitespace)
	return result
}

func isJavaWhitespace(r rune) bool {
	switch r {
	case ' ', '\t', '\n', '\v', '\f', '\r', 0x1c, 0x1d, 0x1e, 0x1f, 0x1680, 0x2028, 0x2029, 0x205f, 0x3000:
		return true
	}
	return (r >= 0x2000 && r <= 0x2006) || (r >= 0x2008 && r <= 0x200a)
}

func ToSession(draft WorkoutDraft) workout.Session {
	version := "1"
	exercises := make([]workout.Exercise, 0, len(draft.Exercises))
	for _, e := range draft.Exercises {
		name := e.Name
		sets := make([]workout.WorkoutSet, 0, len(e.Reps))
		for _, reps := range e.Reps {
			n := int64(reps)
			sets = append(sets, workout.WorkoutSet{Weight: web.Double{V: e.Weight}, Reps: web.Int{V: &n}})
		}
		exercises = append(exercises, workout.Exercise{
			Name:           web.String{V: &name},
			TargetReps:     web.String{V: e.TargetReps},
			RepsInReserve:  web.String{V: e.RepsInReserve},
			Comment:        web.String{V: e.Comment},
			VideoURL:       web.String{V: e.VideoURL},
			WorkoutSetList: sets,
		})
	}
	result := workout.Session{Version: web.String{V: &version}, ExerciseList: exercises}
	return result
}
