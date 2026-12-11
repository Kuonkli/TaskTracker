package router

type AccessLevel int

const (
	AccessPublic AccessLevel = iota + 1
	AccessAuthenticated
)

type ProjectRole int

const (
	RoleNone ProjectRole = iota
	RoleMember
	RoleAdmin
	RoleOwner
)

type Policy struct {
	Access      AccessLevel
	ProjectRole ProjectRole
}

type RouteKey struct {
	Method string
	Path   string
}

func authenticated(role ProjectRole) Policy {
	return Policy{
		Access:      AccessAuthenticated,
		ProjectRole: role,
	}
}

func public() Policy {
	return Policy{
		Access:      AccessPublic,
		ProjectRole: RoleNone,
	}
}

// routePolicies — единственный реестр требований доступа к маршрутам.
// Ключ состоит из HTTP-метода и Gin route pattern.
var routePolicies = map[RouteKey]Policy{
	// Public routes
	{Method: "GET", Path: "/health"}:        public(),
	{Method: "HEAD", Path: "/health"}:       public(),
	{Method: "POST", Path: "/api/register"}: public(),
	{Method: "POST", Path: "/api/login"}:    public(),

	// User routes
	{Method: "GET", Path: "/api/users/search"}:  authenticated(RoleNone),
	{Method: "GET", Path: "/api/user/profile"}:  authenticated(RoleNone),
	{Method: "PUT", Path: "/api/user/profile"}:  authenticated(RoleNone),
	{Method: "GET", Path: "/api/user/tasks"}:    authenticated(RoleNone),
	{Method: "GET", Path: "/api/user/projects"}: authenticated(RoleNone),
	{Method: "POST", Path: "/api/logout"}:       authenticated(RoleNone),

	// Project creation
	{Method: "POST", Path: "/api/projects"}:         authenticated(RoleNone),
	{Method: "POST", Path: "/api/projects/default"}: authenticated(RoleNone),

	// Project CRUD
	{Method: "GET", Path: "/api/projects/:project_id"}:    authenticated(RoleMember),
	{Method: "PUT", Path: "/api/projects/:project_id"}:    authenticated(RoleAdmin),
	{Method: "DELETE", Path: "/api/projects/:project_id"}: authenticated(RoleOwner),

	{Method: "GET", Path: "/api/projects/:project_id/board"}:               authenticated(RoleMember),
	{Method: "POST", Path: "/api/projects/:project_id/leave"}:              authenticated(RoleMember),
	{Method: "POST", Path: "/api/projects/:project_id/transfer-ownership"}: authenticated(RoleOwner),
	{Method: "GET", Path: "/api/projects/:project_id/activities"}:          authenticated(RoleMember),

	// Members
	{Method: "GET", Path: "/api/projects/:project_id/profile"}: authenticated(RoleMember),

	{Method: "GET", Path: "/api/projects/:project_id/members"}:  authenticated(RoleMember),
	{Method: "POST", Path: "/api/projects/:project_id/members"}: authenticated(RoleAdmin),

	{Method: "GET", Path: "/api/projects/:project_id/members/:user_id"}:    authenticated(RoleMember),
	{Method: "PUT", Path: "/api/projects/:project_id/members/:user_id"}:    authenticated(RoleOwner),
	{Method: "DELETE", Path: "/api/projects/:project_id/members/:user_id"}: authenticated(RoleAdmin),

	{Method: "GET", Path: "/api/projects/:project_id/members/:user_id/activities"}: authenticated(RoleMember),

	// Statuses
	{Method: "GET", Path: "/api/projects/:project_id/statuses"}:               authenticated(RoleMember),
	{Method: "POST", Path: "/api/projects/:project_id/statuses"}:              authenticated(RoleAdmin),
	{Method: "GET", Path: "/api/projects/:project_id/statuses/:status_id"}:    authenticated(RoleMember),
	{Method: "PUT", Path: "/api/projects/:project_id/statuses/:status_id"}:    authenticated(RoleAdmin),
	{Method: "DELETE", Path: "/api/projects/:project_id/statuses/:status_id"}: authenticated(RoleAdmin),

	// Tags
	{Method: "GET", Path: "/api/projects/:project_id/tags"}:            authenticated(RoleMember),
	{Method: "POST", Path: "/api/projects/:project_id/tags"}:           authenticated(RoleAdmin),
	{Method: "GET", Path: "/api/projects/:project_id/tags/:tag_id"}:    authenticated(RoleMember),
	{Method: "DELETE", Path: "/api/projects/:project_id/tags/:tag_id"}: authenticated(RoleAdmin),

	// Tasks
	{Method: "GET", Path: "/api/projects/:project_id/tasks"}:             authenticated(RoleMember),
	{Method: "POST", Path: "/api/projects/:project_id/tasks"}:            authenticated(RoleMember),
	{Method: "GET", Path: "/api/projects/:project_id/tasks/:task_id"}:    authenticated(RoleMember),
	{Method: "PUT", Path: "/api/projects/:project_id/tasks/:task_id"}:    authenticated(RoleMember),
	{Method: "DELETE", Path: "/api/projects/:project_id/tasks/:task_id"}: authenticated(RoleMember),

	// Task tags
	{Method: "POST", Path: "/api/projects/:project_id/tasks/:task_id/tags"}:   authenticated(RoleMember),
	{Method: "DELETE", Path: "/api/projects/:project_id/tasks/:task_id/tags"}: authenticated(RoleMember),

	// Task activities, comments and changes
	{Method: "GET", Path: "/api/projects/:project_id/tasks/:task_id/activities"}: authenticated(RoleMember),
	{Method: "GET", Path: "/api/projects/:project_id/tasks/:task_id/comments"}:   authenticated(RoleMember),
	{Method: "GET", Path: "/api/projects/:project_id/tasks/:task_id/changes"}:    authenticated(RoleMember),

	{Method: "POST", Path: "/api/projects/:project_id/tasks/:task_id/comments"}:               authenticated(RoleMember),
	{Method: "PUT", Path: "/api/projects/:project_id/tasks/:task_id/comments/:comment_id"}:    authenticated(RoleMember),
	{Method: "DELETE", Path: "/api/projects/:project_id/tasks/:task_id/comments/:comment_id"}: authenticated(RoleMember),

	// Kanban lanes
	{Method: "GET", Path: "/api/projects/:project_id/lanes"}:             authenticated(RoleMember),
	{Method: "POST", Path: "/api/projects/:project_id/lanes"}:            authenticated(RoleAdmin),
	{Method: "PUT", Path: "/api/projects/:project_id/lanes/reorder"}:     authenticated(RoleAdmin),
	{Method: "PUT", Path: "/api/projects/:project_id/lanes/:lane_id"}:    authenticated(RoleAdmin),
	{Method: "DELETE", Path: "/api/projects/:project_id/lanes/:lane_id"}: authenticated(RoleAdmin),

	// Kanban columns
	{Method: "POST", Path: "/api/projects/:project_id/columns"}:              authenticated(RoleAdmin),
	{Method: "DELETE", Path: "/api/projects/:project_id/columns/:column_id"}: authenticated(RoleAdmin),
	{Method: "PUT", Path: "/api/projects/:project_id/columns/reorder"}:       authenticated(RoleAdmin),

	// Attachments
	{Method: "GET", Path: "/api/projects/:project_id/tasks/:task_id/attachments"}:                   authenticated(RoleMember),
	{Method: "POST", Path: "/api/projects/:project_id/tasks/:task_id/attachments"}:                  authenticated(RoleMember),
	{Method: "GET", Path: "/api/projects/:project_id/tasks/:task_id/attachments/:attachment_id"}:    authenticated(RoleMember),
	{Method: "DELETE", Path: "/api/projects/:project_id/tasks/:task_id/attachments/:attachment_id"}: authenticated(RoleMember),

	// Project summary
	{Method: "GET", Path: "/api/projects/:project_id/summary"}: authenticated(RoleMember),
}
