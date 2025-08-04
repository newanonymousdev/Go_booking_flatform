package main

import (
	"log"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/newanonymousdev/Go_booking_flatform/initializers"
)

func init() {
	initializers.LoadEnvVariables()
	initializers.ConnectToDB()
}

func main() {
	port := os.Getenv("PORT")
	if port == ""	{
			port = "8080"
	}

  router := gin.Default()
  router.GET("/ping", func(c *gin.Context) {
    c.JSON(200, gin.H{
      "message": "pong",
    })
  })

  err := router.Run(":" + port) // listen and serve on 0.0.0.0:8080
	if err != nil {
		log.Fatal("Failed to start server: ", err)
	}

}