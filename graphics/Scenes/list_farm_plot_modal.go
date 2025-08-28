package scenes

import (
	"decentragri-dashboard-go/graphics/http"
	"fmt"


	"graphics.gd/classdb/Button"
	"graphics.gd/classdb/Control"
	"graphics.gd/classdb/Label"
	"graphics.gd/classdb/LineEdit"
	"graphics.gd/variant/Callable"
)

type ListFarmPlotModal struct {
	Control.Extension[ListFarmPlotModal] `gd:"ModalListFarmPlot"`

	SubmitButton Button.Instance `gd:"Panel/HBoxContainer/VBoxContainer/VBoxContainer/UserContainer/SubmitButton"`

	TokenID     Label.Instance `gd:"Panel/HBoxContainer/VBoxContainer/VBoxContainer/UserContainer/HBoxContainer6/TokenID"`
	RequestedAt Label.Instance `gd:"Panel/HBoxContainer/VBoxContainer/VBoxContainer/UserContainer/HBoxContainer6/CreatedAt"`
	Location    Label.Instance `gd:"Panel/HBoxContainer/VBoxContainer/VBoxContainer/UserContainer/HBoxContainer12/Location"`
	CropType    Label.Instance `gd:"Panel/HBoxContainer/VBoxContainer/VBoxContainer/UserContainer/HBoxContainer12/CropType"`

	Description LineEdit.Instance `gd:"Panel/HBoxContainer/VBoxContainer/VBoxContainer/UserContainer/VBoxContainer7/Description"`
	Price       LineEdit.Instance `gd:"Panel/HBoxContainer/VBoxContainer/VBoxContainer/UserContainer/HBoxContainer5/VBoxContainer/Price"`
	Quantity    LineEdit.Instance `gd:"Panel/HBoxContainer/VBoxContainer/VBoxContainer/UserContainer/HBoxContainer5/VBoxContainer2/Quantity"`

	StartDate LineEdit.Instance `gd:"Panel/HBoxContainer/VBoxContainer/VBoxContainer/UserContainer/HBoxContainer5/VBoxContainer4/StartDate"`
	StartTime LineEdit.Instance `gd:"Panel/HBoxContainer/VBoxContainer/VBoxContainer/UserContainer/HBoxContainer5/VBoxContainer4/StartTime"`

	EndDate LineEdit.Instance `gd:"Panel/HBoxContainer/VBoxContainer/VBoxContainer/UserContainer/HBoxContainer5/VBoxContainer5/EndDate"`
	EndTime LineEdit.Instance `gd:"Panel/HBoxContainer/VBoxContainer/VBoxContainer/UserContainer/HBoxContainer5/VBoxContainer5/EndTime"`
}

func (l *ListFarmPlotModal) Ready() {
	l.ConnectSignals()
}

// validateQuantity checks if the input string is a valid integer number


// OnQuantityChanged validates the Quantity field and disables SubmitButton if invalid
func (l *ListFarmPlotModal) OnQuantityChanged() {
	if !validateQuantity(l.Quantity.Text()) {
		println("[ERROR] Quantity must be a number")
		l.SubmitButton.AsBaseButton().SetDisabled(true)
		return
	}
	// Optionally, re-enable if other validations pass
	l.OnDateTimeChanged()
}

func (l *ListFarmPlotModal) SetDisplay(tokenID string) {
	go func() {
		farmPlot, err := http.GetFarmPLotSingle(tokenID)
		if err != nil {
			println("[ERROR] Failed to get farm plot:", err.Error())
			return
		}
		Callable.Defer(Callable.New(func() {
			l.TokenID.SetText(farmPlot.Metadata.ID)
			l.RequestedAt.SetText(http.MapAttributes(farmPlot.Metadata.Attributes).CreatedAt)
			l.Location.SetText(http.MapAttributes(farmPlot.Metadata.Attributes).Location)
			l.CropType.SetText(http.MapAttributes(farmPlot.Metadata.Attributes).CropType)
			l.Description.SetText(http.MapAttributes(farmPlot.Metadata.Attributes).Description)
			l.Price.SetText(http.MapAttributes(farmPlot.Metadata.Attributes).Price)
		}))
	}()
}

