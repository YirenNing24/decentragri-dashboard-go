package scenes

import (
	UserInfo "decentragri-dashboard-go/graphics/http"

	"graphics.gd/classdb"
	"graphics.gd/classdb/AnimatedSprite2D"
	"graphics.gd/classdb/Control"
	"graphics.gd/classdb/HBoxContainer"
	"graphics.gd/classdb/Label"
	"graphics.gd/classdb/Panel"
	"graphics.gd/classdb/SceneTree"
	"graphics.gd/classdb/TextureButton"
	"graphics.gd/classdb/TextureRect"
	"graphics.gd/classdb/VBoxContainer"
	"graphics.gd/variant/Color"
)


type MainScreen struct {
	Control.Extension[MainScreen] `gd:"ScreenMain"`
	Username 			          Label.Instance         `gd:"ColorRect/HBoxContainer/VBoxContainer/ColorRect/VBoxContainer/VBoxContainer/VBoxContainer/HBoxContainer2/VBoxContainer3/Panel/HBoxContainer/VBoxContainer3/HBoxContainer/VBoxContainer/Username"`
	ModalPanel 		          	  Panel.Instance         `gd:"ModalPanel"`
	Button 		                  TextureButton.Instance `gd:"ModalPanel/Button"`
	OuterWindowsContainer 	      HBoxContainer.Instance `gd:"ColorRect/HBoxContainer/WindowContainer/HBoxContainer/OuterWindowsContainer"`
	FarmerDashboardIcon			  TextureRect.Instance   `gd:"ColorRect/HBoxContainer/VBoxContainer/ColorRect/VBoxContainer/VBoxContainer/VBoxContainer/HBoxContainer/FarmerDashboard/HBoxContainer/Icon"`
	FarmerDashboardButtonName	  Label.Instance 		 `gd:"ColorRect/HBoxContainer/VBoxContainer/ColorRect/VBoxContainer/VBoxContainer/VBoxContainer/HBoxContainer/FarmerDashboard/HBoxContainer/ButtonName"`
	LoadingPanel				  Panel.Instance		 `gd:"LoadingPanel"`

}


func (m *MainScreen) Ready() {
	m.ConnectSignals()
	m.SetDisplay()
}


func (m *MainScreen) SetDisplay()  {
	m.Username.SetText(UserInfo.Username)

	// Default window upon opening the app is the Farmer 
	// Dashboard so the color of the label and the icon has to be the toggled green color
	m.FarmerDashboardIcon.AsCanvasItem().SetModulate(Color.Hex("74b200"))
	m.FarmerDashboardButtonName.AsCanvasItem().SetModulate(Color.Hex("74b200"))


}


func (m *MainScreen) ConnectSignals() {
    m.Button.AsBaseButton().OnPressed(m.HideModalPanel)
    root := SceneTree.Get(m.AsNode())
    innerWindows := root.AsSceneTree().GetNodesInGroup("SideMenuButtons")
    
    // First, collect all button names
    buttonNames := make(map[TextureButton.Instance]string)
    for _, button := range innerWindows {
        if btn, ok := classdb.As[TextureButton.Instance](button); ok {
            buttonNames[btn] = btn.AsNode().Name()
        }
    }
    // Then set up the click handlers
    for btn, name := range buttonNames {
        // Create a local copy of the name for the closure
        btnName := name
        btn.AsBaseButton().OnPressed(func() {
            m.SideMenuButtonPressed(btnName)
        })
    }
}


func (m *MainScreen) SideMenuButtonPressed(buttonName string) {
    for _, child := range m.OuterWindowsContainer.AsNode().GetChildren() {
        if container, ok := classdb.As[VBoxContainer.Instance](child); ok {
            container.AsCanvasItem().SetVisible(child.Name() == buttonName)
        }
    }

	m.ToggleSideMenuButtonColor(buttonName)
}


func (m *MainScreen) ToggleSideMenuButtonColor(buttonName string) {
	root := SceneTree.Get(m.AsNode())
    innerWindows := root.AsSceneTree().GetNodesInGroup("SideMenuButtons")

    for _, button := range innerWindows {
		//Turn green
		if button.Name() == buttonName {
			buttonIcon := button.AsNode().GetChild(0).GetChild(1)
			icon, _ := classdb.As[TextureRect.Instance](buttonIcon)
			icon.AsCanvasItem().SetModulate(Color.Hex("74b200"))

			buttonLabel := button.AsNode().GetChild(0).GetChild(2)
			label, _ := classdb.As[Label.Instance](buttonLabel)
			label.AsCanvasItem().SetModulate(Color.Hex("74b200"))
		} else {
			//Turn gray
			buttonIcon := button.AsNode().GetChild(0).GetChild(1)
			icon, _ := classdb.As[TextureRect.Instance](buttonIcon)
			icon.AsCanvasItem().SetModulate(Color.Hex("505055"))

			buttonLabel := button.AsNode().GetChild(0).GetChild(2)
			label, _ := classdb.As[Label.Instance](buttonLabel)
			label.AsCanvasItem().SetModulate(Color.Hex("505055"))
		}
	}
}
	
	
func (m *MainScreen) HideModalPanel() {
	m.ModalPanel.AsCanvasItem().SetVisible(false)
}


func (m *MainScreen) ShowLoadingPanel() {
	m.LoadingPanel.AsCanvasItem().SetVisible(true)
	node := m.LoadingPanel.AsNode().GetChild(0)
	AnimatedSprite, _ := classdb.As[AnimatedSprite2D.Instance](node)
	AnimatedSprite.Play()
}


func (m *MainScreen) HideLoadingPanel() {
	m.LoadingPanel.AsCanvasItem().SetVisible(false)
	node := m.LoadingPanel.AsNode().GetChild(0)
	AnimatedSprite, _ := classdb.As[AnimatedSprite2D.Instance](node)
	AnimatedSprite.Stop()
}



