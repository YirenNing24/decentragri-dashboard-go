package scenes

import (
	// "decentragri-dashboard-go/graphics/http"

	// "graphics.gd/classdb/Button"
	"graphics.gd/classdb"
	"graphics.gd/classdb/Button"
	"graphics.gd/classdb/Control"
	"graphics.gd/classdb/Label"
	"graphics.gd/classdb/Panel"
	"graphics.gd/classdb/SceneTree"

	http "decentragri-dashboard-go/graphics/http"
)

type UserFarmerRequest struct {
	Control.Extension[UserFarmerRequest] `gd:"FarmerRequestUser"`
	RequestType                          Label.Instance  `gd:"HBoxContainer/RequestType"`
	CreatedAt                            Label.Instance  `gd:"HBoxContainer/CreatedAt"`
	RequestStatus                        Label.Instance  `gd:"HBoxContainer/RequestStatus"`
	UpdatedAt                            Label.Instance  `gd:"HBoxContainer/UpdatedAt"`
	Button                               Button.Instance `gd:"Button"`
	ID                                   string
}

func (u *UserFarmerRequest) SlotData(request http.SellRequest) {
	u.RequestType.SetText("Sell Request")
	u.CreatedAt.SetText(FormatRequestTime(request.RequestedAt))
	u.RequestStatus.SetText(CapitalizeFirst(request.Status))

	if request.UpdatedAt == "" {
		u.UpdatedAt.SetText("N/A")
	} else {
		u.UpdatedAt.SetText(FormatRequestTime(request.UpdatedAt))
	}
	u.ID = request.ID
	u.Button.AsBaseButton().OnPressed(u.OnButtonPressed)
}

func (u *UserFarmerRequest) OnButtonPressed() {
	root := SceneTree.Get(u.AsNode())

	// Get the node by path
	ModalPanel := root.AsSceneTree().GetNodesInGroup("ModalPanel")
	for _, node := range ModalPanel {
		if node.Name() == "ModalPanel" {
			ModalPanel, _ := classdb.As[Panel.Instance](node)
			ModalPanel.AsCanvasItem().SetVisible(true)

			Modal := ModalPanel.AsNode().GetChild(0)
			SellRequestModalSlot, _ := classdb.As[*SellRequestModal](Modal)
			SellRequestModalSlot.AsCanvasItem().SetVisible(true)
			SellRequestModalSlot.DisplayRequest(u.ID)
		}
	}

}
