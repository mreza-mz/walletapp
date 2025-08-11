package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
)

type internalError error

var (
	ErrMarshalBody        = internalError(errors.New("failed to marshal body"))
	ErrCreatingHttpClient = internalError(errors.New("failed to create http client"))
	ErrExecuteHttpClient  = internalError(errors.New("failed to execute http client"))
	ErrReadBody           = internalError(errors.New("failed to read body"))
)

func request(ctx context.Context, method string, url string, requestBody any, headers ...Header) (Response[[]byte, []byte], error) {
	res := Response[[]byte, []byte]{}

	var bodyReader io.Reader
	if method != http.MethodGet {
		// marshaling json and pass it as body
		jsonBody, mErr := json.Marshal(requestBody)
		if mErr != nil {
			return res, fmt.Errorf("%e, err: %e", ErrMarshalBody, mErr)
		}

		bodyReader = bytes.NewReader(jsonBody)
	}

	client := &http.Client{
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}
	req, rErr := http.NewRequestWithContext(ctx, method, url, bodyReader)
	if rErr != nil {
		return res, ErrCreatingHttpClient
	}

	// adding headers to the request
	for _, header := range headers {
		req.Header.Add(header.Key, header.Value)
	}

	// executing http request
	response, dErr := client.Do(req)
	if dErr != nil {
		return res, fmt.Errorf("%e, err: %e", ErrExecuteHttpClient, dErr)
	}
	defer response.Body.Close()

	// before here errors are for the whole request process
	res.Code = response.StatusCode

	body, rErr := io.ReadAll(response.Body)
	if rErr != nil {
		return res, fmt.Errorf("%e, err: %e", ErrReadBody, rErr)
	}

	if response.StatusCode >= 300 && response.StatusCode < 400 {
		// handle redirection here
		location := response.Header.Get("Location")
		res.Data = []byte(location)
		res.Message = "redirected"

		return res, nil
	}

	// error handling logic
	if response.StatusCode >= 400 {
		res.ErrorData = body
	}

	res.Data = body
	return res, nil
}
