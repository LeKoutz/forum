package controllers

import (
	"forum/src/state"
)

func MarkAllNotificationsAsRead(data state.StateController) error {
	err := data.EditUser().MarkAllNotificationsAsRead()
	if err != nil {
		return err
	}
	for i := range data.GetUser().Notifications {
		data.EditUser().Notifications[i].Read = true
	}
	return nil
}
