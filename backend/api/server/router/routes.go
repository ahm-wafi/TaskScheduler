package router

import (
	"backend/internal/app/rest_api/handlers"
	"backend/internal/app/rest_api/middleware"

	"github.com/gin-gonic/gin"
)

func Routes(route *gin.Engine) {

	// Debug endpoint
	route.GET("/debug", func(c *gin.Context) {
		c.JSON(200, gin.H{"message": "Routes are working!"})
	})

	// authorization
	route.POST("/check-expiration-token", func(c *gin.Context) {
		middleware.CheckTokenExpiration(c)
	})

	// events — scoped to the active workspace (X-Workspace-ID header), members only
	member := middleware.WorkspaceMemberRequired()
	route.POST("/events", member, handlers.AddEvent)
	route.PUT("/events/:id", member, handlers.UpdateEvent)
	route.DELETE("/events/:id", member, handlers.DeleteEvent)
	route.GET("/events", member, handlers.GetAllEvents)

	// workspaces
	owner := middleware.WorkspaceOwnerRequired()
	paramMember := middleware.WorkspaceParamMemberRequired()
	route.POST("/workspaces", middleware.AuthRequired(), handlers.AddWorkspace)
	route.GET("/workspaces", middleware.AuthRequired(), handlers.GetAllWorkspaces)
	route.PUT("/workspaces/:id", owner, handlers.UpdateWorkspace)
	route.DELETE("/workspaces/:id", owner, handlers.DeleteWorkspace)

	// workspace members
	route.GET("/workspaces/:id/members", paramMember, handlers.GetWorkspaceMembers)
	route.DELETE("/workspaces/:id/members/:userId", owner, handlers.RemoveWorkspaceMember)
	route.POST("/workspaces/:id/leave", paramMember, handlers.LeaveWorkspace)

	// workspace invitations (owner side)
	route.POST("/workspaces/:id/invitations", owner, handlers.InviteToWorkspace)
	route.GET("/workspaces/:id/invitations", owner, handlers.GetWorkspaceInvitations)
	route.DELETE("/workspaces/:id/invitations/:invitationId", owner, handlers.CancelWorkspaceInvitation)

	// invitations (invitee side)
	route.GET("/invitations", middleware.AuthRequired(), handlers.GetMyInvitations)
	route.POST("/invitations/:id/accept", middleware.AuthRequired(), handlers.AcceptInvitation)
	route.POST("/invitations/:id/decline", middleware.AuthRequired(), handlers.DeclineInvitation)

	// user
	route.POST("/users/signup", func(c *gin.Context) {
		handlers.AddUser(c)
	})
	route.POST("/users/login", func(c *gin.Context) {
		handlers.Login(c)
	})
	route.POST("/users/resend-verification", handlers.ResendVerification)
	route.GET("/users/verify", func(c *gin.Context) {
		handlers.VerifyEmail(c)
	})
	route.GET("/users", middleware.AuthRequired(), func(c *gin.Context) {
		handlers.GetUser(c)
	})
	route.PUT("/users", middleware.AuthRequired(), handlers.UpdateUser)
	route.PUT("/users/password", middleware.AuthRequired(), handlers.ChangePassword)

}
