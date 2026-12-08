package main

import (
	"encoding/json"
	"example.com/go-react-starter/internal/httpapp"
	"github.com/gin-gonic/gin"
	"log"
	"os"
)

func main() {
	gin.SetMode(gin.ReleaseMode)
	_, api := httpapp.New(nil, nil, "")
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	if err := enc.Encode(api.OpenAPI()); err != nil {
		log.Fatal(err)
	}
}
