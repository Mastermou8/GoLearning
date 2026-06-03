package exercise

import "fmt"

func RunGame() {
	a := 0
	fmt.Println("Enter 1 to start the game:")
	fmt.Scan(&a)
	fmt.Println("Enter player name:")
	var playerName string
	fmt.Scan(&playerName)

	game(a, playerName)

}

func game(a int, playerName string) {
	for a == 1 {
		broom, stick, stone := createItems()
		itemObjects := []*item{broom, stick, stone}
		fmt.Println("Game is running...")
		// Add game logic here

		player := StructSetup()

		player.changeName(playerName)
		var itemList = []string{broom.Name, stick.Name, stone.Name}
		fmt.Println("Current player:", player.Name)
		for _, item := range player.Inventory {
			fmt.Println("Player inventory item:", item)
		}
		fmt.Println("1 Search items, 2 use item, 3 exit")
		var b int
		fmt.Scan(&b)
		switch b {
		case 1:
			pickUpItem(player, itemList)

		case 2:
			fmt.Println("Enter the name of the item you want to use:")
			var itemName string
			fmt.Scan(&itemName)
			for _, it := range itemObjects {
				if it.Name == itemName {
					useItem(it)
				}
			}
		case 3:
			fmt.Println("Exiting game...")
			a = 0
			return
		default:
			fmt.Println("Invalid option, please try again.")
		}
	}
}
func (player *Player) changeName(newname string) {
	player.Name = newname
}
func createItems() (*item, *item, *item) {
	broom := item{Name: "Broom", Purpose: "Cleaning", Use: "Sweeping the floor"}
	stick := item{Name: "Stick", Purpose: "Support", Use: "Walking aid"}
	stone := item{Name: "Stone", Purpose: "Tool", Use: "Breaking objects"}
	return &broom, &stick, &stone
}

func pickUpItem(player *Player, itemList []string) {
	fmt.Println("Available items to pick up:")
	for i, item := range itemList {
		fmt.Printf("%d: %s\n", i+1, item)
	}
	fmt.Println("Enter the number of the item you want to pick up:")
	var choice int
	fmt.Scan(&choice)
	if choice > 0 && choice <= len(itemList) {
		selectedItem := itemList[choice-1]
		player.Inventory = append(player.Inventory, selectedItem)
		fmt.Printf("You picked up: %s\n", selectedItem)
	} else {
		fmt.Println("Invalid choice, please try again.")
	}
}
func useItem(item *item) {
	fmt.Printf("Using item: %s\n", item.Name)
}