func (l *ListFarmPlotModal) ConnectSignals() {
	l.SubmitButton.AsBaseButton().OnPressed(l.OnButtonPressed)
	// Connect all date and time fields to the validation
	handleDateTimeChange := func(_ string) { l.OnDateTimeChanged() }
	l.StartDate.OnTextChanged(handleDateTimeChange)
	l.StartTime.OnTextChanged(handleDateTimeChange)
	l.EndDate.OnTextChanged(handleDateTimeChange)
	l.EndTime.OnTextChanged(handleDateTimeChange)

	// Connect Quantity field to validation
	l.Quantity.OnTextChanged(func(_ string) { l.OnQuantityChanged() })
}

func (l *ListFarmPlotModal) OnButtonPressed() {
	// Get the date and time values
	startDate := l.StartDate.Text()
	startTime := l.StartTime.Text()
	endDate := l.EndDate.Text()
	endTime := l.EndTime.Text()

	// Convert to timestamps (in milliseconds)
	startUnix, err := combineDateTimeToUnix(startDate, startTime)
	if err != nil {
		println("[ERROR] Invalid start date/time:", err.Error())
		return
	}

	endUnix, err := combineDateTimeToUnix(endDate, endTime)
	if err != nil {
		println("[ERROR] Invalid end date/time:", err.Error())
		return
	}

	// Validate that end time is after start time
	if startUnix >= endUnix {
		println("[ERROR] End time must be after start time")
		return
	}

	// Format for display
	displayStart, err := formatDateTime(startDate, startTime)
	if err != nil {
		println("[WARN] Couldn't format start time for display:", err.Error())
		displayStart = fmt.Sprintf("%s %s", startDate, startTime)
	}

	displayEnd, err := formatDateTime(endDate, endTime)
	if err != nil {
		println("[WARN] Couldn't format end time for display:", err.Error())
		displayEnd = fmt.Sprintf("%s %s", endDate, endTime)
	}

	// Create the listing request
	listing := http.DirectListingRequest{
		TokenID:           l.TokenID.Text(),
		PricePerToken:     l.Price.Text(),
		IsReservedListing: false,
		Quantity:          l.Quantity.Text(),
		StartTimestamp:    startUnix,
		EndTimestamp:      endUnix,
	}

	// Log the details for debugging
	println("Creating listing with the following details:")
	println("Token ID:", listing.TokenID)
	println("Price:", listing.PricePerToken)
	println("Start Time:", displayStart, "(", startUnix, ")")
	println("Quantity:", listing.Quantity)
	println("End Time:", displayEnd, "(", endUnix, ")")

	err = http.CreateDirectListing(listing)
	if err != nil {
		println("[ERROR] Failed to create listing:", err.Error())
		return
	}

	// Only show success message if we get here without errors
	println("[SUCCESS] Listing created successfully!")
}

func (l *ListFarmPlotModal) OnDateTimeChanged() {
	// Validate start date and time
	if err := validateDateTime(l.StartDate.Text(), l.StartTime.Text()); err != nil {
		println("[ERROR] Start date/time:", err.Error())
		l.SubmitButton.AsBaseButton().SetDisabled(true)
		return
	}

	// Validate end date and time
	if err := validateDateTime(l.EndDate.Text(), l.EndTime.Text()); err != nil {
		println("[ERROR] End date/time:", err.Error())
		l.SubmitButton.AsBaseButton().SetDisabled(true)
		return
	}

	// Convert to timestamps for comparison
	startUnix, err := combineDateTimeToUnix(l.StartDate.Text(), l.StartTime.Text())
	if err != nil {
		l.SubmitButton.AsBaseButton().SetDisabled(true)
		return
	}

	endUnix, err := combineDateTimeToUnix(l.EndDate.Text(), l.EndTime.Text())
	if err != nil {
		l.SubmitButton.AsBaseButton().SetDisabled(true)
		return
	}

	// Ensure end time is after start time
	if startUnix >= endUnix {
		println("[ERROR] End time must be after start time")
		l.SubmitButton.AsBaseButton().SetDisabled(true)
		return
	}

	l.SubmitButton.AsBaseButton().SetDisabled(false)
}
