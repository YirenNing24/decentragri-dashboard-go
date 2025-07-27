package scenes

import (
	"strconv"

	"graphics.gd/classdb"
	"graphics.gd/classdb/Button"
	"graphics.gd/classdb/Control"
	"graphics.gd/classdb/Label"
	"graphics.gd/classdb/SceneTree"

	http "decentragri-dashboard-go/graphics/http"
)

type UserFarmerDashboard struct {
	Control.Extension[UserFarmerDashboard] `gd:"DashboardFarmerUser"`
	Username                               Label.Instance         `gd:"HBoxContainer/Username"`
	CreatedAt                              Label.Instance         `gd:"HBoxContainer/CreatedAt"`
	RequestCount                           Label.Instance         `gd:"HBoxContainer/RequestCount"`
	Button                           	   Button.Instance 	      `gd:"Button"`
}

func (u *UserFarmerDashboard) SlotData(farmer_data http.Farmer) {

	u.Username.SetText(farmer_data.Username)
	u.CreatedAt.SetText(FormatTime(farmer_data.CreatedAt))
	u.RequestCount.SetText(strconv.Itoa(farmer_data.RequestCount))
}

func (u *UserFarmerDashboard) Ready() {
	u.Button.AsBaseButton().OnPressed(u.OnButtonPressed)

}

func (u *UserFarmerDashboard) OnButtonPressed() {
	farmer_profile_data, _ := http.GetFarmerProfile(u.Username.Text())

	root := SceneTree.Get(u.AsNode())

	// Get the node by path
	windows := root.AsSceneTree().GetNodesInGroup("OuterWindows")
	for _, node := range windows {
		if node.Name() == "FarmerProfile" {
			farmerProfile, _ := classdb.As[*FarmerProfile](node)
			farmerProfile.SetProfileDisplay(farmer_profile_data)
	
		}
	}






}
