package security

type Role string

const (
	RoleUser       Role = "ROLE_USER"
	RoleCatalog    Role = "ROLE_CATALOG"
	RoleBRE        Role = "ROLE_BRE"
	RoleProfStudio Role = "ROLE_PROFSTUDIO"
	RoleRegStudio  Role = "ROLE_REGSTUDIO"
	RoleAdmin      Role = "ROLE_ADM"
	RoleProf       Role = "ROLE_PROF"
	RoleRuleStudio Role = "ROLE_RULESTUDIO"
	RoleSmartTrack Role = "ROLE_SMART_TRACK"
	RoleService    Role = "ROLE_SERVICE"
)

func AllRoles() []Role {
	return []Role{
		RoleAdmin,
		RoleBRE,
		RoleCatalog,
		RoleProf,
		RoleProfStudio,
		RoleRegStudio,
		RoleRuleStudio,
		RoleSmartTrack,
		RoleUser,
		RoleService,
	}
}
