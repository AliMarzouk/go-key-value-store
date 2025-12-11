package main

import (
	"testing"
)

func TestIsSetCommandValid_shouldReturnError_whenNotThreeElementsInCommand(t *testing.T) {
	testCases := []struct {
		command  string
		expected bool
	}{
		{`SET name "hey"`, true},
		{"SET age 33", true},
		{`SET name`, false},
		{"SET age", false},
		{"SET", false},
	}

	for _, testCase := range testCases {
		t.Run(testCase.command, func(t *testing.T) {
			result := isValidSetCommand(testCase.command)
			if (result == nil) != testCase.expected {
				t.Errorf("%s : expected %v got %v", testCase.command, testCase.expected, result)
			}
		})
	}
}

func TestIsGetCommandValid_shouldReturnError_whenNotTwoElementsInCommand(t *testing.T) {
	testCases := []struct {
		command  string
		expected bool
	}{
		{`GET "name"`, true},
		{"GET age", true},
		{`GET`, false},
		{"GET age age value value", false},
	}

	for _, testCase := range testCases {
		t.Run(testCase.command, func(t *testing.T) {
			result := isValidGetCommand(testCase.command)
			if (result == nil) != testCase.expected {
				t.Errorf("%s : expected %v got %v", testCase.command, testCase.expected, result)
			}
		})
	}
}

func TestCheckCommandValidity_shouldCallAppropriateFunction(t *testing.T) {
	mockValidator := func(numberCalls *int) func(string) error {
		return func(string) error {
			*numberCalls++
			return nil
		}
	}

	var numberCallsGetValidator, numberCallsSetValidator int

	validityCheck = map[string]func(string) error{
		"GET": mockValidator(&numberCallsGetValidator),
		"SET": mockValidator(&numberCallsSetValidator),
	}

	checkCommandValidity("get", "get age 33")
	if numberCallsGetValidator != 1 {
		t.Errorf("shoud call the get validator. Number calls : %v", numberCallsGetValidator)
	}
	checkCommandValidity("sEt", "sEt age 33")
	if numberCallsSetValidator != 1 {
		t.Errorf("shoud call the set validator. Number calls : %v", numberCallsSetValidator)
	}
}

func TestCheckCommandValidity_shouldReturnError_whenNoValidatorAttached(t *testing.T) {
	validityCheck = map[string]func(string) error{}

	result := checkCommandValidity("HEYOO", "HEYOO age 33")
	if result == nil {
		t.Error("Expect an error to be returned, got nil instead")
	}
}
