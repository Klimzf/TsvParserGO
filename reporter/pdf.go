package reporter

import (
	"fmt"
	"os"
	"time"

	"project/db"
	"project/utils"

	"github.com/jung-kurt/gofpdf"
)

func GeneratePDF(filePath string, messages []db.DeviceMessage) error {
	if len(messages) == 0 {
		err := fmt.Errorf("no messages provided for PDF generation")
		utils.LogError(err)
		return err
	}

	fontData, err := os.ReadFile("fonts/DejaVuSans.ttf")
	if err != nil {
		err = fmt.Errorf("failed to read DejaVu font file: %w", err)
		utils.LogError(err)
		return err
	}

	pdf := gofpdf.New("P", "mm", "A4", "")
	pdf.SetMargins(10, 10, 10)
	pdf.AddPage()

	pdf.AddUTF8FontFromBytes("DejaVu", "", fontData)

	pdf.SetFont("DejaVu", "", 10)

	pdf.SetFont("DejaVu", "", 16)
	pdf.CellFormat(0, 10, fmt.Sprintf("Device Report for %s", messages[0].UnitGUID), "", 1, "C", false, 0, "")

	pdf.SetFont("DejaVu", "", 10)
	pdf.CellFormat(0, 6, fmt.Sprintf("Создано: %s", time.Now().Format("02.01.2006 15:04:05")), "", 1, "C", false, 0, "")
	pdf.Ln(5)

	colWidths := []float64{35, 55, 30, 20, 30}
	headers := []string{"ID сообщения", "Текст сообщения", "Класс", "Уровень", "Обработано"}

	pdf.SetFont("DejaVu", "", 10)
	pdf.SetFillColor(200, 200, 200)
	for i, header := range headers {
		pdf.CellFormat(colWidths[i], 8, header, "1", 0, "C", true, 0, "")
	}
	pdf.Ln(8)

	pdf.SetFont("DejaVu", "", 9)
	fill := false

	for _, msg := range messages {
		fill = !fill
		bgColor := 245.0
		if fill {
			bgColor = 255.0
		}

		pdf.SetFillColor(int(bgColor), int(bgColor), int(bgColor))

		pdf.CellFormat(colWidths[0], 7, msg.MessageID, "1", 0, "L", true, 0, "")

		displayText := msg.Text
		if len(displayText) > 40 {
			displayText = displayText[:37] + "..."
		}
		pdf.CellFormat(colWidths[1], 7, displayText, "1", 0, "L", true, 0, "")

		pdf.CellFormat(colWidths[2], 7, msg.Class, "1", 0, "C", true, 0, "")

		pdf.CellFormat(colWidths[3], 7, fmt.Sprintf("%d", msg.Level), "1", 0, "C", true, 0, "")

		pdf.CellFormat(colWidths[4], 7, msg.ProcessedAt.Format("02.01.2006 15:04"), "1", 1, "C", true, 0, "")
	}

	pdf.Ln(10)
	pdf.SetFont("DejaVu", "", 11)
	pdf.CellFormat(0, 7, fmt.Sprintf("Всего сообщений: %d", len(messages)), "", 1, "L", false, 0, "")
	pdf.SetFont("DejaVu", "", 9)
	pdf.CellFormat(0, 6, fmt.Sprintf("Файл: %s", filePath), "", 0, "R", false, 0, "")

	if err := pdf.OutputFileAndClose(filePath); err != nil {
		err = fmt.Errorf("failed to save PDF file '%s': %w", filePath, err)
		utils.LogError(err)
		return err
	}

	return nil
}
