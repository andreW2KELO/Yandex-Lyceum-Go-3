package main

import (
	"fmt"
	"strconv"
	"strings"
)

func ParseHTTPStatus(statusLine string) (code int, reason string) {
	parts := strings.SplitN(statusLine, " ", 3)
	code, _ = strconv.Atoi(parts[1])
	return code, parts[2]
}

func main() {
	cod, reas := ParseHTTPStatus("HTTP/1.1 418 I'm a teapot")
	fmt.Println(cod)
	fmt.Println(reas)
}
