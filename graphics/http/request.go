package http

import "encoding/json"






// GetSellRequest retrieves a sell request by its ID
func GetSellRequest(id string) (*SellRequestResponse, error) {
	response, err := SendGetRequest(Host+"/api/request/"+id, nil)
	if err != nil {
		return nil, err
	}

	var result SellRequestResponse
	if err := json.Unmarshal(response, &result); err != nil {
		return nil, err
	}

	return &result, nil
}


func ApproveSellRequest(request SellRequestDetail) (*SellRequestResponse, error) {
	_, response, err := SendPostRequest(Host+"/api/approve-sell-request", request, nil)
	if err != nil {
		return nil, err
	}

	var result SellRequestResponse
	if err := json.Unmarshal(response, &result); err != nil {
		return nil, err
	}

	return &result, nil
}