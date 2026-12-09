// Package export_wasi_http_handler implements the wasi:http/handler export
// that the generated wit_exports package calls.
package export_wasi_http_handler

import (
	witTypes "internal/wit/types"

	"internal/wasi/http/v0.3.2/imports/wasi_http_types"
)

type (
	Request   = wasi_http_types.Request
	Response  = wasi_http_types.Response
	ErrorCode = wasi_http_types.ErrorCode
)

// HandleFunc serves each request. It is set by net/http.
var HandleFunc func(*Request) witTypes.Result[*Response, ErrorCode]

func Handle(request *Request) witTypes.Result[*Response, ErrorCode] {
	if HandleFunc == nil {
		request.Drop()
		return witTypes.Err[*Response](wasi_http_types.MakeErrorCodeInternalError(witTypes.Some("no HTTP server")))
	}
	return HandleFunc(request)
}
