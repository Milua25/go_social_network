package middlewares

import (
	"log"
	"net/http"
	"slices"
	"strings"
)

type HPPOptions struct {
	CheckQuery                  bool
	CheckHeaders                bool
	CheckParams                 bool
	CheckBody                   bool
	CheckMethod                 bool
	Whitelist                   []string
	Blacklist                   []string
	CheckBodyOnlyForContentType string
}

func Hpp(options HPPOptions) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

			// check if the request is a GET request
			if r.Method == http.MethodPost && isCorrectContentType(r, options.CheckBodyOnlyForContentType) {
				// filter body Params
				filterBodyParams(r, options.Whitelist)
			}

			if options.CheckQuery && r.URL.Query() != nil {
				// filter query params
				filterQueryParams(r, options.Whitelist)
			}

			next.ServeHTTP(w, r)
		})
	}

}

func isCorrectContentType(r *http.Request, contentType string) bool {
	return strings.Contains(r.Header.Get("Content-Type"), contentType)
}

func filterBodyParams(r *http.Request, whitelist []string) {
	err := r.ParseForm()
	if err != nil {
		log.Println("Error parsing form:", err)
		return
	}
	for key, values := range r.Form {
		if len(values) > 1 {
			r.Form.Set(key, values[0])
		}
		// check if the key is in the whitelist
		if !isWhitelisted(key, whitelist) {
			r.Form.Del(key)
		}
	}

}

func filterQueryParams(r *http.Request, whitelist []string) {
	queryParams := r.URL.Query()
	for key, values := range queryParams {
		if len(values) > 1 {
			queryParams.Set(key, values[0])
		}
		// check if the key is in the whitelist
		if !isWhitelisted(key, whitelist) {
			queryParams.Del(key)
		}
	}
	r.URL.RawQuery = queryParams.Encode()
}

func isWhitelisted(key string, whitelist []string) bool {
	return slices.Contains(whitelist, key)
}
