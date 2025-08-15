package scenes

import (
	"decentragri-dashboard-go/graphics/http"

	"graphics.gd/classdb"
	"graphics.gd/classdb/Button"
	"graphics.gd/classdb/Control"
	"graphics.gd/classdb/Label"
	"graphics.gd/classdb/Panel"
	"graphics.gd/classdb/SceneTree"
)


type ApprovedFarmPlot struct {
	Control.Extension[ApprovedFarmPlot] `gd:"FarmPlotApproved"`
	Username 			Label.Instance 		`gd:"HBoxContainer/Username"`
	CropType 			Label.Instance 		`gd:"HBoxContainer/CropType"`
	Location 			Label.Instance 		`gd:"HBoxContainer/Location"`
	Price 				Label.Instance 		`gd:"HBoxContainer/Price"`
	RequestedAt 		Label.Instance 		`gd:"HBoxContainer/RequestedAt"`
	TokenID 			Label.Instance 		`gd:"HBoxContainer/TokenID"`
	Supply 				Label.Instance		`gd:"HBoxContainer/Supply"`	
	ListedStatus 		Label.Instance 		`gd:"HBoxContainer/ListedStatus"`
	Button 				Button.Instance 	`gd:"Button"`
}


func (a *ApprovedFarmPlot) SlotData(data http.FarmPlotNFT) {
	a.Username.SetText(http.MapAttributes(data.Metadata.Attributes).Owner)
	a.CropType.SetText(http.MapAttributes(data.Metadata.Attributes).CropType)
	a.Location.SetText(http.MapAttributes(data.Metadata.Attributes).Location)
	a.Price.SetText(http.MapAttributes(data.Metadata.Attributes).Price)
	a.RequestedAt.SetText(http.MapAttributes(data.Metadata.Attributes).CreatedAt)
	a.Supply.SetText(data.Supply)
	a.TokenID.SetText(data.Metadata.ID)
	a.Button.AsBaseButton().OnPressed(func() {
		a.OnButtonPressed(data)
	})
}


func (a *ApprovedFarmPlot) OnButtonPressed(data http.FarmPlotNFT) {

	root := SceneTree.Get(a.AsNode())

	// Get the node by path
	ModalPanel := root.AsSceneTree().GetNodesInGroup("ModalPanel")
	for _, node := range ModalPanel {
		if node.Name() == "ModalPanel" {
			ModalPanel, _ := classdb.As[Panel.Instance](node)
			ModalPanel.AsCanvasItem().SetVisible(true)
			Modal := ModalPanel.AsNode().GetChild(1)
			ListFarmPlotModalSlot, _ := classdb.As[*ListFarmPlotModal](Modal)
			ListFarmPlotModalSlot.AsCanvasItem().SetVisible(true)
			ListFarmPlotModalSlot.SetDisplay(a.TokenID.Text() )
		}
	}
}
