package main

import (
	"dominion/pkg/models"
	"fmt"
	// "azul3d.com/azul3d/engine/keyboard"
)

//	func handleInput(keys *keyboard.Keys) {
//		// Handle keyboard input
//		if keys.IsDown(keyboard.KeyEscape) {
//			fmt.Println("Escape key pressed")
//		}
//		if keys.IsDown(keyboard.KeyEnter) {
//			fmt.Println("Enter key pressed")
//		}
//		if keys.IsDown(keyboard.KeyUp) {
//			fmt.Println("Up arrow key pressed")
//		}
//		if keys.IsDown(keyboard.KeyDown) {
//			fmt.Println("Down arrow key pressed")
//		}
//	}

func main() {

	// Initialize game:
	// 1. Create players
	// 2. Create supply
	// 3. Create game instance
	// 4. Begin game loop

	// Create game instance
	game := models.Game{
		Players: []models.Player{models.Player{PlayerName: "Player 1"}, models.Player{PlayerName: "Player 2"}, models.Player{PlayerName: "Player 3"}, models.Player{PlayerName: "Player 4"}},
		Supply: models.Supply{
			SupplyCards:      []models.CardInterface{models.Curse, models.Estate, models.Duchy, models.Province, models.Copper, models.Silver, models.Gold, models.Village},
			SupplyCardCounts: make(map[string]int),
		},
	}
	game.InitializeGame()

	game.Supply.PrintSupplyCardCounts()

	player1 := game.Players[0]

	fmt.Println("Player 1 Starting Deck:", player1.Deck)
	fmt.Println("Player 1 Actions Remaining:", player1.Actions)
	fmt.Println("Player 1 Buys Remaining:", player1.Buys)
	fmt.Println("Player 1 Hand:", player1.Hand)
	fmt.Println("Player 1 Discard:", player1.Discard)
	fmt.Println("Player 1 Played:", player1.Played)

	game.GetScore()

	player1.TakeCardFromSupply("Province", &game.Supply)

	fmt.Println("Player 1 Complete Deck:", player1.GetCompleteDeck())

	game.GetScore()

}

// TODO:
// Add keyboard input to play cards
// ... use arrow keys to move cursor
// ... use enter to play card
// Add supply
// ~Add game loop: actions, buys, cleanup~
// Add print to display hand (and keyboard input)
// Add keyboard input to buy cards
