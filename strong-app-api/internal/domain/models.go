package domain

type SessionStatus string

const (
	SessionStatusActive    SessionStatus = "active"
	SessionStatusCompleted SessionStatus = "completed"
)

type User struct {
	ID           string `json:"id"`
	Email        string `json:"email"`
	PasswordHash string `json:"-"`
	CreatedAt    string `json:"createdAt"`
}

type Exercise struct {
	ID          string  `json:"id"`
	Name        string  `json:"name"`
	MuscleGroup *string `json:"muscleGroup"`
	IsCustom    bool    `json:"isCustom"`
	Archived    bool    `json:"archived"`
	CreatedAt   string  `json:"createdAt"`
}

type TemplateSetInput struct {
	TargetReps   int     `json:"targetReps"`
	TargetWeight float64 `json:"targetWeight"`
}

type TemplateExerciseInput struct {
	ExerciseName string             `json:"exerciseName"`
	Sets         []TemplateSetInput `json:"sets"`
}

type CreateTemplateInput struct {
	Name      string                  `json:"name"`
	Exercises []TemplateExerciseInput `json:"exercises"`
}

type TemplateSummary struct {
	ID            string `json:"id"`
	Name          string `json:"name"`
	CreatedAt     string `json:"createdAt"`
	UpdatedAt     string `json:"updatedAt"`
	ExerciseCount int    `json:"exerciseCount"`
}

type TemplateSet struct {
	ID           string  `json:"id"`
	Order        int     `json:"order"`
	TargetReps   int     `json:"targetReps"`
	TargetWeight float64 `json:"targetWeight"`
}

type TemplateExercise struct {
	ID           string        `json:"id"`
	ExerciseID   string        `json:"exerciseId"`
	ExerciseName string        `json:"exerciseName"`
	Order        int           `json:"order"`
	Sets         []TemplateSet `json:"sets"`
}

type TemplateDetail struct {
	ID        string             `json:"id"`
	Name      string             `json:"name"`
	CreatedAt string             `json:"createdAt"`
	UpdatedAt string             `json:"updatedAt"`
	Exercises []TemplateExercise `json:"exercises"`
}

type WorkoutSet struct {
	ID            string   `json:"id"`
	Order         int      `json:"order"`
	PlannedReps   *int     `json:"plannedReps"`
	PlannedWeight *float64 `json:"plannedWeight"`
	ActualReps    *int     `json:"actualReps"`
	ActualWeight  *float64 `json:"actualWeight"`
	IsCompleted   bool     `json:"isCompleted"`
	CompletedAt   *string  `json:"completedAt"`
}

type WorkoutExercise struct {
	ID                  string       `json:"id"`
	ExerciseID          string       `json:"exerciseId"`
	ExerciseNameSnapshot string      `json:"exerciseNameSnapshot"`
	Order               int          `json:"order"`
	Sets                []WorkoutSet `json:"sets"`
}

type WorkoutSessionDetail struct {
	ID                   string            `json:"id"`
	TemplateID           *string           `json:"templateId"`
	TemplateSnapshotName string            `json:"templateSnapshotName"`
	Status               SessionStatus     `json:"status"`
	StartedAt            string            `json:"startedAt"`
	EndedAt              *string           `json:"endedAt"`
	Exercises            []WorkoutExercise `json:"exercises"`
}

type HistorySessionSummary struct {
	ID                string  `json:"id"`
	TemplateSnapshotName string `json:"templateSnapshotName"`
	StartedAt         string  `json:"startedAt"`
	EndedAt           *string `json:"endedAt"`
	ExerciseCount     int     `json:"exerciseCount"`
	CompletedSetCount int     `json:"completedSetCount"`
}

type UpdateWorkoutSetInput struct {
	ActualReps   *int     `json:"actualReps"`
	ActualWeight *float64 `json:"actualWeight"`
	IsCompleted  *bool    `json:"isCompleted"`
}
