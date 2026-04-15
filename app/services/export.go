package services

import (
	"bytes"
	"fmt"
	"time"

	"github.com/maulanashalihin/laju-go/app/models"
	"github.com/maulanashalihin/laju-go/app/repositories"
	"github.com/xuri/excelize/v2"
)

type ExportService struct {
	tenantDBMgr *TenantDBManager
}

func NewExportService(tenantDBMgr *TenantDBManager) *ExportService {
	return &ExportService{
		tenantDBMgr: tenantDBMgr,
	}
}

func (s *ExportService) getRepo(tenantSlug string) (*repositories.PatientRepository, *repositories.OrderRepository, *repositories.FrameRepository, *repositories.LensRepository, error) {
	db, err := s.tenantDBMgr.GetDB(tenantSlug)
	if err != nil {
		return nil, nil, nil, nil, fmt.Errorf("failed to get tenant DB: %w", err)
	}
	return repositories.NewPatientRepository(db),
		repositories.NewOrderRepository(db),
		repositories.NewFrameRepository(db),
		repositories.NewLensRepository(db),
		nil
}

func (s *ExportService) ExportPatientsToExcel(tenantSlug string, searchQuery string) ([]byte, string, error) {
	repo, _, _, _, err := s.getRepo(tenantSlug)
	if err != nil {
		return nil, "", err
	}

	var patients []models.PatientListItem
	if searchQuery != "" {
		patients, err = repo.SearchPatients(searchQuery, 1000)
	} else {
		patients, err = repo.ListPatients(1000, 0)
	}
	if err != nil {
		return nil, "", fmt.Errorf("failed to get patients: %w", err)
	}

	f := excelize.NewFile()
	defer f.Close()

	f.SetSheetName("Sheet1", "Data Pasien")

	headerStyle, err := f.NewStyle(&excelize.Style{
		Fill:      excelize.Fill{Type: "pattern", Color: []string{"#0d9488"}, Pattern: 1},
		Font:      &excelize.Font{Color: "#ffffff", Bold: true, Size: 11},
		Alignment: &excelize.Alignment{Horizontal: "center", Vertical: "center"},
	})
	if err != nil {
		return nil, "", err
	}

	dataStyle, err := f.NewStyle(&excelize.Style{
		Alignment: &excelize.Alignment{Vertical: "center"},
		Border: []excelize.Border{
			{Type: "bottom", Color: "#e5e7eb", Style: 1},
		},
	})
	if err != nil {
		return nil, "", err
	}

	headers := []string{"No", "Nama", "Telepon", "Email", "Alamat", "Catatan", "Tanggal Bergabung"}
	for i, h := range headers {
		cell, _ := excelize.CoordinatesToCellName(i+1, 1)
		f.SetCellValue("Data Pasien", cell, h)
		f.SetCellStyle("Data Pasien", cell, cell, headerStyle)
	}

	for i, p := range patients {
		row := i + 2
		f.SetCellValue("Data Pasien", fmt.Sprintf("A%d", row), i+1)
		f.SetCellValue("Data Pasien", fmt.Sprintf("B%d", row), p.Name)
		f.SetCellValue("Data Pasien", fmt.Sprintf("C%d", row), p.Phone)
		f.SetCellValue("Data Pasien", fmt.Sprintf("D%d", row), p.Email)
		f.SetCellValue("Data Pasien", fmt.Sprintf("E%d", row), p.Address)
		f.SetCellValue("Data Pasien", fmt.Sprintf("F%d", row), p.Notes)
		f.SetCellValue("Data Pasien", fmt.Sprintf("G%d", row), p.CreatedAt.Format("02/01/2006"))

		for col := 1; col <= 7; col++ {
			cell, _ := excelize.CoordinatesToCellName(col, row)
			f.SetCellStyle("Data Pasien", cell, cell, dataStyle)
		}
	}

	columnWidths := map[int]float64{1: 5, 2: 25, 3: 15, 4: 20, 5: 30, 6: 25, 7: 15}
	for col, width := range columnWidths {
		colName, _ := excelize.ColumnNumberToName(col)
		f.SetColWidth("Data Pasien", colName, colName, width)
	}

	buf := new(bytes.Buffer)
	if err := f.Write(buf); err != nil {
		return nil, "", err
	}

	filename := fmt.Sprintf("Data_Pasien_%s.xlsx", time.Now().Format("20060102_150405"))
	return buf.Bytes(), filename, nil
}

