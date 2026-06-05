package helper

import "fmt"

func GreetUsers(confName string, remainingTickets uint, confTickets uint) {
	fmt.Println("Hello to " + confName)
	fmt.Println(remainingTickets, "remainng tickets for", confName, ":")
	fmt.Printf("%v remaining tickets left for %v\n", remainingTickets, confName)
	fmt.Printf("ticketsType is %T, remainingTickets is %T, confName is %T\n", confTickets, remainingTickets, confName)
}
