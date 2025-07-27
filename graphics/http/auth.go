package http



var AccessToken string = ""
var RefreshToken string = ""

var Username string = ""
var WalletAddress string = ""

// LoginResponse represents the response from the login API
type LoginResponse struct {
	Username     string     `json:"username"`
	AccessToken  string    `json:"accessToken"`
	RefreshToken string    `json:"refreshToken"`
}

// WalletData contains wallet-related information
type WalletData struct {
	SmartWalletAddress string  `json:"smartWalletAddress"`
	EthBalance        string  `json:"ethBalance"`
	SwellBalance      string  `json:"swellBalance"`
	RsWETHBalance     string  `json:"rsWETHBalance"`
	DagriBalance      string  `json:"dagriBalance"`
	NativeBalance     string  `json:"nativeBalance"`
}

func Login(username string, password string) (*LoginResponse, int, error) {
	payload := map[string]string{
		"username": username,
		"password": password,
	}

	var response LoginResponse
	statusCode, _, err := SendPostRequest(Host+"/api/login/decentra", payload, &response)
	if err != nil {
		return nil, statusCode, err
	}

	// Only set tokens if login was successful (status code 200)
	if statusCode == 200 {
		AccessToken = response.AccessToken
		RefreshToken = response.RefreshToken
		Username = response.Username
	}

	return &response, statusCode, nil
}
