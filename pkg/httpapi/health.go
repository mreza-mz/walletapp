package httpapi

import "context"

func HttpHealthCheck(url string, headers ...Header) bool {
	ctx := context.Background()

	res, err := Get(ctx, url)
	if err != nil || res.Code >= 300 {
		return false
	}

	return true
}
