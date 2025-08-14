package scenes

import (
	"decentragri-dashboard-go/graphics/http"
	"strconv"

	"graphics.gd/classdb"
	"graphics.gd/classdb/Label"
	"graphics.gd/classdb/PackedScene"
	"graphics.gd/classdb/Resource"
	"graphics.gd/classdb/VBoxContainer"
	"graphics.gd/variant/Callable"
)

// SalesDashboard represents the sales dashboard scene.
type SalesDashboard struct {
	VBoxContainer.Extension[SalesDashboard] `gd:"DashboardSales"`
	ApprovedFarmsPlotContainer              VBoxContainer.Instance `gd:"SmoothScrollContainer/VBoxContainer/HBoxContainer4/Panel/HBoxContainer/VBoxContainer/VBoxContainer/SmoothScrollContainer/FarmPlotsContainer"`
	FarmPlotCount                           Label.Instance         `gd:"SmoothScrollContainer/VBoxContainer/HBoxContainer/Panel/HBoxContainer/VBoxContainer/HBoxContainer/VBoxContainer/FarmPlotCount"`
}

var ApprovedFarmPlotScene PackedScene.Instance = Resource.Load[PackedScene.Instance]("res://Scenes/approved_farm_plot.tscn")

func (s *SalesDashboard) Ready() {
	s.ConnectSignals()

}

func (s *SalesDashboard) ConnectSignals() {
	s.AsCanvasItem().OnVisibilityChanged(s.OnVisibilityChanged)
}

func (s *SalesDashboard) OnVisibilityChanged() {
	if s.AsCanvasItem().Visible() {
		go s.populateApprovedFarmPlotContainer()
	} else {
		children := s.ApprovedFarmsPlotContainer.AsNode().GetChildren()
		for _, child := range children {
			child.AsNode().QueueFree()
		}
	}
}

func GetFarmPlotNFTs() ([]http.FarmPlotNFT, error) {
	farmPlotNFTs, err := http.GetFarmPlotNFTs()
	if err != nil {
		print("Error fetching farm plot NFTs:", err)
		return nil, err
	}
	return farmPlotNFTs, nil
}

func (s *SalesDashboard) populateApprovedFarmPlotContainer() {
	farmPlotNFTs, err := GetFarmPlotNFTs()
	if err != nil {
		print("Error fetching farm plot NFTs:", err)
		return
	}

	for _, nft := range farmPlotNFTs {

		node := ApprovedFarmPlotScene.Instantiate()
		approvedFarmPlot, _ := classdb.As[*ApprovedFarmPlot](node)
		Callable.Defer(Callable.New(func() {
			s.FarmPlotCount.SetText(strconv.Itoa(len(farmPlotNFTs)))
			s.ApprovedFarmsPlotContainer.AsBoxContainer().AsNode().AddChild(node)
			approvedFarmPlot.SlotData(nft)
		}))
	}
}
