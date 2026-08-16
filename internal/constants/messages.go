package constants

// Messages centralizes user-facing prompts, backend responses and log wording
// so that a wording change may affect frontend hints, API responses and logs.
const (
	MsgOK                 = "ok"
	MsgInvalidRequest     = "请求参数不合法"
	MsgValidationFailed   = "参数校验失败"
	MsgUnauthorized       = "未登录或登录已过期"
	MsgForbidden          = "没有操作权限"
	MsgNotFound           = "资源不存在"
	MsgConflict           = "资源状态冲突"
	MsgRateLimited        = "请求过于频繁，请稍后再试"
	MsgInternalError      = "服务器内部错误"
	MsgPhoneAlreadyUsed   = "该手机号已被注册"
	MsgPhoneOrPassword    = "手机号或密码错误"
	MsgRechargeAmount     = "充值金额必须大于0"
	MsgInsufficientBalance = "余额不足"
	MsgSessionFull        = "该组局人数已满"
	MsgSessionNotRecruiting = "该组局当前不可报名"
	MsgAlreadyJoined      = "您已加入该组局"
	MsgNotJoined          = "您尚未加入该组局"
	MsgCannotCancel       = "该组局当前状态不可取消"
	MsgBookingSlotTaken   = "该时段包厢已被预约"
	MsgEventSignupClosed  = "报名已截止或人数已满"
	MsgAlreadySignedUp    = "您已报名该活动"
	MsgEventNotOpen       = "活动不可报名"
	MsgGameCategoryInvalid = "桌游类型不合法"
	MsgSessionStatusInvalid = "组局状态不合法"
	MsgRoleInvalid        = "用户角色不合法"
)
