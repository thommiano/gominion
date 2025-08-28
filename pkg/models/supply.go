package models

import (
	"encoding/json"
	"fmt"
)

// ------------------------------
// Supply

type Supply struct {
	// SupplyCards map[GameObject]int
	// SupplyCards map[Card]int
	// SupplyCards      map[string]GameObject // can't figure Card because of VictoryPointFunc
	// SupplyCards []GameObject
	// SupplyCards      []CardInterface
	SupplyCards      []Card
	SupplyCardCounts map[string]int
	// SupplyCardsAgain map[*Card]int
}

func (s *Supply) InitializeSupply(PlayerCount int) {
	// TODO: Loop over SupplyCards and add counts if in slice
	// Curse cards
	s.SupplyCardCounts[Curse.Name] = 10 * (PlayerCount - 1)
	// Victory Cards
	victoryCount := map[int]int{
		2: 8,
		3: 12,
		4: 12,
	}[PlayerCount]
	// victoryCount := 12
	s.SupplyCardCounts[Estate.Name] = victoryCount
	s.SupplyCardCounts[Duchy.Name] = victoryCount
	s.SupplyCardCounts[Province.Name] = victoryCount
	// Treasure cards
	s.SupplyCardCounts[Copper.Name] = 60
	s.SupplyCardCounts[Silver.Name] = 40
	s.SupplyCardCounts[Gold.Name] = 30
	// Action cards
	s.SupplyCardCounts[Village.Name] = 10
}

func (s *Supply) PrintSupplyCardCounts() {
	formatted_map, _ := json.Marshal(s.SupplyCardCounts)
	fmt.Println("Supply:", string(formatted_map))
}

func (s *Supply) SubtractCard(cardName string) bool {
	if count, exists := s.SupplyCardCounts[cardName]; exists && count > 0 {
		s.SupplyCardCounts[cardName]--
		return true
	} else {
		fmt.Printf("Card %s is not available in the supply or has no instances left.\n", cardName)
		return false
	}
}

// func (s *Supply) InitializeSupply(PlayerCount int) {
// 	// Curse cards
// 	s.SupplyCardCounts = append(s.SupplyCardCounts, GiveXInstances(10*(PlayerCount-1), Curse)...)

// 	// Victory cards; Two player is 8
// 	victoryCount := map[int]int{
// 		2: 8,
// 		3: 12,
// 		4: 12,
// 	}[PlayerCount]
// 	s.SupplyCardCounts = append(s.SupplyCardCounts, GiveXInstances(victoryCount, Estate)...)
// 	s.SupplyCardCounts = append(s.SupplyCardCounts, GiveXInstances(victoryCount, Duchy)...)
// 	s.SupplyCardCounts = append(s.SupplyCardCounts, GiveXInstances(victoryCount, Province)...)

// 	// Treasture cards
// 	s.SupplyCardCounts = append(s.SupplyCardCounts, GiveXInstances(60, Copper)...)
// 	s.SupplyCardCounts = append(s.SupplyCardCounts, GiveXInstances(40, Silver)...)
// 	s.SupplyCardCounts = append(s.SupplyCardCounts, GiveXInstances(30, Gold)...)

// 	// Action cards
// 	s.SupplyCardCounts = append(s.SupplyCardCounts, GiveXInstances(10, Village)...)
// }
