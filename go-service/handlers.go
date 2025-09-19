package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/jung-kurt/gofpdf"
)

type Student struct {
	ID        int    `json:"id"`
	Name      string `json:"name"`
	Email     string `json:"email"`
	ClassID   int    `json:"class_id"`
	SectionID int    `json:"section_id"`
}

func handleStudentReport(w http.ResponseWriter, r *http.Request) {
	studentID := chi.URLParam(r, "id")
	if studentID == "" {
		http.Error(w, "Student ID is required", http.StatusBadRequest)
		return
	}

	// Get student data from Node.js backend
	student, err := fetchStudentData(studentID)
	if err != nil {
		http.Error(w, fmt.Sprintf("Error fetching student data: %v", err), http.StatusInternalServerError)
		return
	}

	// Generate PDF
	pdfBytes, err := generateStudentPDF(student)
	if err != nil {
		http.Error(w, fmt.Sprintf("Error generating PDF: %v", err), http.StatusInternalServerError)
		return
	}

	// Set response headers
	w.Header().Set("Content-Type", "application/pdf")
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=student_%s_report.pdf", studentID))
	
	// Write PDF to response
	w.Write(pdfBytes)
}

func fetchStudentData(studentID string) (*Student, error) {
	nodeBackendURL := fmt.Sprintf("%s/api/v1/students/%s", getNodeBackendURL(), studentID)
	
	resp, err := http.Get(nodeBackendURL)
	if err != nil {
		return nil, fmt.Errorf("error making request: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("received non-200 response: %d", resp.StatusCode)
	}

	var student Student
	if err := json.NewDecoder(resp.Body).Decode(&student); err != nil {
		return nil, fmt.Errorf("error decoding response: %v", err)
	}

	return &student, nil
}

func generateStudentPDF(student *Student) ([]byte, error) {
	pdf := gofpdf.New("P", "mm", "A4", "")
	pdf.AddPage()

	// Set up fonts
	pdf.SetFont("Arial", "B", 16)
	
	// Title
	pdf.Cell(40, 10, "Student Report")
	pdf.Ln(10)

	// Student details
	pdf.SetFont("Arial", "", 12)
	pdf.Cell(40, 10, fmt.Sprintf("ID: %d", student.ID))
	pdf.Ln(10)
	pdf.Cell(40, 10, fmt.Sprintf("Name: %s", student.Name))
	pdf.Ln(10)
	pdf.Cell(40, 10, fmt.Sprintf("Email: %s", student.Email))
	pdf.Ln(10)
	pdf.Cell(40, 10, fmt.Sprintf("Class ID: %d", student.ClassID))
	pdf.Ln(10)
	pdf.Cell(40, 10, fmt.Sprintf("Section ID: %d", student.SectionID))

	var buf bytes.Buffer
	err := pdf.Output(&buf)
	if err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}