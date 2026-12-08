package httpapp

import (
	"bytes"
	"context"
	"io/fs"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humagin"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type Project struct {
	ID   int32  `json:"id"`
	Name string `json:"name"`
}

type ProjectsResponse struct {
	Body struct {
		Projects []Project `json:"projects" nullable:"false"`
	}
}

func New(db *gorm.DB, assets fs.FS, origin string) (*gin.Engine, huma.API) {
	router := gin.New()
	// Gin's debug recovery dumps cookie headers. Log only the route template.
	router.Use(gin.CustomRecoveryWithWriter(nil, func(c *gin.Context, _ any) {
		log.Printf("request panic on %s %s", c.Request.Method, c.FullPath())
		c.AbortWithStatus(http.StatusInternalServerError)
	}))
	config := huma.DefaultConfig("Projects API", "0.1.0")
	config.OpenAPIPath = "/api/openapi"
	config.DocsPath = ""
	config.SchemasPath = ""
	config.CreateHooks = nil
	// Huma includes invalid input values in validation errors. A malformed login
	// body may contain credentials, so omit its field-level details.
	config.Transformers = append(config.Transformers, func(ctx huma.Context, _ string, body any) (any, error) {
		if ctx.Operation().OperationID == "login" {
			if problem, ok := body.(*huma.ErrorModel); ok {
				problem.Errors = nil
			}
		}
		return body, nil
	})
	config.Components.SecuritySchemes = map[string]*huma.SecurityScheme{"session": {Type: "apiKey", In: "cookie", Name: cookieName}}
	router.Use(func(c *gin.Context) {
		if strings.HasPrefix(c.Request.URL.Path, "/api/") {
			c.Header("Cache-Control", "no-store")
			switch c.Request.Method {
			case http.MethodGet, http.MethodHead, http.MethodOptions:
			default:
				if origin == "" || c.GetHeader("Origin") != origin {
					c.AbortWithStatusJSON(403, gin.H{"detail": "Untrusted request origin"})
					return
				}
			}
		}
		c.Next()
	})
	api := humagin.New(router, config)
	registerAuth(api, db, origin)
	huma.Register(api, huma.Operation{OperationID: "listProjects", Method: http.MethodGet, Path: "/api/projects", Summary: "List projects", Security: sessionSecurity, Errors: []int{401, 403, 500}}, func(ctx context.Context, input *sessionInput) (*ProjectsResponse, error) {
		user, err := currentUser(ctx, db, input.Cookie)
		if err != nil {
			return nil, err
		}
		if user.Role != "admin" {
			return nil, huma.Error403Forbidden("Admin permission required")
		}
		projects := []Project{}
		if err := db.WithContext(ctx).Order("id ASC").Find(&projects).Error; err != nil {
			log.Printf("list projects: %v", err)
			return nil, huma.Error500InternalServerError("Could not load projects")
		}
		out := &ProjectsResponse{}
		out.Body.Projects = projects
		return out, nil
	})
	router.NoRoute(func(c *gin.Context) {
		p := c.Request.URL.Path
		if p == "/api" || strings.HasPrefix(p, "/api/") {
			c.JSON(404, gin.H{"detail": "API route not found"})
			return
		}
		if c.Request.Method != http.MethodGet && c.Request.Method != http.MethodHead {
			c.Status(404)
			return
		}
		switch {
		case p == "/" || p == "/projects" || p == "/login":
			index, err := fs.ReadFile(assets, "index.html")
			if err != nil {
				c.Status(500)
				return
			}
			http.ServeContent(c.Writer, c.Request, "index.html", time.Time{}, bytes.NewReader(index))
		case strings.HasPrefix(p, "/assets/") && fs.ValidPath(p[1:]):
			entry, err := fs.Stat(assets, p[1:])
			if err != nil || !entry.Mode().IsRegular() {
				c.Status(404)
				return
			}
			c.FileFromFS(p, http.FS(assets))
		default:
			c.Status(404)
		}
	})
	return router, api
}
