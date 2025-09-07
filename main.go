package main

import (
	"bytes"
	"container/list"
	"fmt"
	"io"
	"log"
	"net/http"
	"slices"

	"golang.org/x/net/html"
)

const (
	// HOST = "scrape-me.dreamsofcode.io"
	HOST = "wdpmshop.com.tw"
)

// https://wdpmshop.com.tw/

/*
for now

1. check if the link is working
2. go throw every page

next phase

put data in database and go throw every page

*/

func main() {
	log.Println("check-service start")

	uriList := list.New()
	uriList.PushBack("/")
	pathUsedSet := make(map[string]bool)
	pathUsedSet["/"] = true

	errorStatusCodes := []string{"404", "401", "418"}
	failUri := []string{}
	counter := 0

	for uriList.Len() > 0 && counter < 5 {
		front := uriList.Front().Value.(string)
		links, err := crawlPage(front)
		if err != nil {
			if slices.Contains(errorStatusCodes, err.Error()) {
				failUri = append(failUri, uriList.Front().Value.(string))
			}
			// log.Println(err)
		}

		if uriList.Len() > 0 {
			uriList.Remove(uriList.Front())
		}

		for _, link := range links {
			if !pathUsedSet[link] {
				uriList.PushBack(link)
				pathUsedSet[link] = true
			}
		}
		counter++
		if uriList.Len() > 0 {
			fmt.Println("uriList", uriList.Front().Value)
		}

	}
	// fmt.Println("scan paths: ", pathUsedSet)
	fmt.Println("fail path: ", failUri)
}

func crawlPage(path string) ([]string, error) {
	var result []string

	request, err := http.NewRequest("GET", "http://"+HOST+path, nil)
	if err != nil {
		log.Println(err)
		return nil, err
	}

	client := &http.Client{}

	response, err := client.Do(request)
	if err != nil {
		log.Println(err)
		return nil, err
	}
	defer response.Body.Close()

	// Check if the request was successful
	if response.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%d", response.StatusCode)
	}

	// Read the HTML content from the response body
	htmlBytes, err := io.ReadAll(response.Body)
	if err != nil {
		log.Println("Error reading response body:", err)
		return nil, err
	}

	z := html.NewTokenizer(bytes.NewReader(htmlBytes))
	for {
		if z.Next() == html.ErrorToken {
			break
		}
		t := z.Token()
		if t.Data == "a" {
			ok, href := getHref(t)
			if ok {
				result = append(result, href)
			}
		}
	}
	return result, nil

}
