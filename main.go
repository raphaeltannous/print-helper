package main

import (
	"flag"
	"fmt"
	"log"
	"strconv"
	"strings"
)

var (
	startPage int
	endPage   int
)

func init() {
	flag.IntVar(&startPage, "start", 0, "Start page.")
	flag.IntVar(&endPage, "end", 0, "End page.")
}

func main() {
	flag.Parse()

	if endPage <= startPage {
		log.Fatal("endPage should be greater than or equal to startPage.")
	}

	oddPages := make([]string, 0, ((endPage-startPage)/2)+1)
	evenPages := make([]string, 0, ((endPage-startPage)/2)+1)
	for pageNumber := startPage; pageNumber <= endPage; pageNumber++ {
		if pageNumber%2 == 0 {
			evenPages = append(evenPages, strconv.Itoa(pageNumber))
		} else {
			oddPages = append(oddPages, strconv.Itoa(pageNumber))
		}
	}

	fmt.Println(strings.Join(oddPages, ","))
	fmt.Println(strings.Join(evenPages, ","))
}
