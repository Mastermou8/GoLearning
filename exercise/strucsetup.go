package exercise

type Player struct {
	Name      string
	Inventory []string
}
type item struct {
	Name    string
	Purpose string
	Use     string
}

func StructSetup() *Player {
	player := Player{Name: "Player1", Inventory: []string{}}

	return &player
}
