package game

import "testing"

func TestCreateGame(t *testing.T) {
	g := NewGame(sevenPlayers(), 0)

	expectedFascistCount := 2
	expectedLiberalCount := 4
	expectedHitlerCount := 1

	var fascistCount int
	var liberalCount int
	var hitlerCount int

	for _, player := range g.players {
		if player.role == Liberal {
			liberalCount++
		} else if player.role == Fascist {
			fascistCount++
		} else if player.role == Hitler {
			hitlerCount++
		} else {
			t.Fatalf("unexpected player role: %v", player.role)
		}
	}

	if liberalCount != expectedLiberalCount {
		t.Errorf("expected %d liberals, got %d", expectedLiberalCount, liberalCount)
	}
	if fascistCount != expectedFascistCount {
		t.Errorf("expected %d fascists, got %d", expectedFascistCount, fascistCount)
	}
	if hitlerCount != expectedHitlerCount {
		t.Errorf("expected %d hitlers, got %d", expectedHitlerCount, hitlerCount)
	}

	if g.state != Election {
		t.Errorf("expected election state")
	}

}

func TestGameRolesAreRandom(t *testing.T) {
	g1 := NewGame(sevenPlayers(), 0)
	g2 := NewGame(sevenPlayers(), 1)
	if g1.players[0].role == g2.players[0].role {
		t.Errorf("expected different roles")
	}
}

func TestNominateChancellor(t *testing.T) {
	g := NewGame(sevenPlayers(), 0)
	if g.candidateChancellor != nil {
		t.Errorf("expected no candidate chancellor")
	}
	if g.candidatePresident != &g.players[0] {
		t.Errorf("expected candidate president to be %v", g.players[0])
	}

	g.nominateChancellor(0, 3)
	if g.candidateChancellor != &g.players[3] {
		t.Errorf("expected candidate chancellor to be %v", g.players[3])
	}

}

func sevenPlayers() []Player {
	return []Player{
		{id: 1, name: "A", role: NoRole},
		{id: 2, name: "B", role: NoRole},
		{id: 3, name: "C", role: NoRole},
		{id: 4, name: "D", role: NoRole},
		{id: 5, name: "E", role: NoRole},
		{id: 6, name: "F", role: NoRole},
		{id: 7, name: "G", role: NoRole},
	}
}
