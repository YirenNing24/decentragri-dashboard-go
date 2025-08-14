package scenes

import (
	"decentragri-dashboard-go/graphics/http"
	"strings"

	"graphics.gd/classdb/Button"
	"graphics.gd/classdb/Control"
	"graphics.gd/classdb/Label"
	"graphics.gd/classdb/LineEdit"
)

type SellRequestModal struct {
	Control.Extension[SellRequestModal] `gd:"ModalSellRequest"`
	RequestType                         Label.Instance `gd:"Panel/HBoxContainer/VBoxContainer/VBoxContainer/UserContainer/HBoxContainer6/RequestType"`
	RequestedAt                         Label.Instance `gd:"Panel/HBoxContainer/VBoxContainer/VBoxContainer/UserContainer/HBoxContainer6/CreatedAt"`
	Status                              Label.Instance `gd:"Panel/HBoxContainer/VBoxContainer/VBoxContainer/UserContainer/HBoxContainer6/RequestStatus"`
	UpdatedAt                           Label.Instance `gd:"Panel/HBoxContainer/VBoxContainer/VBoxContainer/UserContainer/HBoxContainer6/UpdatedAt"`
	Location                            Label.Instance `gd:"Panel/HBoxContainer/VBoxContainer/VBoxContainer/UserContainer/HBoxContainer2/Location"`
	ApprovedBy                          Label.Instance `gd:"Panel/HBoxContainer/VBoxContainer/VBoxContainer/UserContainer/HBoxContainer2/ApprovedBy"`
	ApprovedAt                          Label.Instance `gd:"Panel/HBoxContainer/VBoxContainer/VBoxContainer/UserContainer/HBoxContainer2/ApprovedAt"`
	RequestID                           Label.Instance `gd:"Panel/HBoxContainer/VBoxContainer/VBoxContainer/UserContainer/HBoxContainer2/RequestID"`
	FarmPlotPrice                       Label.Instance `gd:"Panel/HBoxContainer/VBoxContainer/VBoxContainer/UserContainer/HBoxContainer2/Price"`

	Note         						LineEdit.Instance `gd:"Panel/HBoxContainer/VBoxContainer/VBoxContainer/UserContainer/HBoxContainer10/VBoxContainer3/Note"`
	SetPrice     						LineEdit.Instance `gd:"Panel/HBoxContainer/VBoxContainer/VBoxContainer/UserContainer/HBoxContainer5/VBoxContainer/Price"`
	SubmitButton 						Button.Instance   `gd:"Panel/HBoxContainer/VBoxContainer/VBoxContainer/UserContainer/SubmitButton"`
	Supply 		 						LineEdit.Instance `gd:"Panel/HBoxContainer/VBoxContainer/VBoxContainer/UserContainer/HBoxContainer5/VBoxContainer4/Supply"`
}

func (s *SellRequestModal) DisplayRequest(id string) {
	request, err := http.GetSellRequest(id)
	if err != nil {
		println("Error getting sell request:", err)
		return
	}

	s.RequestType.SetText("Sell Request")
	s.RequestedAt.SetText(FormatRequestTime(request.Request.RequestedAt))
	s.Status.SetText(CapitalizeFirst(request.Request.Status))
	s.Location.SetText(request.FarmPlot.Location)

	s.FarmPlotPrice.SetText(request.Request.Price)
	s.SetPrice.SetText(request.Request.Price)

	s.ApprovedBy.SetText(request.Request.ApprovedBy)
	s.UpdatedAt.SetText(FormatTime(request.FarmPlot.UpdatedAt))
	s.ApprovedAt.SetText(FormatRequestTime(request.Request.ApprovedAt))
	s.RequestID.SetText(request.Request.ID)
	s.SubmitButton.AsBaseButton().OnPressed(s.SubmitRequest)
	s.AsCanvasItem().SetVisible(true)
}

func (s *SellRequestModal) SubmitRequest() {
	if strings.TrimSpace(s.RequestID.Text()) == "" {
		// Show error or return early
		return
	}
	if strings.TrimSpace(s.Note.Text()) == "" {
		return
	}
	if strings.TrimSpace(s.SetPrice.Text()) == "" {
		return
	}

	http.ApproveSellRequest(http.SellRequestDetail{
		ID:    s.RequestID.Text(),
		Note:  s.Note.Text(),
		Price: s.SetPrice.Text(),
		Supply: s.Supply.Text(),
	})
}
