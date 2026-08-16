package constants

// UserRole defines the user role enum values shared with the frontend.
const (
	UserRolePlayer = "player"
	UserRoleStaff  = "staff"
	UserRoleAdmin  = "admin"
)

// UserRoles lists all valid user roles.
var UserRoles = []string{
	UserRolePlayer,
	UserRoleStaff,
	UserRoleAdmin,
}

// IsUserRole reports whether the given role is valid.
func IsUserRole(r string) bool {
	for _, v := range UserRoles {
		if v == r {
			return true
		}
	}
	return false
}

// UserRoleText returns the Chinese display text for a user role.
func UserRoleText(r string) string {
	switch r {
	case UserRolePlayer:
		return "玩家"
	case UserRoleStaff:
		return "店员"
	case UserRoleAdmin:
		return "管理员"
	default:
		return "未知"
	}
}
