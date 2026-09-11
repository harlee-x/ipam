package routes

import (
	"ipam/config"
	"ipam/handlers"
	"ipam/middleware"
	"ipam/models"
	"os"
	"path/filepath"

	"github.com/gin-gonic/gin"
)

func SetupRoutes(r *gin.Engine, cfg *config.Config) {
	subnetHandler := handlers.NewSubnetHandler()
	ipHandler := handlers.NewIPHandler(cfg)
	requestHandler := handlers.NewRequestHandler()
	userHandler := handlers.NewUserHandler()
	roleHandler := handlers.NewRoleHandler()
	apiKeyHandler := handlers.NewAPIKeyHandler()
	authHandler := handlers.NewAuthHandler(cfg)
	permissionHandler := handlers.NewPermissionHandler()

	wd, _ := os.Getwd()
	staticDir := filepath.Join(wd, "static")

	r.Static("/static", staticDir)
	r.GET("/", func(c *gin.Context) {
		c.File(filepath.Join(staticDir, "login.html"))
	})
	r.GET("/app", func(c *gin.Context) {
		c.File(filepath.Join(staticDir, "index.html"))
	})
	r.GET("/callback", func(c *gin.Context) {
		c.File(filepath.Join(staticDir, "index.html"))
	})

	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok", "gin_mode": gin.Mode(), "debug": cfg.IsDebugMode()})
	})

	api := r.Group("/api")
	{
		auth := api.Group("/auth")
		{
			auth.POST("/login", authHandler.Login)
			auth.GET("/keycloak/login", authHandler.KeycloakLogin)
			auth.GET("/callback", authHandler.KeycloakCallback)
		}

		protected := api.Group("")
		protected.Use(middleware.AuthMiddleware())
		protected.Use(middleware.AuditMiddleware())
		{
			// 简化权限检查调用
			rp := func(resource, action string) gin.HandlerFunc {
				return middleware.RequirePermission(resource, action)
			}

			protected.GET("/me", authHandler.GetCurrentUser)
			protected.POST("/auth/logout", authHandler.Logout)

			// 用户管理
			users := protected.Group("/users")
			users.POST("", rp(models.ResourceUsers, models.ActionCreate), userHandler.CreateUser)
			users.GET("", rp(models.ResourceUsers, models.ActionRead), userHandler.GetUsers)
			users.GET("/:id", rp(models.ResourceUsers, models.ActionRead), userHandler.GetUserByID)
			users.PUT("/:id/role", rp(models.ResourceUsers, models.ActionUpdate), userHandler.UpdateUserRole)
			users.DELETE("/:id", rp(models.ResourceUsers, models.ActionDelete), userHandler.DeleteUser)

			// 角色管理
			roles := protected.Group("/roles")
			roles.GET("", rp(models.ResourceRoles, models.ActionRead), roleHandler.GetRoles)
			roles.GET("/:id", rp(models.ResourceRoles, models.ActionRead), roleHandler.GetRoleByID)
			roles.POST("", rp(models.ResourceRoles, models.ActionCreate), roleHandler.CreateRole)
			roles.PUT("/:id", rp(models.ResourceRoles, models.ActionUpdate), roleHandler.UpdateRole)
			roles.DELETE("/:id", rp(models.ResourceRoles, models.ActionDelete), roleHandler.DeleteRole)

			// 权限管理
			permissions := protected.Group("/permissions")
			permissions.GET("", rp(models.ResourcePermissions, models.ActionRead), permissionHandler.GetPermissions)
			permissions.GET("/:id", rp(models.ResourcePermissions, models.ActionRead), permissionHandler.GetPermissionByID)
			permissions.POST("/role", rp(models.ResourceRoles, models.ActionUpdate), permissionHandler.AddPermissionToRole)
			permissions.DELETE("/role", rp(models.ResourceRoles, models.ActionUpdate), permissionHandler.RemovePermissionFromRole)
			permissions.PUT("/role", rp(models.ResourceRoles, models.ActionUpdate), permissionHandler.SetRolePermissions)

			// API密钥管理
			apiKeys := protected.Group("/api-keys")
			apiKeys.GET("", rp(models.ResourceAPIKeys, models.ActionRead), apiKeyHandler.GetAPIKeys)
			apiKeys.GET("/:id", rp(models.ResourceAPIKeys, models.ActionRead), apiKeyHandler.GetAPIKeyByID)
			apiKeys.POST("", rp(models.ResourceAPIKeys, models.ActionCreate), apiKeyHandler.CreateAPIKey)
			apiKeys.PUT("/:id", rp(models.ResourceAPIKeys, models.ActionUpdate), apiKeyHandler.UpdateAPIKey)
			apiKeys.DELETE("/:id", rp(models.ResourceAPIKeys, models.ActionDelete), apiKeyHandler.DeleteAPIKey)

			// 子网管理
			subnets := protected.Group("/subnets")
			subnets.GET("", rp(models.ResourceSubnets, models.ActionRead), subnetHandler.GetSubnets)
			subnets.GET("/:id", rp(models.ResourceSubnets, models.ActionRead), subnetHandler.GetSubnetByID)
			subnets.POST("", rp(models.ResourceSubnets, models.ActionCreate), subnetHandler.CreateSubnet)
			subnets.PUT("/:id/enabled", rp(models.ResourceSubnets, models.ActionUpdate), subnetHandler.UpdateSubnetEnabled)
			subnets.DELETE("/:id", rp(models.ResourceSubnets, models.ActionDelete), subnetHandler.DeleteSubnet)

			// IP管理（子网下）
			ips := protected.Group("/subnets/:id/ips")
			ips.GET("/available", rp(models.ResourceIPs, models.ActionRead), ipHandler.GetAvailableIPs)
			ips.GET("", rp(models.ResourceIPs, models.ActionRead), ipHandler.GetIPsBySubnet)
			ips.POST("/scan/start", rp(models.ResourceIPs, models.ActionScan), ipHandler.StartAsyncScan)
			ips.GET("/scan/progress/:taskId", rp(models.ResourceIPs, models.ActionRead), ipHandler.GetScanProgress)
			ips.POST("/scan", rp(models.ResourceIPs, models.ActionScan), ipHandler.ScanSubnetForOccupiedIPs)

			// IP管理（独立）
			ipManagement := protected.Group("/ips")
			ipManagement.GET("/:ip_id", rp(models.ResourceIPs, models.ActionRead), ipHandler.GetIPByID)
			ipManagement.PUT("/:ip_id/lock", rp(models.ResourceIPs, models.ActionLock), ipHandler.ManuallyLockIP)
			ipManagement.PUT("/:ip_id/unlock", rp(models.ResourceIPs, models.ActionUnlock), ipHandler.UnlockIP)
			ipManagement.POST("/:ip_id/scan", rp(models.ResourceIPs, models.ActionScan), ipHandler.ScanSingleIP)
			ipManagement.PUT("/:ip_id/reclaim", rp(models.ResourceIPs, models.ActionReclaim), ipHandler.ReclaimIP)
			ipManagement.PUT("/:ip_id/release", rp(models.ResourceIPs, models.ActionReclaim), ipHandler.ReleaseIP)
			ipManagement.PUT("/:ip_id/status", rp(models.ResourceIPs, models.ActionUpdateStatus), ipHandler.UpdateIPStatus)
			ipManagement.POST("/:ip_id/allcation", rp(models.ResourceIPs, models.ActionAllocate), ipHandler.AllocateIP)

			// 申请管理
			requests := protected.Group("/requests")
			requests.POST("", rp(models.ResourceRequests, models.ActionCreate), requestHandler.CreateIPRequest)
			requests.GET("/pending", rp(models.ResourceRequests, models.ActionApprove), requestHandler.GetPendingRequests)
			requests.GET("", rp(models.ResourceRequests, models.ActionRead), requestHandler.GetAllRequests)
			requests.PUT("/:id/approve", rp(models.ResourceRequests, models.ActionApprove), requestHandler.ApproveRequest)
			requests.PUT("/:id/reject", rp(models.ResourceRequests, models.ActionReject), requestHandler.RejectRequest)
			requests.DELETE("/:id", rp(models.ResourceRequests, models.ActionDelete), requestHandler.DeleteRequest)

			// 审计日志
			audit := protected.Group("/audit")
			audit.GET("", rp(models.ResourceAudit, models.ActionRead), handlers.GetAuditLogs)
		}
	}
}
