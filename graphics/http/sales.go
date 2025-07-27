package http

import (
	"encoding/json"
)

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

// Parses generic attributes into a strongly typed struct
func MapAttributes(attrs []Attribute) FarmPlotAttributes {
	fp := FarmPlotAttributes{}

	for _, attr := range attrs {
		switch attr.TraitType {
		case "id":
			fp.ID = attr.Value.(string)
		case "Price":
			fp.Price = attr.Value.(string)
		case "farmName":
			fp.FarmName = attr.Value.(string)
		case "description":
			fp.Description = attr.Value.(string)
		case "cropType":
			fp.CropType = attr.Value.(string)
		case "owner":
			fp.Owner = attr.Value.(string)
		case "image":
			fp.Image = attr.Value.(string)
		case "location":
			fp.Location = attr.Value.(string)
		case "createdAt":
			fp.CreatedAt = attr.Value.(string)
		case "coordinates":
			if coords, ok := attr.Value.(map[string]any); ok {
				fp.Coordinates = Coordinates{
					Latitude: coords["lat"].(float64),
					Longitude: coords["lng"].(float64),
				}
			}
		}
	}

	return fp
}

// Fetch and decode all farm plot NFTs
func GetFarmPlotNFTs() ([]FarmPlotNFT, error) {
	response, err := SendGetRequest(Host+"/api/farm-plots", nil)
	if err != nil {
		return nil, err
	}

	var farmPlots FarmPlotNFTResponse
	err = json.Unmarshal(response, &farmPlots)
	if err != nil {
		return nil, err
	}

	return farmPlots.Result, nil
}
