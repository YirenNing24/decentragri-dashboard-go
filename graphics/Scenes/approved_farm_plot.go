package scenes

import (
	"decentragri-dashboard-go/graphics/http"

	"graphics.gd/classdb/Button"
	"graphics.gd/classdb/Control"
	"graphics.gd/classdb/Label"

)


type ApprovedFarmPlot struct {
	Control.Extension[ApprovedFarmPlot] `gd:"FarmPlotApproved"`
	Username Label.Instance `gd:"HBoxContainer/Username"`
	CropType Label.Instance `gd:"HBoxContainer/CropType"`
	Location Label.Instance `gd:"HBoxContainer/Location"`
	Price Label.Instance `gd:"HBoxContainer/Price"`
	ListedStatus Label.Instance `gd:"HBoxContainer/ListedStatus"`
	Button Button.Instance `gd:"Button"`
}




func (a *ApprovedFarmPlot) SlotData(data http.FarmPlotNFT) {
	a.Username.SetText(http.MapAttributes(data.Metadata.Attributes).Owner)
	a.CropType.SetText(http.MapAttributes(data.Metadata.Attributes).CropType)
	a.Location.SetText(http.MapAttributes(data.Metadata.Attributes).Location)
	a.Price.SetText(http.MapAttributes(data.Metadata.Attributes).Price)
	a.Button.AsBaseButton().OnPressed(func() {
	})

	
}
