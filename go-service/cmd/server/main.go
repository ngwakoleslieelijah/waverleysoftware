package main

import (
	"fmt"
	"log"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"report-service/internal/client"
	"report-service/internal/config"
	"report-service/internal/pdf"
)

func main() {
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	apiClient := client.NewAPIClient(cfg.NodeJSBaseURL)
	
	// Login to get fresh tokens
	if err := apiClient.Login("admin@school-admin.com", "3OU4zn3q6Zh9"); err != nil {
		log.Fatalf("Failed to login: %v", err)
	}
	log.Println("Successfully logged in and obtained tokens")

	r := gin.Default()

	r.GET("/api/v1/students/:id/report", func(c *gin.Context) {
		id, err := strconv.Atoi(c.Param("id"))
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid student ID"})
			return
		}

		// Fetch student data from Node.js API
		student, err := apiClient.GetStudent(id)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("Failed to fetch student data: %v", err)})
			return
		}

		// Generate PDF
		pdfGenerator := pdf.New()
		pdfBytes, err := pdfGenerator.GenerateStudentReport(student)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("Failed to generate PDF: %v", err)})
			return
		}

		// Set response headers for PDF download
		filename := fmt.Sprintf("student_report_%d.pdf", id)
		c.Header("Content-Disposition", fmt.Sprintf("attachment; filename=%s", filename))
		c.Data(http.StatusOK, "application/pdf", pdfBytes)
	})

	addr := fmt.Sprintf(":%s", cfg.Port)
	log.Printf("Starting server on %s", addr)
	if err := r.Run(addr); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}