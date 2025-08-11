package httpapi

import (
	"context"
	"encoding/json"
)

func PostGeneric[D any, E any](ctx context.Context, url string, requestBody any, headers ...Header) (Response[D, E], error) {
	const method = "POST"
	if headers == nil {
		headers = []Header{
			{
				Key:   "Content-Type",
				Value: "application/json",
			},
		}
	}
	//logger.L().Debug("PostGenericRequest", slog.Any("Headers", headers), slog.Any("Body", requestBody), slog.Any("Method", method), slog.Any("URL", url))
	getResponse, err := request(ctx, method, url, requestBody, headers...)
	//logger.L().Debug("PostGeneric", slog.Any("GetResponse", getResponse))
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

func Post(ctx context.Context, url string, requestBody any, headers ...Header) ([]byte, error) {
	const method = "POST"

	responseBody, err := request(ctx, method, url, requestBody, headers...)
	if err != nil {
		return nil, err
	}

	return responseBody.Data, nil
}
