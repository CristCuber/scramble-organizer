package organizer

import (
	"fmt"
	"time"
)

type WCACompetition struct {
	CompetitionName string   `json:"name"`
	ShortName       string   `json:"shortName"` // at most 32 characters; TNoodle names its files after it
	Events          []Event  `json:"events"`
	Schedule        Schedule `json:"schedule"`
}

type Event struct {
	EventID string  `json:"id"`
	Rounds  []Round `json:"rounds"`
}

type Round struct {
	RoundID              string                `json:"id"`
	Format               string                `json:"format"`
	TimeLimit            *TimeLimit            `json:"timeLimit"`            // nil when not set
	Cutoff               *Cutoff               `json:"cutoff"`               // nil when the round has no cutoff
	AdvancementCondition *AdvancementCondition `json:"advancementCondition"` // nil for final rounds
	ScrambleSetCount     int                   `json:"scrambleSetCount"`
}

type TimeLimit struct {
	CentiSeconds       int      `json:"centiseconds"`
	CumulativeRoundIDs []string `json:"cumulativeRoundIds"`
}

type Cutoff struct {
	NumberOfAttempts int `json:"numberOfAttempts"`
	AttemptResult    int `json:"attemptResult"`
}

type AdvancementCondition struct {
	Type  string `json:"type"`
	Level int    `json:"level"`
}

type Schedule struct {
	StartDate    string  `json:"startDate"`
	NumberOfDays int     `json:"numberOfDays"`
	Venues       []Venue `json:"venues"`
}

type Venue struct {
	VenueID   int    `json:"id"`
	VenueName string `json:"name"`
	Timezone  string `json:"timezone"` // IANA name, e.g. "Asia/Bangkok"
	Rooms     []Room `json:"rooms"`
}

type Room struct {
	RoomID     int        `json:"id"`
	RoomName   string     `json:"name"`
	Activities []Activity `json:"activities"`
}

type Activity struct {
	ActivityID      int        `json:"id"`
	ActivityName    string     `json:"name"`
	ActivityCode    string     `json:"activityCode"`
	StartTime       time.Time  `json:"startTime"`
	EndTime         time.Time  `json:"endTime"`
	ChildActivities []Activity `json:"childActivities"`
}

type EventDetail struct {
	EventCode      string
	EventName      string
	EventVenue     string
	EventRoom      string
	EventRound     int
	EventAttempt   int       // only for attempt-based events (FMC, MBLD)
	EventGroups    []string  // scramble set letters: "A", "B", ...
	EventStartTime time.Time // in the venue's local time
}

// scrambleSet is one computer-display PDF of an event.
type scrambleSet struct {
	name  string // PDF file name without ".pdf", as written in the passcode file
	label string // line label in the passcode list, e.g. "3x3x3 Round 1 Set A"
}

// isAttemptBased reports whether the event is scheduled per attempt (one set A each) instead of per group.
func (e EventDetail) isAttemptBased() bool {
	return e.EventCode == "333fm" || e.EventCode == "333mbf"
}

func (e EventDetail) folderName() string {
	name := fmt.Sprintf("%s_r%d", e.EventName, e.EventRound)
	if e.isAttemptBased() {
		name += fmt.Sprintf("_a%d", e.EventAttempt)
	}
	return name
}

// roundName is how the scramble set names of this round start, e.g. "3x3x3 Round 1".
func (e EventDetail) roundName() string {
	return fmt.Sprintf("%s Round %d", e.EventName, e.EventRound)
}

func (e EventDetail) scrambleSets() []scrambleSet {
	if e.isAttemptBased() {
		return []scrambleSet{{
			name:  fmt.Sprintf("%s Scramble Set A Attempt %d", e.roundName(), e.EventAttempt),
			label: fmt.Sprintf("%s Attempt %d", e.roundName(), e.EventAttempt),
		}}
	}

	sets := make([]scrambleSet, 0, len(e.EventGroups))
	for _, group := range e.EventGroups {
		sets = append(sets, scrambleSet{
			name:  fmt.Sprintf("%s Scramble Set %s", e.roundName(), group),
			label: fmt.Sprintf("%s Set %s", e.roundName(), group),
		})
	}
	return sets
}
