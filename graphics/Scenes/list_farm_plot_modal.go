package scenes

import (
	"decentragri-dashboard-go/graphics/http"



	"graphics.gd/classdb/Button"
	"graphics.gd/classdb/Control"
	"graphics.gd/classdb/Label"
	"graphics.gd/classdb/LineEdit"
)

type ListFarmPlotModal struct {
	Control.Extension[ListFarmPlotModal] `gd:"ModalListFarmPlot"`

	SubmitButton Button.Instance     `gd:"Panel/HBoxContainer/VBoxContainer/VBoxContainer/UserContainer/SubmitButton"`
	TokenID      Label.Instance      `gd:"Panel/HBoxContainer/VBoxContainer/VBoxContainer/UserContainer/HBoxContainer6/TokenID"`
	Price        LineEdit.Instance   `gd:"Panel/HBoxContainer/VBoxContainer/VBoxContainer/UserContainer/HBoxContainer5/VBoxContainer/Price"`
	StartTime    LineEdit.Instance   `gd:"Panel/HBoxContainer/VBoxContainer/VBoxContainer/UserContainer/HBoxContainer5/VBoxContainer4/StartTime"`
	EndTime      LineEdit.Instance   `gd:"Panel/HBoxContainer/VBoxContainer/VBoxContainer/UserContainer/HBoxContainer5/VBoxContainer5/EndTime"`


}


func (l *ListFarmPlotModal) Ready() {
	l.ConnectSignals()
}





func (l *ListFarmPlotModal) SetDisplay(data http.FarmPlotNFT) {
	l.TokenID.SetText(data.Metadata.ID)
}



func (l *ListFarmPlotModal) ConnectSignals() {
	l.SubmitButton.AsBaseButton().OnPressed(l.OnButtonPressed)
	l.StartTime.OnTextChanged(func(_ string) { l.OnDateTimeChanged() })
	l.EndTime.OnTextChanged(func(_ string) { l.OnDateTimeChanged() })
}


func (l *ListFarmPlotModal) OnButtonPressed() {
	startUnix, err := parseDateTimeToUnix(l.StartTime.Text())
	if err != nil {
		println("[ERROR] Invalid start time:", err.Error())
		return
	}

	endUnix, err := parseDateTimeToUnix(l.EndTime.Text())
	if err != nil {
		println("[ERROR] Invalid end time:", err.Error())
		return
	}

	if startUnix >= endUnix {
		println("[ERROR] Start time must be before end time.")
	}


	var listing http.DirectListingRequest
	listing.TokenID = l.TokenID.Text()
	listing.PricePerToken = l.Price.Text()
	listing.IsReservedListing = false
	listing.Quantity = "1"
	listing.StartTimestamp = startUnix
	listing.EndTimestamp = endUnix




	// err = http.CreateDirectListing(listing)

	// if err != nil {
	// 	println("[ERROR] Failed to create listing:", err.Error())
	// 	return
	// }

	println("[SUCCESS] Listing created!")
}


func (l *ListFarmPlotModal) OnDateTimeChanged() {
	if err := validateDateTime(l.StartTime.Text()); err != nil {
		println("[ERROR] Start time:", err.Error())
		l.SubmitButton.AsBaseButton().SetDisabled(true)
		return
	}
	if err := validateDateTime(l.EndTime.Text()); err != nil {
		println("[ERROR] End time:", err.Error())
		l.SubmitButton.AsBaseButton().SetDisabled(true)
		return
	}
	println("[INFO] Valid start and end datetime formats.")
	l.SubmitButton.AsBaseButton().SetDisabled(false)
}
