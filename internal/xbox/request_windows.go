package xbox

import "net/http"

func doXboxRequest(req *http.Request) (*http.Response, error) {
	return xboxClientFor(req.Context()).Do(req)
}
