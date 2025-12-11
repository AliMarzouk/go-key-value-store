package main

import (
	"errors"
	"fmt"
	"strings"
)

type Database struct {
	data SafeMap
}

func (db *Database) Exec(command string) (string, error) {
	commandType := strings.ToUpper(strings.Split(command, " ")[0])
	if validity := checkCommandValidity(commandType, command); validity != nil {
		return "", validity
	} else {
		return "", nil
	}
}

// func execGet(command string) string {

// }

// func execSet(command string) string {

// }

var validityCheck = map[string](func(string) error){
	"GET": isValidGetCommand,
	"SET": isValidSetCommand,
}

func isValidSetCommand(setCommand string) error {
	if len(strings.Split(setCommand, " ")) != 3 {
		return errors.New("get command should have only 2 elements")
	}
	return nil
}

func isValidGetCommand(getCommand string) error {
	if len(strings.Split(getCommand, " ")) != 2 {
		return errors.New("get command should have only 2 elements")
	}
	return nil
}

func checkCommandValidity(commandType, command string) error {
	commandType = strings.ToUpper(commandType)
	if validityCheck[commandType] != nil {
		return validityCheck[commandType](command)
	} else {
		return fmt.Errorf("command %v unrecognized", commandType)
	}
}
