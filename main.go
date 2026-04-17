package main

import (
	"fmt"
)

func main() {
	// var colors map[string]string

	// colors := make(map[string]string)
	// colors["red"] = "#ff0000"
	// colors["green"] = "#00ff00"
	// colors["blue"] = "#0000ff"
	// delete(colors, "red")

	colors := map[string]string{
		"red":   "#ff0000",
		"green": "#00ff00",
		"blue":  "#0000ff",
	}

	// fmt.Println(colors)
	printMap(colors)
}

func printMap(c map[string]string) {
	for key, value := range c {
		fmt.Printf("Hex code for %s is %s\n", key, value)
	}
}
