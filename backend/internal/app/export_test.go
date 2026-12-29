package app

func (ac *AuthController) HasRealtimeDisconnect() bool {
	return ac.disconnect != nil
}
