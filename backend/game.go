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
	players             []Player
	state               State
	currentPresident    *Player
	currentChancellor   *Player
	previousPresident   *Player
	previousChancellor  *Player
	candidatePresident  *Player
	candidateChancellor *Player
}

func NewGame(players []Player, seed int) *Game {
	g := &Game{
		players:             players,
		state:               Waiting,
		currentPresident:    nil,
		currentChancellor:   nil,
		previousPresident:   nil,
		previousChancellor:  nil,
		candidatePresident:  nil,
		candidateChancellor: nil,
	}

	rng := rand.New(rand.NewPCG(uint64(seed), 0))

	if len(players) != 7 {
		panic("need 7 players")
	}
	roles := []Role{Liberal, Liberal, Liberal, Liberal, Fascist, Fascist, Hitler}
	for i := range players {
		j := rng.IntN(len(roles))
		players[i].role = roles[j]
		roles = append(roles[:j], roles[j+1:]...)
	}

	g.state = Election

	return g
}

func (g *Game) findPlayerById(id int) (Player, error) {
	for _, p := range g.players {
		if p.id == id {
			return p, nil
		}
	}
	return Player{}, error("not found")
}

func (g *Game) nominateChancellor(presidentID, chancellorID int) error {
	if presidentID != g.candidatePresident.id {
		return error("only candidate president can nominate a chancellor")
	}
	
	g.candidateChancellor, err = g.findPlayerById(chancellorID)
	if err != nil {
		return err
	}

	

	