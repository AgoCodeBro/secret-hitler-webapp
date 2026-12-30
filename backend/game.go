package game

type Game struct {
	players []Player
}

func Start(players []Player) *Game {
	if len(players) != 7 {
		panic("need 7 players")
	}
	roles := []role{Liberal, Liberal, Liberal, Liberal, Fascist, Fascist, Hitler}
	for i := range players {
		players[i].role = roles[i]
	}

	return &Game{players: players}
}
