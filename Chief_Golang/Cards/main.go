package main

import "fmt"

func main() {
	fmt.Println("Cards Service is Running!")

	cards := newDeck()
	// cards := loadToFile("myDeck")
	cards.print()

	hand, remainingCards := deal(cards, 4)
	// cards.shuffle()
	fmt.Println("The Hand: ", len(hand), hand)
	fmt.Println("Remaining: ", len(remainingCards), remainingCards)

	// cards.saveToFile("myDeck")
}
