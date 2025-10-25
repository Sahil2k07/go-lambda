# 🚀 Go-Serverless

This repository demonstrates how to deploy a **Dockerized React and Go application** in a single container to **AWS Lambda**.  
It serves both the frontend and backend from one Lambda function using the AWS Lambda container image support.

---

## 🧩 Overview

- **Backend:** Go with the Echo framework
- **Frontend:** React built with Vite and Bun for development
- **Build Tool:** Makefile
- **Deployment Target:** AWS Lambda (via container image)

---

## ⚙️ How It Works

The Go application runs an Echo server that serves both API routes and static frontend files.

When deployed to AWS Lambda:

- The Echo app is wrapped with `aws-lambda-go-api-proxy` to handle API Gateway events.
- Non-API routes (like `/about`, `/dashboard`, etc.) are redirected to `/` so the React app handles client-side routing.
- Static assets are served directly from the `public` directory.

---

## 🧠 Main Logic (Go)

The `main.go` file:

- Initializes Echo with logging and recovery middleware.
- Maps public endpoints and serves static files.
- Wraps the Echo instance using the AWS Lambda adapter.
- Detects content types dynamically for proper responses.

```go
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
	if req.Path == "" {
		req.Path = "/"
		if proxyPath, ok := req.PathParameters["proxy"]; ok && proxyPath != "" {
			req.Path = "/" + proxyPath
		}
	}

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
```

---

## 🐳 Build and Deploy to AWS Lambda

1. **Build the Docker image**

```bash
docker build -f Docker/Docker.serverless -t <IMAGE_NAME> .
```

2. **Authenticate with AWS ECR**

```bash
aws ecr get-login-password --region ap-south-1 --profile go-lambda | docker login --username AWS --password-stdin 992382487462.dkr.ecr.ap-south-1.amazonaws.com
```

3. **Tag and push the image**

```bash
docker tag <IMAGE_NAME>:latest <AWS_ACCOUNT_ID>.dkr.ecr.ap-south-1.amazonaws.com/<REPO_NAME>:latest
docker push <AWS_ACCOUNT_ID>.dkr.ecr.ap-south-1.amazonaws.com/<REPO_NAME>:latest
```

4. **Deploy to Lambda**

Create or update your AWS Lambda function to use the image you just pushed.

---

## 📁 Notes

- The `public` directory contains the compiled React build.
- The Go handler automatically serves frontend routes and static assets.
- Ensure the Docker image uses the correct Lambda runtime handler.

---

## 👤 Author

Sahil2k07
