package http

import (
	"encoding/json"
	"fmt"
)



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


func CreateDirectListing(request DirectListingRequest) error {
	_, response, err := SendPostRequest(Host+"/api/create-listing", request, nil)
	if err != nil {
		return fmt.Errorf("failed to send request: %w", err)
	}

	var result DirectListingResponse
	err = json.Unmarshal(response, &result)
	if err != nil {
		return fmt.Errorf("failed to parse response: %w", err)
	}

	// You might want to add additional validation of the result here
	return nil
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
