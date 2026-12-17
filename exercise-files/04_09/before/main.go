package main

import (
    "fmt"
)

type Train struct {
    name        string
    location    string
    passengers  []string
}

// Command Interface
type Command interface {
    Execute(*Train)
}

// Concrete Command 1
type AddPassengerCommand struct {
    passenger string
}

func (c *AddPassengerCommand) Execute(train *Train) {
    train.passengers = append(train.passengers, c.passenger)
	fmt.Println("New passenger on board: " + c.passenger)
}


// Concrete Command 2 
type MoveTrainCommand struct {
    location string
}

func (c *MoveTrainCommand) Execute(train *Train) {
    train.location = c.location
	fmt.Println("The train is locatied at: " + train.location)
}

// Invoker 
type Invoker struct {
    command Command
}

func (i *Invoker) ExecuteCommand(train *Train) {
    i.command.Execute(train)
}


func main() {
	
}