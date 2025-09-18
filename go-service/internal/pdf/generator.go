package pdf

import (
	"bytes"
	"fmt"
	"time"

	"report-service/internal/client"

	"github.com/jung-kurt/gofpdf"
)

// Generator handles PDF generation
type Generator struct {
	pdf *gofpdf.Fpdf
}

// New creates a new PDF generator
func New() *Generator {
	return &Generator{
		pdf: gofpdf.New("P", "mm", "A4", ""),
	}
}

// GenerateStudentReport creates a PDF report for a student
func (g *Generator) GenerateStudentReport(student *client.StudentResponse) ([]byte, error) {
	g.pdf.AddPage()
	
	// Set up fonts
	g.pdf.SetFont("Arial", "B", 16)
	
	// Header
	g.pdf.Cell(190, 10, "Student Report")
	g.pdf.Ln(20)

	// Student details section
	g.pdf.SetFont("Arial", "B", 12)
	g.addField("Student ID", fmt.Sprintf("%d", student.ID))
	g.addField("Name", student.Name)
	g.addField("Email", student.Email)
	g.addField("Created Date", student.CreatedDt.Format(time.RFC822))
	
	// Footer with generation timestamp
	g.pdf.SetY(-15)
	g.pdf.SetFont("Arial", "I", 8)
	g.pdf.Cell(190, 10, fmt.Sprintf("Generated on %s", time.Now().Format(time.RFC822)))

	// Return PDF as bytes
	var buf bytes.Buffer
	err := g.pdf.Output(&buf)
	if err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// addField adds a field with label and value to the PDF
func (g *Generator) addField(label, value string) {
	g.pdf.SetFont("Arial", "B", 11)
	g.pdf.Cell(40, 10, label+":")
	g.pdf.SetFont("Arial", "", 11)
	g.pdf.Cell(150, 10, value)
	g.pdf.Ln(10)
}