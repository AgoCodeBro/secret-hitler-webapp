package game

import "testing"

func TestCreateGame(t *testing.T) {
	var g Game
	g.Start(_sevenPlayers())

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

func _sevenPlayers() []Player {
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
