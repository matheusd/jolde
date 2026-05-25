package jolde

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
)

// HttpStatus is an HTTP status code.
type HttpStatus int

// ReqContext holds the context and original HTTP primitives for a request.
type ReqContext struct {
	Ctx   context.Context
	R     *http.Request
	W     http.ResponseWriter
	Extra any
}

// FinishedInfo is the information passed to the Finished callback after a request completes.
type FinishedInfo struct {
	R      *http.Request
	Status HttpStatus
	Read   int
	Wrote  int
	Err    error
}

// Handler is a typed JSON handler that decodes ReqT from the request body and encodes ResT as the response.
type Handler[ReqT, ResT any] func(ReqContext, *ReqT) (*ResT, error)

// Wrap returns an http.HandlerFunc that decodes JSON into ReqT, calls h, and encodes the ResT response as JSON.
func Wrap[ReqT, ResT any](wc WrapperConfig, h Handler[ReqT, ResT]) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		cw := &countResponseWriter{ResponseWriter: w}
		var fi FinishedInfo
		fi.R = r
		defer func() {
			fi.Wrote = cw.n
			wc.Finished(fi)
		}()
		if wc.Recover != nil {
			defer func() {
				if p := recover(); p != nil {
					fi.Err = fmt.Errorf("panic: %v", p)
					fi.Status = wc.Recover(cw, r, p)
				}
			}()
		}

		var req ReqT
		fi.Status, fi.Read, fi.Err = wc.readRequest(cw, r, &req)
		if fi.Err != nil {
			return
		}

		rc := ReqContext{
			Ctx: r.Context(),
			R:   r,
			W:   cw,
		}

		res, err := h(rc, &req)
		if err != nil {
			fi.Status = wc.HandlerError(cw, r, err)
			fi.Err = err
			return
		}

		fi.Status, fi.Err = wc.writeResponse(cw, r, res)
	}
}

// WrapperConfig configures error handling and completion callbacks for wrapped handlers.
type WrapperConfig struct {
	DecodeError  func(w http.ResponseWriter, r *http.Request, err error) HttpStatus
	HandlerError func(w http.ResponseWriter, r *http.Request, err error) HttpStatus
	EncodeError  func(w http.ResponseWriter, r *http.Request, err error) HttpStatus
	// Recover, if non-nil, is called when the handler panics. If nil, the panic propagates.
	Recover  func(w http.ResponseWriter, r *http.Request, p any) HttpStatus
	Finished func(fi FinishedInfo)
}

func (wc *WrapperConfig) readRequest(w http.ResponseWriter, r *http.Request, req any) (HttpStatus, int, error) {
	w.Header().Set("Content-Type", "application/json")

	cr := &countReader{r: r.Body}
	dec := json.NewDecoder(cr)
	err := dec.Decode(req)
	if err != nil {
		status := wc.DecodeError(w, r, err)
		return status, cr.n, err
	}

	return http.StatusOK, cr.n, nil
}

func (wc *WrapperConfig) writeResponse(w http.ResponseWriter, r *http.Request, res any) (HttpStatus, error) {
	enc := json.NewEncoder(w)
	err := enc.Encode(res)
	if err != nil {
		status := wc.EncodeError(w, r, err)
		return status, err
	}
	return http.StatusOK, nil
}