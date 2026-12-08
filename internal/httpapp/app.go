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

type ListProjects func(context.Context) ([]Project, error)

func FromDatabase(db *gorm.DB) ListProjects {
	return func(ctx context.Context) ([]Project, error) {
		projects := []Project{}
		err := db.WithContext(ctx).Order("id ASC").Find(&projects).Error
		return projects, err
	}
}

func New(list ListProjects, assets fs.FS) (*gin.Engine, huma.API) {
	router := gin.New()
	router.Use(gin.Recovery())
	config := huma.DefaultConfig("Projects API", "0.1.0")
	config.OpenAPIPath = "/api/openapi"
	config.DocsPath = ""
	config.SchemasPath = ""
	config.CreateHooks = nil
	api := humagin.New(router, config)
	huma.Register(api, huma.Operation{OperationID: "listProjects", Method: http.MethodGet, Path: "/api/projects", Summary: "List projects", Errors: []int{500}}, func(ctx context.Context, _ *struct{}) (*ProjectsResponse, error) {
		projects, err := list(ctx)
		if err != nil {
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
		case p == "/" || p == "/projects":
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
