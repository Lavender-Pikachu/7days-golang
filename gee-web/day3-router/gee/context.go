package gee

import "net/http"

type H map[string]any

type Context struct {
	// origin objects
	Writer http.ResponseWriter
	Req    *http.Request //
	// request info
	Path   string
	Method string
	Params map[string]string
	// response info
	StatusCode int
}

func (ctx *Context) Param(key string) string {
	value, _ := ctx.Params[key]
	return value
}