func (s *ExportService) ExportOrdersToExcel(tenantSlug string, paymentStatus, searchQuery string) ([]byte, string, error) {
	_, repo, _, _, err := s.getRepo(tenantSlug)
	if err != nil {
		return nil, "", err
	}

	orders, err := repo.GetOrders(paymentStatus, searchQuery)
	if err != nil {
		return nil, "", fmt.Errorf("failed to get orders: %w", err)
	}

	f := excelize.NewFile()
	defer f.Close()

	f.SetSheetName("Sheet1", "Riwayat Order")

	headerStyle, err := f.NewStyle(&excelize.Style{
		Fill:      excelize.Fill{Type: "pattern", Color: []string{"#0d9488"}, Pattern: 1},
		Font:      &excelize.Font{Color: "#ffffff", Bold: true, Size: 11},
		Alignment: &excelize.Alignment{Horizontal: "center", Vertical: "center"},
	})
	if err != nil {
		return nil, "", err
	}

	dataStyle, err := f.NewStyle(&excelize.Style{
		Alignment: &excelize.Alignment{Vertical: "center"},
		Border: []excelize.Border{
			{Type: "bottom", Color: "#e5e7eb", Style: 1},
		},
	})
	if err != nil {
		return nil, "", err
	}

	headers := []string{"No", "Invoice No", "Pelanggan", "Telepon", "Total", "Status Bayar", "Metode", "Status Lab", "Tanggal"}
	for i, h := range headers {
		cell, _ := excelize.CoordinatesToCellName(i+1, 1)
		f.SetCellValue("Riwayat Order", cell, h)
		f.SetCellStyle("Riwayat Order", cell, cell, headerStyle)
	}

	for i, o := range orders {
		row := i + 2
		f.SetCellValue("Riwayat Order", fmt.Sprintf("A%d", row), i+1)
		f.SetCellValue("Riwayat Order", fmt.Sprintf("B%d", row), o.InvoiceNo)
		f.SetCellValue("Riwayat Order", fmt.Sprintf("C%d", row), o.CustomerName)
		f.SetCellValue("Riwayat Order", fmt.Sprintf("D%d", row), o.CustomerPhone)
		f.SetCellValue("Riwayat Order", fmt.Sprintf("E%d", row), o.FinalTotal)
		f.SetCellValue("Riwayat Order", fmt.Sprintf("F%d", row), o.PaymentStatus)
		f.SetCellValue("Riwayat Order", fmt.Sprintf("G%d", row), o.PaymentMethod)
		f.SetCellValue("Riwayat Order", fmt.Sprintf("H%d", row), o.LabStatus)
		f.SetCellValue("Riwayat Order", fmt.Sprintf("I%d", row), o.CreatedAt.Format("02/01/2006 15:04"))

		for col := 1; col <= 9; col++ {
			cell, _ := excelize.CoordinatesToCellName(col, row)
			f.SetCellStyle("Riwayat Order", cell, cell, dataStyle)
		}
	}

	columnWidths := map[int]float64{1: 5, 2: 20, 3: 25, 4: 15, 5: 15, 6: 12, 7: 12, 8: 15, 9: 20}
	for col, width := range columnWidths {
		colName, _ := excelize.ColumnNumberToName(col)
		f.SetColWidth("Riwayat Order", colName, colName, width)
	}

	buf := new(bytes.Buffer)
	if err := f.Write(buf); err != nil {
		return nil, "", err
	}

	filename := fmt.Sprintf("Riwayat_Order_%s.xlsx", time.Now().Format("20060102_150405"))
	return buf.Bytes(), filename, nil
}

