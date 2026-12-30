package game

type role string

const (
	Liberal role = "liberal"
	Fascist role = "fascist"
	Hitler  role = "hitler"
	NoRole  role = "none"
)

type Player struct {
	id   int
	name string
	role role
}
