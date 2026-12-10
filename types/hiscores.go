package types

import (
	"strings"

	"github.com/michohl/osrs-clan-leaderboard/jet_schemas/model"
)

var (
	// Activities that will always need to use the seasonal leaderboard
	SEASONAL_ACTIVITIES = []string{"league points", "deadman points"}
)

// Hiscores is the struct we will unmarshall our response from the API into
type Hiscores struct {
	Name       string            `json:"name"`
	Skills     []SkillHiscore    `json:"skills"`
	Activities []ActivityHiscore `json:"activities"`
}

// GetSkill takes filters our list of SkillHiscores and returns
// only the hiscore that matches the name the user requested
func (h *Hiscores) GetSkill(name string) *SkillHiscore {
	for _, skill := range h.Skills {
		if strings.EqualFold(skill.Name, strings.Trim(name, " ")) {
			return &skill
		}
	}

	return nil
}

// GetActivity takes filters our list of ActivityHiscores and returns
// only the hiscore that matches the name the user requested
func (h *Hiscores) GetActivity(name string) *ActivityHiscore {
	for _, activity := range h.Activities {
		if strings.EqualFold(activity.Name, strings.Trim(name, " ")) {
			return &activity
		}
	}

	return nil
}

type DeathDetails struct {
	Timestamp           int    `json:"timeStamp"`
	WorldID             int    `json:"worldID"`
	Location            int    `json:"location"`
	NPCKiller           int    `json:"npcKiller"`
	PlayerKiller        int    `json:"playerKiller"`
	DeathReason         int    `json:"deathReason"`
	Language            string `json:"language"`
	LocationDescription string `json:"locationDescription"`
	DeathDescription    string `json:"deathDescription"`
}

// SkillHiscore is a representation for a "skilling" activity
type SkillHiscore struct {
	ID    int          `json:"id"`
	Name  string       `json:"name"`
	Rank  int          `json:"rank"`
	Level int          `json:"level"`
	XP    int          `json:"xp"`
	Death DeathDetails `json:"death"`
}

// ActivityHiscore is a representation for a non-skilling activity
// such as clues or PVM
type ActivityHiscore struct {
	ID    int    `json:"id"`
	Name  string `json:"name"`
	Rank  int    `json:"rank"`
	Score int    `json:"score"`
}

// RankedUser has information we need to write each "row" of our hiscores message
type RankedUser struct {
	User      model.Users
	LocalRank int
	Rank      int
	XP        int // Used for skills
	Level     int // Used for skills
	Score     int // Used for activities
}

// RankedHiscores represents our "local hiscores" where we have one activity
// and all of our users ranked in order
type RankedHiscores struct {
	Activity string
	Rankings []RankedUser
}
