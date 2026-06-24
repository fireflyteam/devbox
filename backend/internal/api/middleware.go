package api

import (
	"net/http"
	"strings"

	"devbox/backend/internal/auth"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
)

// contextKey is used to store values in echo context.
type contextKey string

const userContextKey contextKey = "user"

// JWTMiddleware validates the Authorization header or token query param and injects the user claims.
func (s *Server) JWTMiddleware() echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			tokenString := ""

			authHeader := c.Request().Header.Get("Authorization")
			if authHeader != "" {
				parts := strings.SplitN(authHeader, " ", 2)
				if len(parts) == 2 && strings.ToLower(parts[0]) == "bearer" {
					tokenString = parts[1]
				}
			}

			if tokenString == "" {
				tokenString = c.QueryParam("token")
			}

			if tokenString == "" {
				return c.JSON(http.StatusUnauthorized, map[string]string{"error": "missing authorization token"})
			}

			claims, err := auth.ParseToken(tokenString, s.cfg.JWTSecret)
			if err != nil {
				return c.JSON(http.StatusUnauthorized, map[string]string{"error": "invalid or expired token"})
			}

			userID, err := uuid.Parse(claims.UserID)
			if err != nil {
				return c.JSON(http.StatusUnauthorized, map[string]string{"error": "invalid user id"})
			}

			c.Set(string(userContextKey), claims)
			c.Set("user_id", userID)
			return next(c)
		}
	}
}

// GetUserID extracts the authenticated user ID from the echo context.
func GetUserID(c echo.Context) (uuid.UUID, bool) {
	v := c.Get("user_id")
	if v == nil {
		return uuid.Nil, false
	}
	id, ok := v.(uuid.UUID)
	return id, ok
}

// GetClaims extracts JWT claims from the echo context.
func GetClaims(c echo.Context) (*auth.Claims, bool) {
	v := c.Get(string(userContextKey))
	if v == nil {
		return nil, false
	}
	claims, ok := v.(*auth.Claims)
	return claims, ok
}

// forbiddenResponse returns a standard 403 JSON response.
func forbiddenResponse(c echo.Context) error {
	return c.JSON(http.StatusForbidden, map[string]string{"error": "forbidden"})
}

// RequireWorkspaceRole ensures the user has the given role in a workspace's organization.
func (s *Server) RequireWorkspaceRole(minRole string) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			userID, ok := GetUserID(c)
			if !ok {
				return c.JSON(http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
			}

			workspaceID, err := uuid.Parse(c.Param("id"))
			if err != nil {
				return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid workspace id"})
			}

			ok, role, err := s.orgSvc.HasWorkspaceAccess(userID, workspaceID)
			if err != nil || !ok {
				return forbiddenResponse(c)
			}
			if !s.orgSvc.RequireRole(role, minRole) {
				return forbiddenResponse(c)
			}

			c.Set("workspace_role", role)
			return next(c)
		}
	}
}

// GetWorkspaceRole extracts the workspace role from context.
func GetWorkspaceRole(c echo.Context) string {
	v := c.Get("workspace_role")
	if v == nil {
		return ""
	}
	role, _ := v.(string)
	return role
}

// RequireOrgRole ensures the user has the given role in the organization.
func (s *Server) RequireOrgRole(minRole string) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			userID, ok := GetUserID(c)
			if !ok {
				return c.JSON(http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
			}

			orgID, err := uuid.Parse(c.Param("id"))
			if err != nil {
				return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid organization id"})
			}

			if !s.orgSvc.RequireOrgAccess(userID, orgID, minRole) {
				return forbiddenResponse(c)
			}

			return next(c)
		}
	}
}

// RequireItemRole ensures the user has the given role in the item's workspace.
func (s *Server) RequireItemRole(minRole string) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			userID, ok := GetUserID(c)
			if !ok {
				return c.JSON(http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
			}

			itemID, err := uuid.Parse(c.Param("id"))
			if err != nil {
				return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid item id"})
			}

			item, err := s.fileSvc.GetItemByID(itemID)
			if err != nil {
				return c.JSON(http.StatusNotFound, map[string]string{"error": "item not found"})
			}

			ok, role, err := s.orgSvc.HasWorkspaceAccess(userID, item.WorkspaceID)
			if err != nil || !ok {
				return forbiddenResponse(c)
			}
			if !s.orgSvc.RequireRole(role, minRole) {
				return forbiddenResponse(c)
			}

			c.Set("workspace_role", role)
			return next(c)
		}
	}
}
