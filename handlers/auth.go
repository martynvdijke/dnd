package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"

	"villum/db"
	"villum/ent"
	"villum/ent/user"
	"villum/middleware"
)

func CheckSetup(c *gin.Context) {
	count, err := db.Client.User.Query().Where(user.Role("admin")).Count(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "database error"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"setup": count > 0})
}

type LoginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
	Setup    bool   `json:"setup"`
}

func HandleLogin(c *gin.Context) {
	var req LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		middleware.RecordAudit(c, middleware.AuditEntry{
			Action: "auth.login.failure", ActorUsername: truncateAuditValue(req.Username, 200), AuthMethod: "password",
			Outcome: "failure", HTTPStatus: http.StatusBadRequest,
			Metadata: map[string]any{"reason": "invalid_request", "provider": "password"},
		})
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request"})
		return
	}

	// Password login is retired by default (OIDC is primary). The gate runs
	// before BOTH branches below: the normal lookup and the first-admin
	// bootstrap, so /setup cannot mint a password session cookie that the
	// middleware would immediately reject while password auth is off.
	// 403 (not 401): the login page already discloses that password login is
	// retired, so a distinct message leaks nothing and lets an operator
	// diagnose a deployment instead of hunting a phantom credential problem.
	if !middleware.PasswordFallbackEnabled() {
		middleware.RecordAudit(c, middleware.AuditEntry{
			Action: "auth.login.failure", ActorUsername: truncateAuditValue(req.Username, 200), AuthMethod: "password",
			Outcome: "failure", HTTPStatus: http.StatusForbidden,
			Metadata: map[string]any{"reason": "password_disabled", "provider": "password"},
		})
		c.JSON(http.StatusForbidden, gin.H{"error": "password login is disabled"})
		return
	}

	if req.Setup {
		count, err := db.Client.User.Query().Where(user.Role("admin")).Count(c.Request.Context())
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "database error"})
			return
		}
		if count > 0 {
			middleware.RecordAudit(c, middleware.AuditEntry{
				Action: "auth.setup.failure", ActorUsername: truncateAuditValue(req.Username, 200), AuthMethod: "password",
				Outcome: "failure", HTTPStatus: http.StatusBadRequest,
				Metadata: map[string]any{"reason": "admin_exists"},
			})
			c.JSON(http.StatusBadRequest, gin.H{"error": "admin already exists"})
			return
		}
		if len(req.Password) < 8 {
			middleware.RecordAudit(c, middleware.AuditEntry{
				Action: "auth.setup.failure", ActorUsername: truncateAuditValue(req.Username, 200), AuthMethod: "password",
				Outcome: "failure", HTTPStatus: http.StatusBadRequest,
				Metadata: map[string]any{"reason": "weak_password"},
			})
			c.JSON(http.StatusBadRequest, gin.H{"error": "password must be at least 8 characters"})
			return
		}
		hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to hash password"})
			return
		}
		u, err := db.Client.User.Create().
			SetUsername(req.Username).
			SetPassword(string(hash)).
			SetDisplayName("Admin").
			SetRole("admin").
			Save(c.Request.Context())
		if err != nil {
			if ent.IsConstraintError(err) {
				middleware.RecordAudit(c, middleware.AuditEntry{
					Action: "auth.setup.failure", ActorUsername: truncateAuditValue(req.Username, 200), AuthMethod: "password",
					Outcome: "failure", HTTPStatus: http.StatusConflict,
					Metadata: map[string]any{"reason": "username_exists"},
				})
				c.JSON(http.StatusConflict, gin.H{"error": "username already exists"})
				return
			}
			middleware.RecordAudit(c, middleware.AuditEntry{
				Action: "auth.setup.failure", ActorUsername: truncateAuditValue(req.Username, 200), AuthMethod: "password",
				Outcome: "failure", HTTPStatus: http.StatusInternalServerError,
				Metadata: map[string]any{"reason": "db_error"},
			})
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create user"})
			return
		}
		sessionID := middleware.Store.Create(u.ID, req.Username, "admin", c.ClientIP())
		middleware.SetSessionCookie(c, sessionID, middleware.SessionCookieMaxAge())
		middleware.RecordAudit(c, middleware.AuditEntry{
			Action: "auth.setup.success", ActorType: "admin", ActorID: formatInt64(u.ID),
			ActorUsername: req.Username, ActorRole: "admin", AuthMethod: "password",
			EntityType: "user", EntityID: formatInt64(u.ID), Outcome: "success", HTTPStatus: http.StatusOK,
			Summary:  req.Username + " created the first admin account",
			Metadata: map[string]any{"provider": "password", "role": "admin"},
		})
		c.JSON(http.StatusOK, gin.H{"user": gin.H{"id": u.ID, "username": req.Username, "role": "admin"}})
		return
	}

	u, err := db.Client.User.Query().Where(user.Username(req.Username)).Only(c.Request.Context())
	if err != nil {
		if ent.IsNotFound(err) {
			middleware.RecordAudit(c, middleware.AuditEntry{
				Action: "auth.login.failure", ActorUsername: truncateAuditValue(req.Username, 200), AuthMethod: "password",
				Outcome: "failure", HTTPStatus: http.StatusUnauthorized,
				Metadata: map[string]any{"reason": "invalid_credentials", "provider": "password"},
			})
			c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid credentials"})
			return
		}
		middleware.RecordAudit(c, middleware.AuditEntry{
			Action: "auth.login.failure", ActorUsername: truncateAuditValue(req.Username, 200), AuthMethod: "password",
			Outcome: "failure", HTTPStatus: http.StatusInternalServerError,
			Metadata: map[string]any{"reason": "db_error", "provider": "password"},
		})
		c.JSON(http.StatusInternalServerError, gin.H{"error": "database error"})
		return
	}

	if err := bcrypt.CompareHashAndPassword([]byte(u.Password), []byte(req.Password)); err != nil {
		middleware.RecordAudit(c, middleware.AuditEntry{
			Action: "auth.login.failure", ActorID: formatInt64(u.ID), ActorUsername: u.Username,
			ActorRole: u.Role, AuthMethod: "password", EntityType: "user", EntityID: formatInt64(u.ID),
			Outcome: "failure", HTTPStatus: http.StatusUnauthorized,
			Metadata: map[string]any{"reason": "invalid_credentials", "provider": "password"},
		})
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid credentials"})
		return
	}

	sessionID := middleware.Store.Create(u.ID, u.Username, u.Role, c.ClientIP())
	middleware.SetSessionCookie(c, sessionID, middleware.SessionCookieMaxAge())
	middleware.RecordAudit(c, middleware.AuditEntry{
		Action: "auth.login.success", ActorID: formatInt64(u.ID), ActorUsername: u.Username,
		ActorRole: u.Role, AuthMethod: "password", EntityType: "user", EntityID: formatInt64(u.ID),
		Outcome: "success", HTTPStatus: http.StatusOK,
		Summary:  u.Username + " signed in with password",
		Metadata: map[string]any{"provider": "password"},
	})
	c.JSON(http.StatusOK, gin.H{"user": gin.H{"id": u.ID, "username": u.Username, "role": u.Role}})
}

