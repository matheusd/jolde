// Package main is a simple example server demonstrating the jolde wrapper.
//
// It exposes three routes that illustrate the three outcomes a jolde.Handler
// can produce: a successful response, a returned error, and a panic.
//
// Usage:
//
//	go run . [addr]        # addr defaults to :8080
//
// Example requests:
//
//	curl -s -X POST localhost:8080/echo  -d '{"message":"hello"}'
//	curl -s -X POST localhost:8080/error -d '{}'
//	curl -s -X POST localhost:8080/panic -d '{}'
package main

import (
	"fmt"
	"net/http"
	"os"

	"matheusd.com/jolde"
)

// EchoRequest is the request body for the /echo endpoint.
type EchoRequest struct {
	Message string `json:"message"`
}

// EchoResponse is the response body for the /echo endpoint.
type EchoResponse struct {
	Echo string `json:"echo"`
}

// echoHandler returns the request message unchanged.
func echoHandler(rc jolde.ReqContext, req *EchoRequest) (*EchoResponse, error) {
	return &EchoResponse{Echo: req.Message}, nil
}

// errForbidden is a custom error that returns the StatusForbidden error.
type errAlways struct{}

func (errAlways) Error() string                { return "always errors as forbidden" }
func (errAlways) HttpStatus() jolde.HttpStatus { return http.StatusForbidden }

// errorHandler always returns an error, producing a 500 response via StdHandlerError.
func errorHandler(rc jolde.ReqContext, req *struct{}) (*struct{}, error) {
	return nil, errAlways{}
}

// PanicRequest is the (empty) request body for the /panic endpoint.
type PanicRequest struct{}

// PanicResponse is the (empty) response body for the /panic endpoint.
type PanicResponse struct{}

// panicHandler always panics. Because jolde.Wrap does not recover from panics,
// the HTTP server's built-in recovery will handle it and close the connection.
func panicHandler(rc jolde.ReqContext, req *PanicRequest) (*PanicResponse, error) {
	panic("this handler always panics")
}

func realMain() error {
	addr := ":8080"
	if len(os.Args) > 1 {
		addr = os.Args[1]
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/echo", jolde.StdWrap(echoHandler))
	mux.HandleFunc("/error", jolde.StdWrap(errorHandler))
	mux.HandleFunc("/panic", jolde.StdWrap(panicHandler))

	fmt.Printf("Listening on %s\n", addr)
	fmt.Println("  POST /echo   - echoes the request message")
	fmt.Println("  POST /error  - returns an error response")
	fmt.Println("  POST /panic  - triggers a panic")
	return http.ListenAndServe(addr, mux)
}

func main() {
	if err := realMain(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err.Error())
		os.Exit(1)
	}
}
