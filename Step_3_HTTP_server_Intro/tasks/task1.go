package main

import "fmt"

func BuildHTTPRequest(method, url, host, headers, body string) string {
	request := fmt.Sprintf("%s %s HTTP/1.1\r\n", method, url)
	request += fmt.Sprintf("Host: %s\r\n", host)

	if headers != "" {
		request += headers
	}

	request += "\r\n"

	if body != "" {
		request += body
	}

	return request
}

func main() {
	r := BuildHTTPRequest(
		"POST",
		"/api/users",
		"example.com",
		"Content-Type: application/json\r\nAuthorization: Bearer abc123\r\n",
		`{"name":"John Doe","email":"johndoe@example.com","password":"123456"}`,
	)
	fmt.Println(r)
}
