package main

import (
	"fmt"
	"time"
)

// TODO: Define the `Workout` interface here
// TODO: Add method signatures here
type Workout interface {
	Duration() time.Duration
	CaloriesBurned() float64
	RecordStats()
	GetType() string
}

// CardioWorkout struct
type CardioWorkout struct {
	duration     time.Duration
	distance     float64
	avgHeartRate float64
}

func (c CardioWorkout) Duration() time.Duration {
	return c.duration
}

// TODO: Implement other CardioWorkout methods
func (c CardioWorkout) CaloriesBurned() float64 {
	calories := c.duration.Minutes() * 10 * (c.avgHeartRate / 100)
	return float64(calories)
}

func (c CardioWorkout) RecordStats() {
	fmt.Printf("Duration: %v, Distance: %.2f, Avg Heart Rate: %.1f \n",
		c.duration, c.distance, c.avgHeartRate)
}

func (c CardioWorkout) GetType() string {
	return "Cardio"
}

// StrengthWorkout struct
type StrengthWorkout struct {
	duration time.Duration
	weight   int
	reps     int
	sets     int
}

func (s StrengthWorkout) Duration() time.Duration {
	return s.duration
}

// TODO: Implement other StrengthWorkout methods
func (c StrengthWorkout) CaloriesBurned() float64 {
	calories := c.duration.Minutes() * 5 * (float64(c.weight) / 10)
	return float64(calories)
}

func (c StrengthWorkout) RecordStats() {
	fmt.Printf("Duration: %v, Weight: %d lbs, Reps: %d, Sets: %d\n",
		c.duration, c.weight, c.reps, c.sets)
}

func (c StrengthWorkout) GetType() string {
	return "Strength"
}

func summarizeWorkouts(workouts []Workout) {
	// TODO: Implement workout summary
	for _, work := range workouts {
		work.RecordStats()
	}
}

func main() {
	// TODO: Create workout slice and add workouts
	workouts := []Workout{
		CardioWorkout{
			duration:     30 * time.Minute,
			distance:     2.5,
			avgHeartRate: 3.5,
		},
		StrengthWorkout{
			duration: 45 * time.Minute,
			weight:   85,
			reps:     60,
			sets:     50,
		},
	}

	fmt.Println("Workout Summary:")
	// TODO: Call summarizeWorkouts function
	summarizeWorkouts(workouts)
}
