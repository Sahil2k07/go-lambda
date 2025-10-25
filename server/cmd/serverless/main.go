package main

import (
	"path/filepath"
	"strings"

	"github.com/Sahil2k07/React-Go/controllers"
	"github.com/aws/aws-lambda-go/events"
	"github.com/aws/aws-lambda-go/lambda"
	echoadapter "github.com/awslabs/aws-lambda-go-api-proxy/echo"
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
)

var echoLambda *echoadapter.EchoLambda

func init() {
	e := echo.New()

	e.Use(middleware.Logger())
	e.Use(middleware.Recover())

	controllers.MapPublicEndpoints(e)

	e.Static("/", "public")
	e.File("/", "public/index.html")

	echoLambda = echoadapter.New(e)
}

func handler(req events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {
	// If original path is empty, set it to "/" or proxy path
	if req.Path == "" {
		req.Path = "/"
		if proxyPath, ok := req.PathParameters["proxy"]; ok && proxyPath != "" {
			req.Path = "/" + proxyPath
		}
	}

	// If this is a frontend route (not /api/* and not static assets), fallback to "/"
	if !strings.HasPrefix(req.Path, "/api/") && !strings.HasPrefix(req.Path, "/assets/") {
		req.Path = "/"
	}

	resp, err := echoLambda.Proxy(req)
	if err != nil {
		return resp, err
	}

	if resp.Headers == nil {
		resp.Headers = make(map[string]string)
	}

	// Root SPA should always have HTML content type
	if req.Path == "/" {
		resp.Headers["Content-Type"] = "text/html; charset=utf-8"
	} else {
		if _, ok := resp.Headers["Content-Type"]; !ok {
			resp.Headers["Content-Type"] = getContentType(req.Path)
		}
	}

	return resp, nil
}

func getContentType(path string) string {
	ext := strings.ToLower(filepath.Ext(path))
	switch ext {
	case ".html", ".htm":
		return "text/html; charset=utf-8"
	case ".css":
		return "text/css; charset=utf-8"
	case ".js":
		return "application/javascript; charset=utf-8"
	case ".json":
		return "application/json; charset=utf-8"
	case ".xml":
		return "application/xml; charset=utf-8"
	case ".jpg", ".jpeg":
		return "image/jpeg"
	case ".png":
		return "image/png"
	case ".webp":
		return "image/webp"
	case ".gif":
		return "image/gif"
	case ".svg":
		return "image/svg+xml"
	case ".pdf":
		return "application/pdf"
	case ".zip":
		return "application/zip"
	case ".xlsx":
		return "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet"
	case ".xls":
		return "application/vnd.ms-excel"
	case ".docx":
		return "application/vnd.openxmlformats-officedocument.wordprocessingml.document"
	case ".doc":
		return "application/msword"
	default:
		return "application/json"
	}
}

func main() {
	lambda.Start(handler)
}
