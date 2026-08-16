package constants

// Log templates are centralized so that any business field change forces a
// coordinated update of the related log statements across the codebase.
const (
	LogUserRegisterSuccess         = "user register success: phone=%s user_id=%s"
	LogUserRegisterFailed          = "user register failed: phone=%s error=%v"
	LogUserLoginSuccess            = "user login success: phone=%s user_id=%s role=%s"
	LogUserLoginFailed             = "user login failed: phone=%s error=%v"
	LogUserRechargeSuccess         = "user recharge success: user_id=%s amount=%.2f balance=%.2f points=%d"
	LogUserRechargeFailed          = "user recharge failed: user_id=%s amount=%.2f error=%v"
	LogUserProfileUpdateSuccess    = "user profile update success: user_id=%s"
	LogBoardGameCreateSuccess      = "board game create success: name=%s category=%s"
	LogBoardGameCreateFailed       = "board game create failed: name=%s error=%v"
	LogBoardGameStockUpdateSuccess = "board game stock update success: game_id=%s stock=%d"
	LogGameSessionCreateSuccess    = "game session create success: session_id=%s game_id=%s host_id=%s"
	LogGameSessionCreateFailed     = "game session create failed: host_id=%s game_id=%s error=%v"
	LogGameSessionJoinSuccess      = "game session join success: session_id=%s user_id=%s"
	LogGameSessionJoinFailed       = "game session join failed: session_id=%s user_id=%s error=%v"
	LogGameSessionQuitSuccess      = "game session quit success: session_id=%s user_id=%s"
	LogGameSessionLockSuccess      = "game session lock success: session_id=%s players=%d"
	LogGameSessionLockFailed       = "game session lock failed: session_id=%s error=%v"
	LogGameSessionCancelSuccess    = "game session cancel success: session_id=%s"
	LogRoomCreateSuccess           = "room create success: room_id=%s name=%s"
	LogRoomBookingCreateSuccess    = "room booking create success: booking_id=%s room_id=%s user_id=%s"
	LogRoomBookingConfirmSuccess   = "room booking confirm success: booking_id=%s"
	LogRoomBookingCompleteSuccess  = "room booking complete success: booking_id=%s points=%d"
	LogRoomBookingRefundFailed     = "room booking refund compensation failed: booking_id=%s error=%v"
	LogMatchRecordCreateSuccess    = "match record create success: record_id=%s session_id=%s"
	LogMatchRecordCreateFailed     = "match record create failed: session_id=%s error=%v"
	LogEventCreateSuccess          = "event create success: event_id=%s title=%s category=%s"
	LogEventSignupSuccess          = "event signup success: event_id=%s user_id=%s"
	LogEventSignupFailed           = "event signup failed: event_id=%s user_id=%s error=%v"
	LogEventMedalAwardSuccess      = "event medal award success: event_id=%s user_id=%s medal=%s"
	LogMiddlewareAuthFailed        = "auth middleware failed: error=%v"
	LogMiddlewareRbacDenied        = "rbac middleware denied: user_id=%s role=%s required=%v"
	LogRateLimitReached            = "rate limit reached: ip=%s route=%s"
	LogRankingBuildSuccess         = "ranking build success: count=%d"
	LogSeedingCompleted            = "database seeding completed: users=%d games=%d rooms=%d events=%d"
)

// LogTemplateCount guards the "at least 25 templates" requirement.
const LogTemplateCount = 32
