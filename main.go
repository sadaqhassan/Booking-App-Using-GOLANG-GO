package main

import "fmt"

func myApp()  {
	var booking [50]string;
	booking[0] = "hello" 
	var remainingTickets uint = 50

	// name
	var userName string ;
	fmt.Println("Enter Your Name :")
	fmt.Scan(&userName)

	// email
	var userEmail string ;
	fmt.Println("Enter Your Email :")
	fmt.Scan(&userEmail)

	// ticket
	var UserTickets uint
	fmt.Println("Enter Your Ticket :")
	fmt.Scan(&UserTickets)


	if remainingTickets < UserTickets {
		fmt.Print("waxaa laguu ogolyahay %v wax kayar", remainingTickets)
		fmt.Scan(&UserTickets);
		return
	}
	remainingTickets = remainingTickets - UserTickets


	fmt.Println("user name is",userName );
	fmt.Println("user Email is",userEmail );
	fmt.Println("user Ticket is",UserTickets);
	fmt.Println("Remaining tickets are",remainingTickets);

} 














func main()  {
	myApp()
}
