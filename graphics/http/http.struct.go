package http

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
	Supply 		string `json:"supply"`
}

// SellRequestResponse represents the complete sell request response from the API
type SellRequestResponse struct {
	Request  SellRequestDetail `json:"request"`
	FarmPlot FarmPlot          `json:"farmPlot"`
}


type FarmPlotNFTResponse struct {
	Result []FarmPlotNFT `json:"result"`
}

// FarmPlotNFT represents a farm plot NFT on the blockchain
type FarmPlotNFT struct {
	Metadata       Metadata `json:"metadata"`
	Owner          string   `json:"owner"`
	QuantityOwned  string   `json:"quantityOwned"`
	Supply         string   `json:"supply"`
	Type           string   `json:"type"`
}

type Metadata struct {
	Attributes      []Attribute `json:"attributes"`
	BackgroundColor string      `json:"background_color"`
	Description     string      `json:"description"`
	ExternalURL     string      `json:"external_url"`
	ID              string      `json:"id"`
	Image           string      `json:"image"`
	Name            string      `json:"name"`
	URI             string      `json:"uri"`
}

type Attribute struct {
	TraitType string      `json:"trait_type"`
	Value     any         `json:"value"`
}

type FarmPlotAttributes struct {
	ID          string      `json:"id"`
	Price       string      `json:"price"`
	FarmName    string      `json:"farmName"`
	Description string      `json:"description"`
	CropType    string      `json:"cropType"`
	Owner       string      `json:"owner"`
	Image       string      `json:"image"`
	Location    string      `json:"location"`
	Coordinates Coordinates `json:"coordinates"`
	CreatedAt   string      `json:"createdAt"`
}

// DirectListingRequest represents the request body for creating a direct listing
type DirectListingRequest struct {
	TokenID             string 		`json:"tokenId"`
	PricePerToken       string 		`json:"pricePerToken"`
	IsReservedListing   bool   		`json:"isReservedListing"`
	Quantity            string 		`json:"quantity"`
	StartTimestamp      int64  		`json:"startTimestamp"`
	EndTimestamp        int64  		`json:"endTimestamp"`
}

// DirectListingResponse represents the response from creating a direct listing
type DirectListingResponse struct {
	Result struct {
		ID string `json:"id"`
	} `json:"result"`
}


type Response struct {
	Message string `json:"message"`
}