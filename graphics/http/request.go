package http

import "encoding/json"




type Request struct {
	ID          string `json:"id"`
	Status      string `json:"status"`
	RequestedAt string `json:"requestedAt"`
	Note        string `json:"note"`
	ApprovedAt  string `json:"approvedAt"`
	ApprovedBy  string `json:"approvedBy"`

}

type Coordinates struct {
	Latitude  float64 `json:"lat"`
	Longitude float64 `json:"long"`
}

type FarmPlot struct {
	ID          string 		`json:"id"`
	FarmName    string 		`json:"farmName"`
	Description string 		`json:"description"`
	CropType    string 		`json:"cropType"`
	Owner       string 		`json:"owner"`
	Image       string 		`json:"image"`
	CreatedAt   string 		`json:"createdAt"`
	UpdatedAt   string 		`json:"updatedAt"`
	Location    string 		`json:"location"`
	Coordinates Coordinates `json:"coordinates"`
}


type SellRequestWithFarm struct {
	Request  Request `json:"request"`
	FarmPlot FarmPlot `json:"farmPlot"`
}


// SellRequestResponse represents the complete sell request with all related data
// SellRequestDetail represents the request part of the sell request response
type SellRequestDetail struct {
	ID          string `json:"id"`
	Status      string `json:"status"`
	RequestedAt string `json:"requestedAt"`
	Note        string `json:"note"`
	ApprovedAt  string `json:"approvedAt"`
	ApprovedBy  string `json:"approvedBy"`
	Price       string `json:"price"`
}

// SellRequestResponse represents the complete sell request response from the API
type SellRequestResponse struct {
	Request  SellRequestDetail `json:"request"`
	FarmPlot FarmPlot          `json:"farmPlot"`
}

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