package gui

import (
	wruntime "github.com/wailsapp/wails/v2/pkg/runtime"
)

// Confirm asks the owner a yes/no question in a native dialog and reports
// whether they chose yes. The web view's own confirm() shows nothing in
// the app and answers no, so a button guarded by it does nothing. The
// default and the Escape key are Cancel.
func (a *App) Confirm(message, yes string) (bool, error) {
	got, err := wruntime.MessageDialog(a.ctx, wruntime.MessageDialogOptions{
		Type:          wruntime.QuestionDialog,
		Title:         "Musubi",
		Message:       message,
		Buttons:       []string{yes, "Cancel"},
		DefaultButton: "Cancel",
		CancelButton:  "Cancel",
	})
	if err != nil {
		return false, err
	}
	return got == yes, nil
}
