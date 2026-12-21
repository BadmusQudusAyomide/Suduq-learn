package domain

func CanRole(role, action string) bool {
	switch action {
	case "invite", "remove_member", "change_role":
		return role == "owner"
	case "upload_shared_material":
		return role == "owner" || role == "editor"
	case "view_shared_material", "discussion", "group_session":
		return role == "owner" || role == "editor" || role == "member" || role == "viewer"
	default:
		return false
	}
}