func (s *ExportService) ExportFramesToExcel(tenantSlug string) ([]byte, string, error) {
	_, _, frameRepo, _, err := s.getRepo(tenantSlug)
	if err != nil {
		return nil, "", err
	}

	frames, err := frameRepo.ListFrames(1000, 0)
	if err != nil {
		return nil, "", fmt.Errorf("failed to get frames: %w", err)
	}

	f := excelize.NewFile()
	defer f.Close()

	f.SetSheetName("Sheet1", "Data Frame")

	headerStyle, err := f.NewStyle(&excelize.Style{
		Fill:      excelize.Fill{Type: "pattern", Color: []string{"#0d9488"}, Pattern: 1},
		Font:      &excelize.Font{Color: "#ffffff", Bold: true, Size: 11},
		Alignment: &excelize.Alignment{Horizontal: "center", Vertical: "center"},
	})
	if err != nil {
		return nil, "", err
	}

	dataStyle, err := f.NewStyle(&excelize.Style{
		Alignment: &excelize.Alignment{Vertical: "center"},
		Border: []excelize.Border{
			{Type: "bottom", Color: "#e5e7eb", Style: 1},
		},
	})
	if err != nil {
		return nil, "", err
	}

	headers := []string{"No", "Brand", "Model", "Warna", "Harga", "Stok", "Tanggal"}
	for i, h := range headers {
		cell, _ := excelize.CoordinatesToCellName(i+1, 1)
		f.SetCellValue("Data Frame", cell, h)
		f.SetCellStyle("Data Frame", cell, cell, headerStyle)
	}

	for i, frame := range frames {
		row := i + 2
		f.SetCellValue("Data Frame", fmt.Sprintf("A%d", row), i+1)
		f.SetCellValue("Data Frame", fmt.Sprintf("B%d", row), frame.Brand)
		f.SetCellValue("Data Frame", fmt.Sprintf("C%d", row), frame.Model)
		f.SetCellValue("Data Frame", fmt.Sprintf("D%d", row), frame.Color)
		f.SetCellValue("Data Frame", fmt.Sprintf("E%d", row), frame.Price)
		f.SetCellValue("Data Frame", fmt.Sprintf("F%d", row), frame.Stock)
		f.SetCellValue("Data Frame", fmt.Sprintf("G%d", row), frame.CreatedAt.Format("02/01/2006"))

		for col := 1; col <= 7; col++ {
			cell, _ := excelize.CoordinatesToCellName(col, row)
			f.SetCellStyle("Data Frame", cell, cell, dataStyle)
		}
	}

	columnWidths := map[int]float64{1: 5, 2: 20, 3: 20, 4: 15, 5: 15, 6: 10, 7: 15}
	for col, width := range columnWidths {
		colName, _ := excelize.ColumnNumberToName(col)
		f.SetColWidth("Data Frame", colName, colName, width)
	}

	buf := new(bytes.Buffer)
	if err := f.Write(buf); err != nil {
		return nil, "", err
	}

	filename := fmt.Sprintf("Data_Frame_%s.xlsx", time.Now().Format("20060102_150405"))
	return buf.Bytes(), filename, nil
}