func HandleLogout(c *gin.Context) {
	sessionID, _ := c.Cookie("session")
	var sessUser, sessRole string
	var sessID int64
	if sessionID != "" {
		if sess := middleware.Store.Get(sessionID); sess != nil {
			sessID, sessUser, sessRole = sess.UserID, sess.Username, sess.Role
		}
		middleware.Store.Delete(sessionID)
	}
	entry := middleware.AuditEntry{
		Action: "auth.logout", Outcome: "success", HTTPStatus: http.StatusOK,
	}
	if sessID != 0 {
		entry.ActorID = formatInt64(sessID)
		entry.ActorUsername = sessUser
		entry.ActorRole = sessRole
		entry.EntityType = "user"
		entry.EntityID = formatInt64(sessID)
		entry.Summary = sessUser + " signed out"
	}
	middleware.RecordAudit(c, entry)
	middleware.ClearSessionCookie(c)
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

func GetMe(c *gin.Context) {
	userID, _ := c.Get("user_id")
	username, _ := c.Get("username")
	role, _ := c.Get("role")
	c.JSON(http.StatusOK, gin.H{
		"id":       userID,
		"username": username,
		"role":     role,
	})
}

func GetCSRFToken(c *gin.Context) {
	sessionID, _ := c.Cookie("session")
	if sessionID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "no session"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"token": middleware.CSRFHash(sessionID)})
}
