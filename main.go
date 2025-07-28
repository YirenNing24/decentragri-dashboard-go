package main

import (


	scenes "decentragri-dashboard-go/graphics/Scenes"
	"graphics.gd/classdb"
	"graphics.gd/startup"
)

func main() {
	//SCENES
	classdb.Register[scenes.AuthScreen]()
	classdb.Register[scenes.MainScreen]()

	//WINDOWS
	classdb.Register[scenes.FarmerDashboard]()
	classdb.Register[scenes.SalesDashboard]()
	
	//INNER WINDOW
	classdb.Register[scenes.FarmerProfile]()

	//WINDOW COMPONENTS
	classdb.Register[scenes.UserFarmerRequest]()
	
	//SLOTS
	classdb.Register[scenes.ApprovedFarmPlot]()
	classdb.Register[scenes.UserFarmerDashboard]()
	
	//MODAL
	classdb.Register[scenes.SellRequestModal]()
	classdb.Register[scenes.ListFarmPlotModal]()

	
	startup.Scene()
}