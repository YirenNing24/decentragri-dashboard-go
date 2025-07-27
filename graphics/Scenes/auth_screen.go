package scenes

import (
	"decentragri-dashboard-go/graphics/http"
	"fmt"

	"graphics.gd/classdb/Button"
	"graphics.gd/classdb/Control"
	"graphics.gd/classdb/Label"
	"graphics.gd/classdb/LineEdit"
	"graphics.gd/classdb/PackedScene"
	"graphics.gd/classdb/Resource"

	"graphics.gd/classdb/SceneTree"
)

type AuthScreen struct {
	Control.Extension[AuthScreen] `gd:"ScreenAuth"`

	Username     LineEdit.Instance `gd:"ColorRect/VBoxContainer/VBoxContainer/Username"`
	Password     LineEdit.Instance `gd:"ColorRect/VBoxContainer/VBoxContainer/Password"`
	ErrorLabel   Label.Instance    `gd:"ColorRect/VBoxContainer/VBoxContainer/ErrorLabel"`
	SignInButton Button.Instance   `gd:"ColorRect/VBoxContainer/VBoxContainer/SignInButton"`
}

func (a *AuthScreen) Ready() {
	a.connectSignals()
}

func (a *AuthScreen) connectSignals() {
	a.Username.OnTextChanged(a.OnUserNameTextChanged)
	a.Password.OnTextChanged(a.OnPasswordTextChanged)
	a.SignInButton.AsBaseButton().OnPressed(a.OnSignInButtonPressed)
}

func (a *AuthScreen) OnUserNameTextChanged(text string) {
	if a.Username.Text() != "" {
		a.ErrorLabel.SetText("Username is required")
	} else {
		a.EmptyErrorLabel()
	}

	if len(a.Username.Text()) <= 6 {
		a.ErrorLabel.SetText("Username must be at least 6 characters long")
	} else {
		a.EmptyErrorLabel()
	}

}

func (a *AuthScreen) OnPasswordTextChanged(text string) {
	fmt.Println("Text changed to:", text)
}

func (a *AuthScreen) OnSignInButtonPressed() {
	if a.Username.Text() == "" {
		a.ErrorLabel.SetText("Username is required")
		return
	}

	if len(a.Username.Text()) <= 6 {
		a.ErrorLabel.SetText("Username must be at least 6 characters long")
		return
	}

	if a.Password.Text() == "" {
		a.ErrorLabel.SetText("Password is required")
		return
	}

	if len(a.Password.Text()) <= 6 {
		a.ErrorLabel.SetText("Password must be at least 6 characters long")
		return
	}

	loginResponse, statusCode, err := http.Login(a.Username.Text(), a.Password.Text())
	if err != nil {
		a.ErrorLabel.SetText("Login failed: " + err.Error())
		return
	}

	// Check if login was successful (status code 200)
	if statusCode != 200 {
		a.ErrorLabel.SetText("Invalid username or password")
		return
	}

	// Now you can access the response fields directly
	fmt.Printf("Login successful! Welcome %s\n", loginResponse.Username)

	// Only change scene if login was successful
	packedScene := Resource.Load[PackedScene.Instance]("res://Scenes/main_screen.tscn")
	sceneTree := SceneTree.Get(a.AsNode())
	sceneTree.ChangeSceneToPacked(packedScene)

}

func (a *AuthScreen) EmptyErrorLabel() {
	a.ErrorLabel.SetText("")
}
