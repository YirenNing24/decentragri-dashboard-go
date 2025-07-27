package scenes

import (
	"strconv"

	"graphics.gd/classdb"
	"graphics.gd/classdb/Label"
	"graphics.gd/classdb/PackedScene"
	"graphics.gd/classdb/Resource"
	"graphics.gd/classdb/VBoxContainer"
	"graphics.gd/variant/Color"

	"decentragri-dashboard-go/graphics/http"
)


 var UserFarmerDashboardScene PackedScene.Instance = Resource.Load[PackedScene.Instance]("res://Scenes/user_farmer_dashboard.tscn")


type FarmerDashboard struct {
	VBoxContainer.Extension[FarmerDashboard] `gd:"DashboardFarmer"`
	FarmerCount Label.Instance `gd:"SmoothScrollContainer/VBoxContainer/HBoxContainer/Panel/HBoxContainer/VBoxContainer/HBoxContainer/VBoxContainer/FarmerCount"`
	UserContainer VBoxContainer.Instance `gd:"SmoothScrollContainer/VBoxContainer/HBoxContainer3/Panel/HBoxContainer/VBoxContainer/VBoxContainer/SmoothScrollContainer/UserContainer"`
}


func (f *FarmerDashboard) Ready() {
	f.GetFarmers()
}


func (f *FarmerDashboard) GetFarmers() {
    farmers, _ := http.GetFarmers()
    f.FarmerCount.SetText(strconv.Itoa(len(farmers)))

    for index, farmer := range farmers {
        // 1. Instantiate the scene
        farmerSlot := UserFarmerDashboardScene.Instantiate()

        slot, _ := classdb.As[*UserFarmerDashboard](farmerSlot)
        
        // Alternate between transparent and dark shade


        f.UserContainer.AsBoxContainer().AsNode().AddChild(farmerSlot)
        slot.SlotData(farmer)
		if index%2 == 1 {
            // Dark shade: #00000076 (RGBA: 0, 0, 0, 0.46)
            slot.Button.AsCanvasItem().SetModulate(Color.RGBA{0, 0, 0, 0.46})
        } else {
            // Fully transparent
            slot.Button.AsCanvasItem().SetModulate(Color.RGBA{1, 1, 1, 0})
        }
    }
}

