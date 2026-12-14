package auth

// Constants for the Roles
const (
	ADMIN = "admin"
	USER = "user"
)

// Access for the Roles
var RBAC = map[string][]string{
	"admin": []string{"read", "write"},
	"viewer": []string{"viewer"},
}

// This model keeps the data provided by the requesting entity
type Principal struct{
	ID			string
	Role 		string
	Permissions map[string]bool
}
