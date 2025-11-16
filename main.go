package main

import (
	"booking-app/helpers"
	"fmt"
	"sync"
	"time"
)

var confrienceName string = "Go Lang Confrience"

const confrienceTieckets uint = 50

var remainingTickets uint = confrienceTieckets
var bookings = make([]UserData, 0)
type UserData struct {
	FirstName       string
	LastName        string
	Email           string
	NumberOfTickets uint
}

var wg = sync.WaitGroup{}

func main() {

	greetUsers()

	//for {

		firstName, lastName, fullName, email, userTickets := getUserInput()
		isValidName, isValidEmail, isValidTickets := helpers.ValidateUserInput(firstName, lastName, email, userTickets, remainingTickets)

		if isValidName && isValidEmail && isValidTickets {
			remainingTickets, bookings = bookTicket(remainingTickets, userTickets, fullName, firstName, lastName, bookings, email, confrienceName)
			wg.Add(1)
			go sendTicket(userTickets, firstName, lastName, email)

			fmt.Println("These are all our bookings:", bookings)
			printFirstNames()

			if remainingTickets == 0 {
				fmt.Println("Our confrience is sold out. Come back next year.")
				//break
			}

			var response string
			fmt.Print("\nDo you want to book another ticket? (yes/no): ")
			fmt.Scan(&response)
			if response != "yes" {
				fmt.Println("Thank you for using our booking application. Goodbye!")
				//break
			}
		} else {
			if !isValidName {
				fmt.Println("First name or last name you entered is too short.")
			}
			if !isValidEmail {
				fmt.Println("Email address you entered doesn't contain '@' sign.")
			}
			if !isValidTickets {
				fmt.Println("Number of tickets you entered is invalid.")
			}
		}

	//}

	wg.Wait()

}

func bookTicket(remainingTickets uint, userTickets uint, fullName string, firstName string, lastName string, bookings []UserData, email string, confrienceName string) (uint, []UserData) {
	remainingTickets = remainingTickets - userTickets
	var userData = UserData{
		FirstName:       firstName,
		LastName:        lastName,
		Email:           email,
		NumberOfTickets: userTickets,
	}

	fullName = firstName + " " + lastName
	bookings = append(bookings, userData)

	fmt.Printf("List of bookings: %v\n", bookings)

	fmt.Printf("Thank you %v for booking %v tickets. You will receive a confirmation email at %v\n", fullName, userTickets, email)
	fmt.Printf("%v tickets are remaining for %v\n", remainingTickets, confrienceName)
	return remainingTickets, bookings
}

func getUserInput() (string, string, string, string, uint) {
	var firstName string
	var lastName string
	var fullName string
	var email string
	var userTickets uint

	//ask user for their name
	fmt.Print("Enter your first name: ")
	fmt.Scan(&firstName)
	fmt.Print("Enter your last name: ")
	fmt.Scan(&lastName)
	fmt.Print("Enter your email address: ")
	fmt.Scan(&email)
	fmt.Print("Enter how many tickets you want to book: ")
	fmt.Scan(&userTickets)
	return firstName, lastName, fullName, email, userTickets
}

func printFirstNames() {
	var firstNames []string
	for _, booking := range bookings {
		// var names = strings.Fields(booking) // split the string ex: "Souma Mukherjee" --> ["Souma", "Mukherjee"]
		// firstNames = append(firstNames, names[0])
		firstNames = append(firstNames, booking.FirstName)
	}

	fmt.Printf("These are all our first names of bookings: %v\n", firstNames)
}

func greetUsers() {
	fmt.Printf("Welcome to our %v booking application.\n", confrienceName)
	fmt.Println("We have total", confrienceTieckets, "confrience tickets and", remainingTickets, "are still reamining.")
	fmt.Println("Get you tickets here to attend.")
}

func sendTicket(userTickets uint, firstName string, lastName string, email string) {
	time.Sleep(10 * time.Second)
	var ticket = fmt.Sprintf("%v tickets for %v %v", userTickets, firstName, lastName)
	fmt.Println("\n####################")
	fmt.Printf("Sending ticket:\n%v \nto email address %v\n", ticket, email)
	fmt.Println("####################\n")
	wg.Done()
}