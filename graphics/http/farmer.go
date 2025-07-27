package http

import "encoding/json"

type SellRequest struct {
	ID          string `json:"id"`
	Status      string `json:"status"`
	RequestedAt string `json:"requestedAt"` // ISO 8601 datetime string
	UpdatedAt   string `json:"updatedAt"`   // ISO 8601 datetime string
}

type Farmer struct {
	Username      string `json:"username"`
	WalletAddress string `json:"walletAddress"`
	Level         int    `json:"level"`
	Experience    int    `json:"experience"`
	CreatedAt     string `json:"createdAt"`
	RequestCount  int    `json:"requestCount"`
}

type FarmerProfile struct {
	Farmer
	SellRequests []SellRequest `json:"sellRequests"`
}

func GetFarmers() ([]Farmer, error) {
	response, _ := SendGetRequest(Host+"/api/farmers", nil)
	var farmers []Farmer
	json.Unmarshal(response, &farmers)

	return farmers, nil
}

func GetFarmerProfile(username string) (FarmerProfile, error) {
	response, _ := SendGetRequest(Host+"/api/farmer/"+username, nil)
	var farmer FarmerProfile
	json.Unmarshal(response, &farmer)

	return farmer, nil
}
