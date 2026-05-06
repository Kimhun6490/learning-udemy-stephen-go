package main

import (
	"fmt"
	"net/http"
)

func main() {
	links := []string{
		"https://www.google.com",
		"https://www.facebook.com",
		"https://www.twitter.com",
		"https://www.linkedin.com",
		"https://www.github.com",
	}

	c := make(chan string)

	for _, link := range links {
		go checkLink(link, c)
	}

	// fmt.Println(<-c)

	// for i := 0; i < len(links); i++ {
	// 	fmt.Println(<-c)
	// }

	// Repeating Routines
	for {
		go checkLink(<-c, c)
	}

	// Repeating Routines
	// for l := range c {
	// 	// time.Sleep(5 * time.Second)
	// 	// go checkLink(l, c)

	// 	go func() {
	// 		time.Sleep(5 * time.Second)
	// 		checkLink(l, c)
	// 	}()
	// }
}

func checkLink(link string, c chan string) {
	_, err := http.Get(link)
	if err != nil {
		fmt.Println(link, "might be down!")
		c <- link
		return
	}

	fmt.Println(link, "is up!")
	c <- link
}
