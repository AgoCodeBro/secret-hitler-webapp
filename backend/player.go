package game

type Role string

const (
	Liberal Role = "liberal"
	Fascist Role = "fascist"
	Hitler  Role = "hitler"
	NoRole  Role = "none"
)

type Player struct {
	id   int
	name string
	role Role
}
