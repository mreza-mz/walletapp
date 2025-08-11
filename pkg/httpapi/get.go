package httpapi

import (
	"context"
	"encoding/json"
	"fmt"
)

type Header struct {
	Key   string
	Value string
}

type Response[D any, E any] struct {
	Data      D
	Code      int
	Message   string
	ErrorData E
}

func (d Response[D, E]) IsRedirected() bool {
	return d.Code >= 300 && d.Code < 400
}

func (d Response[D, E]) Error() string {
	return fmt.Sprintf("error code: %d - %s", d.Code, d.Message)
}

func (d Response[D, E]) Failed() bool {
	return d.Code >= 400
}

func GetGeneric[D any, E any](ctx context.Context, url string, headers ...Header) (Response[D, E], error) {
	const method = "GET"
	getResponse, err := request(ctx, method, url, nil, headers...)
	if err != nil {
		return Response[D, E]{}, err
	}
	response := Response[D, E]{
		Code:    getResponse.Code,
		Message: getResponse.Message,
	}

	if len(getResponse.Data) > 0 {
		if uErr := json.Unmarshal(getResponse.Data, &response.Data); uErr != nil {
			return response, nil
		}
	}

	if len(getResponse.ErrorData) > 0 {
		if uErr := json.Unmarshal(getResponse.ErrorData, &response.ErrorData); uErr != nil {
			return response, nil
		}
	}

	return response, nil
}

func Get(ctx context.Context, url string, headers ...Header) (Response[[]byte, []byte], error) {
	const method = "GET"

	responseBody, err := request(ctx, method, url, nil, headers...)
	// check for internal errors
	if err != nil {
		return responseBody, err
	}

	// Convert the old response to the new type
	return Response[[]byte, []byte]{
		Data:      responseBody.Data,
		Code:      responseBody.Code,
		Message:   responseBody.Message,
		ErrorData: responseBody.ErrorData,
	}, nil
}
