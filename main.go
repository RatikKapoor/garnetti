package main

import (
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func getToken() string {
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}

	return os.Getenv("TOKEN")
}

func main() {
	fmt.Println("Garnetti application")

	// Create a Gin router with default middleware (logger and recovery)
	r := gin.Default()

	// Define a simple GET endpoint
	r.GET("/ping", func(c *gin.Context) {
		// Return JSON response
		c.JSON(http.StatusOK, gin.H{
			"message": "pong",
		})
	})

	r.GET("/webhook", verifyWebhook)
	r.POST("/webhook", receiveMessages)

	// Start server on port 8080 (default)
	// Server will listen on 0.0.0.0:8080 (localhost:8080 on Windows)
	if err := r.Run(); err != nil {
		log.Fatalf("failed to run server: %v", err)
	}
}

// verifyWebhook handles the initial Meta verification GET request
func verifyWebhook(c *gin.Context) {
	// Parse query parameters
	challenge := c.Query("hub.challenge")
	token := c.Query("hub.verify_token")
	mode := c.Query("hub.mode")

	// Check if mode and token are valid
	if mode == "subscribe" && token == getToken() {
		fmt.Println("Webhook verified successfully!")
		// Respond with the challenge string
		c.String(http.StatusOK, challenge)
	} else {
		fmt.Println("Webhook verification failed: Invalid mode or token")
		// Respond with Forbidden status if verification fails
		c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "Failed to verify webhook"})
	}
}

// receiveMessages handles incoming POST requests with message data
func receiveMessages(c *gin.Context) {
	// In a real application, you would parse the JSON body to extract message details
	// For this example, we just acknowledge receipt.
	var incomingEvent map[string]interface{}
	if err := c.BindJSON(&incomingEvent); err != nil {
		fmt.Println("Error binding JSON:", err)
		c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"error": "Invalid JSON"})
		return
	}

	fmt.Printf("Received webhook event: %v\n", incomingEvent)

	// blah := incomingEvent["entry"].(data)[0].(data)["changes"].(data)[0].(data)["value"].(data)["metadata"].(data)
	// fmt.Printf("%v\n", blah)

	// Process the message logic here (e.g., store in DB, send automated response)

	// Must return a 200 OK status to Meta within a few seconds
	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}
