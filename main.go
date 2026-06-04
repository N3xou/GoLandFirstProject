package main

import (
	"fmt"
	"strings"
)

func main() {
	confName := "Go conference"
	const confTickets = 50
	var remainingTickets uint = confTickets
	var bookings []string
	var userName string
	var lastName string
	var userTickets uint
	var validName bool
	greetUsers(confName, remainingTickets, confTickets)

	for {
		for !validName {
			fmt.Printf("Enter your name and lastname: ")

			fmt.Scan(&userName, &lastName)
			validName = len(userName) >= 3 && len(lastName) >= 3

		}
		for {
			fmt.Printf("Enter your tickets: ")
			fmt.Scan(&userTickets)
			validTickets := userTickets > 0 && userTickets <= remainingTickets

			if validTickets {
				fmt.Printf("You booked %v tickets for %v\n", userTickets, userName)
				break
			}
			fmt.Printf("Only %v tickets left!\n", remainingTickets)
		}
		remainingTickets -= userTickets

		fmt.Println("Hello", userName)
		fmt.Printf("%v tickets for %v\n", userTickets, userName)
		fmt.Printf("Remaining tickets: %v\n", remainingTickets)

		bookings = append(bookings, userName+" "+lastName)
		firstNames := []string{}
		for _, booking := range bookings {
			names := strings.Fields(booking)
			firstNames = append(firstNames, names[0])
		}
		fmt.Printf("All bookings: %v\n", bookings)
		fmt.Printf("First names: %v\n", firstNames)

		noTickets := remainingTickets == 0
		if noTickets {
			fmt.Println("No more tickets left!")
			break
		}
	}

}

func greetUsers(confName string, remainingTickets uint, confTickets uint) {
	fmt.Println("Hello to " + confName)
	fmt.Println(remainingTickets, "remainng tickets for", confName, ":")
	fmt.Printf("%v remaining tickets left for %v\n", remainingTickets, confName)
	fmt.Printf("ticketsType is %T, remainingTickets is %T, confName is %T\n", confTickets, remainingTickets, confName)
}
