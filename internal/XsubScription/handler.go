package XsubScription

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// Handler displays the XsubScription landing page.
// For now this is only a test endpoint.
// Later it will load the real 3x-ui client and generate subscriptions.
func Handler(c *gin.Context) {
	clientID := c.Param("id")

	c.Header("Content-Type", "text/html; charset=utf-8")
	c.String(http.StatusOK, `
<!DOCTYPE html>
<html lang="en">
<head>
	<meta charset="UTF-8">
	<meta name="viewport" content="width=device-width, initial-scale=1.0">
	<title>XsubScription</title>
</head>
<body>
	<h1>XsubScription 🚀</h1>
	<p>Subscription server is running successfully.</p>
	<p>Client ID: %s</p>
</body>
</html>
`, clientID)
}