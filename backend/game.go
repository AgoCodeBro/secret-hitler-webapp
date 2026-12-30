package game

import "math/rand/v2"

type State string

const (
	Waiting         State = "waiting"
	Election        State = "election"
	Legislative     State = "legislative"
	ExecutiveAction State = "executive"
)

type Game struct {
	players []Player
	state   State
}

func (g *Game) (players []Player) {
	if len(players) != 7 {
		panic("need 7 players")
	}
	roles := []Role{Liberal, Liberal, Liberal, Liberal, Fascist, Fascist, Hitler}
	for i := range players {
		j := rand.IntN(len(roles))
		players[i].role = roles[j]
		roles = append(roles[:j], roles[j+1:]...)
	}

	g.state = Election
	g.players = players
}
