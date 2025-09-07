package main

import (
	"strings"

	"golang.org/x/net/html"
)

func getHref(aToken html.Token) (ok bool, href string) {
	for _, a := range aToken.Attr {
		if a.Key == "href" {
			if len(a.Val) == 0 || !strings.HasPrefix(a.Val, "http") {
				href = a.Val
				ok = true
				return ok, href
			}
			ok = false
			href = a.Val
		}
	}
	return ok, href
}