func (s *ExportService) GeneratePrescriptionHTML(tenantSlug string, prescriptionID int64) (string, error) {
	repo, err := s.getRepoForPrescription(tenantSlug)
	if err != nil {
		return "", err
	}

	pres, err := repo.GetPrescriptionByID(prescriptionID)
	if err != nil {
		return "", fmt.Errorf("failed to get prescription: %w", err)
	}

	html := `
<!DOCTYPE html>
<html lang="id">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Resep Lensa</title>
    <style>
        * { margin: 0; padding: 0; box-sizing: border-box; }
        body { font-family: 'Segoe UI', Tahoma, Geneva, Verdana, sans-serif; font-size: 12px; line-height: 1.5; color: #333; background: #fff; }
        .container { max-width: 600px; margin: 0 auto; padding: 40px; }
        .header { text-align: center; border-bottom: 3px solid #0d9488; padding-bottom: 20px; margin-bottom: 30px; }
        .header h1 { font-size: 24px; color: #0d9488; font-weight: 700; margin-bottom: 5px; }
        .header p { color: #666; font-size: 11px; }
        .section { margin-bottom: 25px; }
        .section-title { font-size: 13px; font-weight: 700; color: #0d9488; text-transform: uppercase; margin-bottom: 10px; padding-bottom: 5px; border-bottom: 1px solid #e5e7eb; }
        .info-box { background: #f9fafb; padding: 15px; border-radius: 6px; border-left: 3px solid #0d9488; margin-bottom: 15px; }
        .info-box p { color: #555; font-size: 11px; }
        .prescription-table { width: 100%; border-collapse: collapse; margin-bottom: 20px; }
        .prescription-table th { background: #0d9488; color: white; padding: 10px 12px; text-align: left; font-size: 11px; font-weight: 600; text-transform: uppercase; }
        .prescription-table td { padding: 10px 12px; border-bottom: 1px solid #e5e7eb; font-size: 11px; font-family: monospace; }
        .prescription-table tr:nth-child(even) { background: #f9fafb; }
        .footer { margin-top: 40px; padding-top: 20px; border-top: 2px solid #e5e7eb; text-align: center; color: #9ca3af; font-size: 10px; }
        @media print { body { print-color-adjust: exact; -webkit-print-color-adjust: exact; } }
    </style>
</head>
<body>
    <div class="container">
        <div class="header">
            <h1>👓 OpticFlow</h1>
            <p>Resep Lensa</p>
        </div>
        
        <div class="section">
            <div class="section-title">Informasi Resep</div>
            <div class="info-box">
                <p><strong>ID Resep:</strong> #` + fmt.Sprintf("%d", pres.ID) + `</p>
                <p><strong>Tanggal:</strong> ` + pres.CreatedAt.Format("02 Jan 2006, 15:04") + `</p>
            </div>
        </div>
        
        <div class="section">
            <div class="section-title">Resep Lensa</div>
            <table class="prescription-table">
                <thead>
                    <tr>
                        <th>Mata</th>
                        <th>SPH (Sphere)</th>
                        <th>CYL (Cylinder)</th>
                        <th>AXIS</th>
                        <th>PD (Pupillary Distance)</th>
                    </tr>
                </thead>
                <tbody>
                    <tr>
                        <td><strong>OD (Kanan)</strong></td>
                        <td>` + pres.SPHOD + `</td>
                        <td>` + pres.CYLOD + `</td>
                        <td>` + pres.AxisOD + `</td>
                        <td>` + pres.PDOD + `</td>
                    </tr>
                    <tr>
                        <td><strong>OS (Kiri)</strong></td>
                        <td>` + pres.SPHOS + `</td>
                        <td>` + pres.CYLOS + `</td>
                        <td>` + pres.AxisOS + `</td>
                        <td>` + pres.PDOS + `</td>
                    </tr>
                </tbody>
            </table>
        </div>
        
        <div class="footer">
            <p>Resep ini digenerate secara otomatis oleh OpticFlow</p>
            <p>Tanggal: ` + time.Now().Format("02 Jan 2006, 15:04") + `</p>
        </div>
    </div>
</body>
</html>`

	return html, nil
}

func (s *ExportService) getRepoForPrescription(tenantSlug string) (*repositories.OrderRepository, error) {
	db, err := s.tenantDBMgr.GetDB(tenantSlug)
	if err != nil {
		return nil, fmt.Errorf("failed to get tenant DB: %w", err)
	}
	return repositories.NewOrderRepository(db), nil
}
