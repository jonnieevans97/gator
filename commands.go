package main

import (
	"errors"
)

type command struct {
	name      string
	arguments []string
}

type commands struct {
	commandMap map[string]func(*state, command) error
}

func (c *commands) run(s *state, cmd command) error {
	function, exists := c.commandMap[cmd.name]
	if !exists {
		return errors.New("Command not found")
	}

	return function(s, cmd)
}

func (c *commands) register(name string, f func(*state, command) error) {

	c.commandMap[name] = f

}
