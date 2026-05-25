package jolde

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"runtime/debug"
)

// HttpStatuser can be implemented by errors to override the default HTTP status code.
type HttpStatuser interface {
	HttpStatus() HttpStatus
}

// errorStatus extracts an HttpStatus from err if it implements HttpStatuser, otherwise returns defaultStatus.
func errorStatus(err error, defaultStatus int) HttpStatus {
	var st HttpStatuser
	if errors.As(err, &st) {
		return st.HttpStatus()
	}
	return HttpStatus(defaultStatus)
}

const stdErrTmpl = `{"error":%q, "details":%q}` + "\n"

const (
	stdDecodeErrorStatus = http.StatusBadRequest
	stdHandleErrorStatus = http.StatusInternalServerError
	stdEncodeErrorStatus = http.StatusInternalServerError
)

// StdDecodeError writes a JSON error response for request decoding failures (default 400).
func StdDecodeError(w http.ResponseWriter, r *http.Request, err error) HttpStatus {
	status := errorStatus(err, stdDecodeErrorStatus)
	w.WriteHeader(int(status))
	fmt.Fprintf(w, stdErrTmpl, "unable to decode request", err)
	return status
}

// StdHandlerError writes a JSON error response for handler errors (default 500). If the error implements json.Marshaler, its JSON representation is used as the response body.
func StdHandlerError(w http.ResponseWriter, r *http.Request, err error) HttpStatus {
	status := errorStatus(err, stdHandleErrorStatus)
	w.WriteHeader(int(status))
	if ms, ok := err.(json.Marshaler); ok {
		b, merr := ms.MarshalJSON()
		if merr != nil {
			// Join both errors to fallthrough below.
			err = errors.Join(err, fmt.Errorf("error marshalling also errored: %w", merr))
		} else {
			w.Write(b)
			err = nil
		}
	}
	if err != nil {
		fmt.Fprintf(w, stdErrTmpl, "error handling request", err)
	}
	return status
}

// StdEncodeError writes a JSON error response for response encoding failures (default 500).
func StdEncodeError(w http.ResponseWriter, r *http.Request, err error) HttpStatus {
	status := errorStatus(err, stdEncodeErrorStatus)
	w.WriteHeader(int(status))
	fmt.Fprintf(w, stdErrTmpl, "unable to encode response ", err)
	return status
}

// StdRecover handles a panic recovered during request handling by logging it with a stack trace and returning 500.
func StdRecover(w http.ResponseWriter, r *http.Request, p any) HttpStatus {
	log.Printf("panic handling %s %s: %v\n%s", r.Method, r.URL.Path, p, debug.Stack())
	w.WriteHeader(http.StatusInternalServerError)
	fmt.Fprintf(w, stdErrTmpl, "internal server error", fmt.Sprintf("panic: %v", p))
	return http.StatusInternalServerError
}

// StdFinished logs an access log line for the completed request.
func StdFinished(fi FinishedInfo) {
	log.Printf("%s %s %d read=%d wrote=%d err=%v",
		fi.R.Method, fi.R.URL.Path, fi.Status, fi.Read, fi.Wrote, fi.Err)
}

// StdWC is a standard WrapperConfig with default error handlers.
var StdWC WrapperConfig = WrapperConfig{
	DecodeError:  StdDecodeError,
	HandlerError: StdHandlerError,
	EncodeError:  StdEncodeError,
	Recover:      StdRecover,
	Finished:     StdFinished,
}

// StdWrap wraps h using StdWC.
func StdWrap[ReqT, ResT any](h Handler[ReqT, ResT]) http.HandlerFunc {
	return Wrap(StdWC, h)
}
