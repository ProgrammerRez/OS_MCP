package auth

// Constants for the Roles
const (
	ADMIN = "admin"
	USER = "user"
)

// Access for the Roles
var rbac_map = map[string][]string{
	"admin": []string{"read", "write"},
	"viewer": []string{"viewer"},
}

// 