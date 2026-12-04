package demo

import (
	"time"

	"activitytracker/internal/javafmt"
)

const (
	Days         = 90
	seed         = int64(20261202)
	seriesWeight = 1
	seriesFat    = 2
	seriesSteps  = 3
	seriesLift   = 4
	seriesCardio = 5
	seriesDiet   = 6
)

var dietComments = []string{
	"Birthday cake at work",
	"Skipped lunch, busy day",
	"Dinner out with friends",
	"Meal prep paid off",
	"Late snack",
}

type template struct {
	name        string
	start, step float64
}

var (
	monday    = []template{{"Back squat", 60, 2.5}, {"Bench press", 50, 2.5}, {"Barbell row", 45, 2.5}, {"Overhead press", 30, 2.5}}
	wednesday = []template{{"Deadlift", 80, 2.5}, {"Lat pulldown", 45, 2.5}, {"Leg press", 100, 5}, {"Dumbbell shoulder press", 14, 1}, {"Biceps curl", 10, 1}}
	friday    = []template{{"Front squat", 45, 2.5}, {"Incline bench press", 40, 2.5}, {"Seated cable row", 40, 2.5}}
)

type DecimalPoint struct {
	Date  time.Time
	Value javafmt.Decimal
}

type StepsPoint struct {
	Date  time.Time
	Steps int
}

type DietPoint struct {
	Date    time.Time
	Status  string
	Comment *string
}

type Set struct {
	Weight float64
	Reps   int
}

type Exercise struct {
	Name string
	Sets []Set
}

type ActivityPoint struct {
	Type      string
	StartedAt time.Time
	Minutes   int
	Exercises []Exercise
}

type Data struct {
	Weights    []DecimalPoint
	BodyFats   []DecimalPoint
	Steps      []StepsPoint
	Diets      []DietPoint
	Activities []ActivityPoint
}

func Generate(today time.Time) Data {
	first := today.AddDate(0, 0, -(Days - 1))
	var data Data
	for i := range Days {
		date := first.AddDate(0, 0, i)
		data.Weights = append(data.Weights, DecimalPoint{date, weight(date, i)})
		data.Steps = append(data.Steps, StepsPoint{date, steps(date)})
		if d := diet(date); d != nil {
			data.Diets = append(data.Diets, *d)
		}
		if i < Days-1 {
			if a := activity(date, i); a != nil {
				data.Activities = append(data.Activities, *a)
			}
		}
	}
	data.BodyFats = bodyFats(first)
	return data
}

func epochDay(date time.Time) int64 {
	result := date.Unix() / 86400
	return result
}

func random(date time.Time, series int64) *javafmt.Random {
	z := uint64(seed + epochDay(date)*int64(-7046029254386353131) + series*int64(-4658895280553007687))
	z = (z ^ (z >> 30)) * 0xBF58476D1CE4E5B9
	z = (z ^ (z >> 27)) * 0x94D049BB133111EB
	z ^= z >> 31
	result := javafmt.NewRandom(int64(z))
	return result
}

func wobble(r *javafmt.Random, spread float64) float64 {
	t := float64(r.NextDouble()*2 - 1)
	result := float64(t * spread)
	return result
}

func weight(date time.Time, i int) javafmt.Decimal {
	trend := float64(4.0*float64(i)) / 89
	w := wobble(random(date, seriesWeight), 0.4)
	value := float64(84.0-trend) + w
	result := javafmt.DecimalFromDouble(value).Rescale(1, true)
	return result
}

func bodyFats(first time.Time) []DecimalPoint {
	var result []DecimalPoint
	i, gap := 0, 3
	for i < Days {
		date := first.AddDate(0, 0, i)
		trend := float64(3.0*float64(i)) / 89
		w := wobble(random(date, seriesFat), 0.2)
		value := float64(22.0-trend) + w
		result = append(result, DecimalPoint{date, javafmt.DecimalFromDouble(value).Rescale(1, true)})
		i += gap
		if gap == 3 {
			gap = 4
		} else {
			gap = 3
		}
	}
	return result
}

func steps(date time.Time) int {
	r := random(date, seriesSteps)
	weekend := date.Weekday() == time.Saturday || date.Weekday() == time.Sunday
	base, spread := 9500, 2000.0
	if weekend {
		base, spread = 6000, 1500.0
	}
	regular := base + int(javafmt.Round(wobble(r, spread)))
	lazy := r.NextInt(10) == 0
	lazySteps := 2000 + int(r.NextInt(1501))
	if lazy {
		return lazySteps
	}
	return regular
}

func diet(date time.Time) *DietPoint {
	r := random(date, seriesDiet)
	logged := r.NextInt(100) < 85
	roll := r.NextInt(100)
	commented := r.NextInt(6) == 0
	comment := dietComments[r.NextInt(int32(len(dietComments)))]
	if !logged {
		return nil
	}
	var status string
	switch {
	case roll < 60:
		status = "ON_PLAN"
	case roll < 75:
		status = "MORE"
	case roll < 90:
		status = "LESS"
	default:
		status = "OUTSIDE"
	}
	point := &DietPoint{Date: date, Status: status}
	if commented {
		point.Comment = &comment
	}
	return point
}

func activity(date time.Time, i int) *ActivityPoint {
	switch date.Weekday() {
	case time.Monday:
		return strength(date, i, monday)
	case time.Wednesday:
		return strength(date, i, wednesday)
	case time.Friday:
		return strength(date, i, friday)
	case time.Tuesday:
		return aerobic(date, "RUNNING")
	case time.Saturday:
		return aerobic(date, "CYCLING")
	}
	return nil
}

func strength(date time.Time, i int, templates []template) *ActivityPoint {
	r := random(date, seriesLift)
	minutes := 55 + int(r.NextInt(16))
	stepsOn := (i / 7) / 2
	var exercises []Exercise
	for _, t := range templates {
		w := t.start + float64(t.step*float64(stepsOn))
		var sets []Set
		for range 3 {
			sets = append(sets, Set{Weight: w, Reps: 8 + int(r.NextInt(3))})
		}
		exercises = append(exercises, Exercise{Name: t.name, Sets: sets})
	}
	result := &ActivityPoint{Type: "WEIGHTS", StartedAt: date.Add(17 * time.Hour), Minutes: minutes, Exercises: exercises}
	return result
}

func aerobic(date time.Time, kind string) *ActivityPoint {
	r := random(date, seriesCardio)
	minutes := 25 + int(r.NextInt(26))
	result := &ActivityPoint{Type: kind, StartedAt: date.Add(6*time.Hour + 30*time.Minute), Minutes: minutes}
	return result
}
