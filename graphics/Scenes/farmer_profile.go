package scenes

import (
	"decentragri-dashboard-go/graphics/http"
	"strconv"

	"graphics.gd/classdb"
	"graphics.gd/classdb/Control"
	"graphics.gd/classdb/HBoxContainer"
	"graphics.gd/classdb/Label"
	"graphics.gd/classdb/LineEdit"
	"graphics.gd/classdb/PackedScene"
	"graphics.gd/classdb/Resource"
	"graphics.gd/classdb/SceneTree"
	"graphics.gd/classdb/VBoxContainer"
	"graphics.gd/variant/Color"
)

var UserFarmerRequestScene PackedScene.Instance = Resource.Load[PackedScene.Instance]("res://Scenes/user_farmer_request.tscn")

type FarmerProfile struct {
	Control.Extension[FarmerProfile] `gd:"ProfileFarmer"`
	Username                         LineEdit.Instance      `gd:"HBoxContainer/VBoxContainer/Panel2/HBoxContainer/VBoxContainer/VBoxContainer/VBoxContainer/HBoxContainer/VBoxContainer/Username"`
	CreatedAt                        LineEdit.Instance      `gd:"HBoxContainer/VBoxContainer/Panel2/HBoxContainer/VBoxContainer/VBoxContainer/VBoxContainer/HBoxContainer4/VBoxContainer/CreatedAt"`
	WalletAddress                    LineEdit.Instance      `gd:"HBoxContainer/VBoxContainer/Panel2/HBoxContainer/VBoxContainer/VBoxContainer/VBoxContainer/HBoxContainer3/VBoxContainer3/WalletAddress"`
	RequestCount                     Label.Instance         `gd:"HBoxContainer/VBoxContainer2/Panel2/HBoxContainer/VBoxContainer/VBoxContainer/HBoxContainer/VBoxContainer/HBoxContainer/RequestCount"`
	RequestsContainer                VBoxContainer.Instance `gd:"HBoxContainer/VBoxContainer2/Panel2/HBoxContainer/VBoxContainer/VBoxContainer/SmoothScrollContainer/RequestsContainer"`
}

func (f *FarmerProfile) Ready() {
	f.AsNode().AddToGroup("OuterWindows")
}

func (f *FarmerProfile) SetProfileDisplay(farmer_profile http.FarmerProfile) {
	f.Username.SetText(farmer_profile.Username)
	f.CreatedAt.SetText(FormatTime(farmer_profile.CreatedAt))
	f.WalletAddress.SetText(farmer_profile.WalletAddress)
	f.RequestCount.SetText(strconv.Itoa(farmer_profile.RequestCount))

	root := SceneTree.Get(f.AsNode())
	innerWindows := root.AsSceneTree().GetNodesInGroup("InnerWindowsContainer")
	for _, Container := range innerWindows {
		if Container.Name() == "InnerWindowsContainer" {
			HBoxContainer, _ := classdb.As[HBoxContainer.Instance](Container)
			HBoxContainer.AsCanvasItem().SetVisible(true)

		}

	}

	outerWindows := root.AsSceneTree().GetNodesInGroup("OuterWindowsContainer")
	for _, Container := range outerWindows {
		if Container.Name() == "OuterWindowsContainer" {
			HBoxContainer, _ := classdb.As[HBoxContainer.Instance](Container)
			HBoxContainer.AsCanvasItem().SetVisible(false)

		}

	}

	f.DisplaySellRequests(farmer_profile.SellRequests)
	f.AsCanvasItem().SetVisible(true)
}

func (f *FarmerProfile) DisplaySellRequests(requests []http.SellRequest) {
	for index, request := range requests {
		requestScene := UserFarmerRequestScene.Instantiate()
		requestSlot, _ := classdb.As[*UserFarmerRequest](requestScene)

		f.RequestsContainer.AsBoxContainer().AsNode().AddChild(requestScene)
		requestSlot.SlotData(request)

		if index%2 == 0 {
			// Dark shade: #00000076 (RGBA: 0, 0, 0, 0.46)
			requestSlot.Button.AsCanvasItem().SetModulate(Color.RGBA{0, 0, 0, 0.46})
		} else {
			// Fully transparent
			requestSlot.Button.AsCanvasItem().SetModulate(Color.RGBA{1, 1, 1, 0})
		}
	}
}
