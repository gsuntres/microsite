package server

import (
    "log"
    "os"
    "net/http"
    "path/filepath"
    "mime"
    "strings"

    "github.com/gin-gonic/gin"

    "github.com/gsuntres/pages"
)

var rootDir string

func Start() {
    r := gin.Default()

    root, err := os.Getwd()
    if err != nil {
        log.Fatalf("Failed to get dir: %v", err)
    }

    rootDir = root

    // Pages
    pagesDir := filepath.Join(root, "pages")

    group, err := pages.PageParse(pagesDir)
    if err != nil {
        log.Fatalf("Error: %v", err)
    }

    engine := pages.NewPages()

    props := &pages.PagesProps{
        WithCache: false,
    }
    if err = engine.Init(props); err != nil {
        log.Fatalf("Failed to init egnine %v", err)
    }

    if err := engine.AddTemplatesFromGroup(group); err != nil {
        log.Fatalf("failed to add templates %v", err)
    }
    
    r.HTMLRender = engine
    
    r.StaticFile("/favicon.ico", "./resources/favicon.ico")
    r.Static("/public", "./resources")

    // Root 
    engine.BootstrapGin(r, group)

    bootstrapAssets(r)

    r.Run()
}

func bootstrapAssets(r *gin.Engine) {
    assets := r.Group("assets")
    assets.GET("*path", AssetHandler)
}

func AssetHandler(c *gin.Context) {
    name := c.Param("path")

    log.Printf("Asset requested %v", name)

    mimeType := mime.TypeByExtension(filepath.Ext(name))
    
    if strings.HasPrefix(mimeType, "text/css") {
        resolved := filepath.Join(rootDir, "styles", name)
        
        c.File(resolved)

        return
    }

    c.String(http.StatusOK, "")
}