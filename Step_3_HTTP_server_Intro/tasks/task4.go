package main

import (
	"fmt"
	"strings"
)

func MakeCurlCommand(method, url, headers, body string) string {
	res := "curl"
	if method != "GET" {
		res += " -X " + method
	}

	for _, value := range strings.Split(headers, "\n") {
		if value != "" {
			res += fmt.Sprintf(" -H '%s'", value)
		}
	}
	if body != "" {
		res += fmt.Sprintf(" --data '%s'", body)
	}
	res += " " + url

	return res
}

func main() {
	fmt.Println(MakeCurlCommand(
		"GET",
		"https://ya.ru",
		"",
		"",
	))
}
