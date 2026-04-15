package services

import (
	"bytes"
	"fmt"
	"html/template"
	"time"

	"github.com/maulanashalihin/laju-go/app/models"
	"github.com/maulanashalihin/laju-go/app/repositories"
)

type InvoiceService struct {
	tenantDBMgr *TenantDBManager
}

func NewInvoiceService(tenantDBMgr *TenantDBManager) *InvoiceService {
	return &InvoiceService{
		tenantDBMgr: tenantDBMgr,
	}
}

func (s *InvoiceService) getRepo(tenantSlug string) (*repositories.OrderRepository, error) {
	db, err := s.tenantDBMgr.GetDB(tenantSlug)
	if err != nil {
		return nil, fmt.Errorf("failed to get tenant DB: %w", err)
	}
	return repositories.NewOrderRepository(db), nil
}

type InvoiceData struct {
	Order         *models.Order
	Items         []models.OrderItem
	Customer      *models.Customer
	Prescription  *models.Prescription
	TenantName    string
	TenantAddress string
	TenantPhone   string
	GeneratedAt   time.Time
}

func (s *InvoiceService) GetInvoiceData(tenantSlug string, orderID int64) (*InvoiceData, error) {
	repo, err := s.getRepo(tenantSlug)
	if err != nil {
		return nil, err
	}

	order, err := repo.GetOrderByID(orderID)
	if err != nil {
		return nil, fmt.Errorf("failed to get order: %w", err)
	}

	var customer *models.Customer
	if order.CustomerID != nil {
		customer, err = repo.GetCustomerByID(*order.CustomerID)
		if err != nil {
			customer = nil
		}
	}

	items, err := repo.GetOrderItemsByOrderID(orderID)
	if err != nil {
		return nil, fmt.Errorf("failed to get order items: %w", err)
	}

	var prescription *models.Prescription
	for _, item := range items {
		if item.PrescriptionID != nil {
			prescription, err = repo.GetPrescriptionByID(*item.PrescriptionID)
			if err != nil {
				prescription = nil
			}
			break
		}
	}

	return &InvoiceData{
		Order:        order,
		Items:        items,
		Customer:     customer,
		Prescription: prescription,
		TenantName:   "OpticFlow",
		GeneratedAt:  time.Now(),
	}, nil
}

func (s *InvoiceService) GenerateInvoiceHTML(data *InvoiceData) (string, error) {
	invoiceTemplate := `
<!DOCTYPE html>
<html lang="id">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Invoice {{.Order.InvoiceNo}}</title>
    <style>
        * {
            margin: 0;
            padding: 0;
            box-sizing: border-box;
        }
        body {
            font-family: 'Segoe UI', Tahoma, Geneva, Verdana, sans-serif;
            font-size: 12px;
            line-height: 1.5;
            color: #333;
            background: #fff;
        }
        .invoice-container {
            max-width: 800px;
            margin: 0 auto;
            padding: 40px;
        }
        .header {
            display: flex;
            justify-content: space-between;
            align-items: flex-start;
            margin-bottom: 30px;
            padding-bottom: 20px;
            border-bottom: 3px solid #0d9488;
        }
        .logo-section h1 {
            font-size: 28px;
            color: #0d9488;
            font-weight: 700;
            margin-bottom: 5px;
        }
        .logo-section p {
            color: #666;
            font-size: 11px;
        }
        .invoice-info {
            text-align: right;
        }
        .invoice-info h2 {
            font-size: 24px;
            color: #333;
            margin-bottom: 8px;
        }
        .invoice-number {
            font-size: 16px;
            color: #0d9488;
            font-weight: 600;
            margin-bottom: 5px;
        }
        .invoice-date {
            color: #666;
            font-size: 11px;
        }
        .section {
            margin-bottom: 25px;
        }
        .section-title {
            font-size: 13px;
            font-weight: 700;
            color: #0d9488;
            text-transform: uppercase;
            margin-bottom: 10px;
            padding-bottom: 5px;
            border-bottom: 1px solid #e5e7eb;
        }
        .info-grid {
            display: grid;
            grid-template-columns: 1fr 1fr;
            gap: 20px;
        }
        .info-box {
            background: #f9fafb;
            padding: 15px;
            border-radius: 6px;
            border-left: 3px solid #0d9488;
        }
        .info-box strong {
            display: block;
            margin-bottom: 5px;
            color: #111;
        }
        .info-box p {
            color: #555;
            font-size: 11px;
        }
        table {
            width: 100%;
            border-collapse: collapse;
            margin-bottom: 20px;
        }
        th {
            background: #0d9488;
            color: white;
            padding: 10px 12px;
            text-align: left;
            font-size: 11px;
            font-weight: 600;
            text-transform: uppercase;
        }
        td {
            padding: 10px 12px;
            border-bottom: 1px solid #e5e7eb;
            font-size: 11px;
        }
        tr:nth-child(even) {
            background: #f9fafb;
        }
        .text-right {
            text-align: right;
        }
        .text-center {
            text-align: center;
        }
        .totals-section {
            display: flex;
            justify-content: flex-end;
            margin-top: 20px;
        }
        .totals-table {
            width: 300px;
        }
        .totals-table td {
            padding: 8px 12px;
        }
        .totals-table .label {
            color: #666;
            font-weight: 500;
        }
        .totals-table .subtotal {
            border-top: 2px solid #e5e7eb;
        }
        .totals-table .discount {
            color: #dc2626;
        }
        .totals-table .final-total {
            background: #0d9488;
            color: white;
            font-size: 16px;
            font-weight: 700;
            border-top: 2px solid #0a7c70;
        }
        .payment-info {
            background: #f0fdfa;
            border: 1px solid #ccfbf1;
            border-radius: 6px;
            padding: 15px;
            margin-top: 20px;
        }
        .payment-info-grid {
            display: grid;
            grid-template-columns: repeat(3, 1fr);
            gap: 15px;
        }
        .payment-item {
            text-align: center;
        }
        .payment-item strong {
            display: block;
            color: #0d9488;
            font-size: 11px;
            text-transform: uppercase;
            margin-bottom: 5px;
        }
        .payment-item span {
            font-size: 14px;
            font-weight: 600;
            color: #111;
        }
        .notes {
            margin-top: 25px;
            padding: 15px;
            background: #fef3c7;
            border-left: 3px solid #f59e0b;
            border-radius: 4px;
        }
        .notes strong {
            display: block;
            color: #92400e;
            margin-bottom: 5px;
            font-size: 11px;
            text-transform: uppercase;
        }
        .notes p {
            color: #78350f;
            font-size: 11px;
        }
        .footer {
            margin-top: 40px;
            padding-top: 20px;
            border-top: 2px solid #e5e7eb;
            text-align: center;
            color: #9ca3af;
            font-size: 10px;
        }
        .prescription-table {
            margin-top: 15px;
            font-size: 10px;
        }
        .prescription-table th {
            background: #6b7280;
            font-size: 9px;
        }
        .prescription-table td {
            font-family: monospace;
            font-size: 10px;
        }
        @media print {
            body {
                print-color-adjust: exact;
                -webkit-print-color-adjust: exact;
            }
            .invoice-container {
                padding: 20px;
            }
        }
    </style>
</head>
<body>
    <div class="invoice-container">
        <!-- Header -->
        <div class="header">
            <div class="logo-section">
                <h1>👓 OpticFlow</h1>
                <p>Solusi Optik Modern</p>
                <p>{{.TenantAddress}}</p>
                <p>Telp: {{.TenantPhone}}</p>
            </div>
            <div class="invoice-info">
                <h2>INVOICE</h2>
                <div class="invoice-number">{{.Order.InvoiceNo}}</div>
                <div class="invoice-date">{{.Order.CreatedAt.Format "02 Jan 2006, 15:04"}}</div>
            </div>
        </div>

        <!-- Customer & Order Info -->
        <div class="section">
            <div class="section-title">Informasi Pelanggan</div>
            <div class="info-grid">
                <div class="info-box">
                    <strong>👤 Pelanggan</strong>
                    {{if .Customer}}
                    <p><strong>Nama:</strong> {{.Customer.Name}}</p>
                    <p><strong>Telepon:</strong> {{.Customer.Phone}}</p>
                    {{if .Customer.Email}}<p><strong>Email:</strong> {{.Customer.Email}}</p>{{end}}
                    {{if .Customer.Address}}<p><strong>Alamat:</strong> {{.Customer.Address}}</p>{{end}}
                    {{else}}
                    <p>Pelanggan Umum</p>
                    {{end}}
                </div>
                <div class="info-box">
                    <strong>📋 Detail Order</strong>
                    <p><strong>Status Lab:</strong> {{.Order.LabStatus}}</p>
                    <p><strong>Metode Bayar:</strong> {{.Order.PaymentMethod}}</p>
                    <p><strong>Status Bayar:</strong> {{.Order.PaymentStatus}}</p>
                </div>
            </div>
        </div>

        <!-- Prescription (if exists) -->
        {{if .Prescription}}
        <div class="section">
            <div class="section-title">Resep Lensa</div>
            <table class="prescription-table">
                <thead>
                    <tr>
                        <th>Mata</th>
                        <th>SPH</th>
                        <th>CYL</th>
                        <th>AXIS</th>
                        <th>PD</th>
                    </tr>
                </thead>
                <tbody>
                    <tr>
                        <td><strong>OD (Kanan)</strong></td>
                        <td>{{.Prescription.SPHOD}}</td>
                        <td>{{.Prescription.CYLOD}}</td>
                        <td>{{.Prescription.AxisOD}}</td>
                        <td>{{.Prescription.PDOD}}</td>
                    </tr>
                    <tr>
                        <td><strong>OS (Kiri)</strong></td>
                        <td>{{.Prescription.SPHOS}}</td>
                        <td>{{.Prescription.CYLOS}}</td>
                        <td>{{.Prescription.AxisOS}}</td>
                        <td>{{.Prescription.PDOS}}</td>
                    </tr>
                </tbody>
            </table>
        </div>
        {{end}}

        <!-- Order Items -->
        <div class="section">
            <div class="section-title">Detail Produk</div>
            <table>
                <thead>
                    <tr>
                        <th>No</th>
                        <th>Produk</th>
                        <th>Varian</th>
                        <th class="text-center">Qty</th>
                        <th class="text-right">Harga</th>
                        <th class="text-right">Subtotal</th>
                    </tr>
                </thead>
                <tbody>
                    {{range $i, $item := .Items}}
                    <tr>
                        <td>{{$i | add1}}</td>
                        <td>{{$item.ItemName}}</td>
                        <td>{{$item.Variant}}</td>
                        <td class="text-center">{{$item.Quantity}}</td>
                        <td class="text-right">Rp {{formatNumber $item.Price}}</td>
                        <td class="text-right">Rp {{formatNumber (mul $item.Price $item.Quantity)}}</td>
                    </tr>
                    {{end}}
                </tbody>
            </table>
        </div>

        <!-- Totals -->
        <div class="totals-section">
            <table class="totals-table">
                <tr>
                    <td class="label">Subtotal</td>
                    <td class="text-right">Rp {{formatNumber .Order.TotalAmount}}</td>
                </tr>
                {{if .Order.Discount}}
                <tr class="discount">
                    <td class="label">Diskon</td>
                    <td class="text-right">- Rp {{formatNumber .Order.Discount}}</td>
                </tr>
                {{end}}
                {{if and .Order.DPAmount (eq .Order.PaymentStatus "dp")}}
                <tr>
                    <td class="label">DP Dibayar</td>
                    <td class="text-right">Rp {{formatNumber .Order.DPAmount}}</td>
                </tr>
                <tr>
                    <td class="label">Sisa Tagihan</td>
                    <td class="text-right">Rp {{formatNumber (sub .Order.FinalTotal .Order.DPAmount)}}</td>
                </tr>
                {{end}}
                <tr class="final-total">
                    <td class="label">TOTAL</td>
                    <td class="text-right">Rp {{formatNumber .Order.FinalTotal}}</td>
                </tr>
            </table>
        </div>

        <!-- Payment Info -->
        <div class="payment-info">
            <div class="payment-info-grid">
                <div class="payment-item">
                    <strong>Metode Pembayaran</strong>
                    <span>{{.Order.PaymentMethod}}</span>
                </div>
                <div class="payment-item">
                    <strong>Status Pembayaran</strong>
                    <span>{{.Order.PaymentStatus}}</span>
                </div>
                <div class="payment-item">
                    <strong>Status Lab</strong>
                    <span>{{.Order.LabStatus}}</span>
                </div>
            </div>
        </div>

        <!-- Notes -->
        {{if .Order.Notes}}
        <div class="notes">
            <strong>📝 Catatan</strong>
            <p>{{.Order.Notes}}</p>
        </div>
        {{end}}

        <!-- Footer -->
        <div class="footer">
            <p>Terima kasih atas kepercayaan Anda!</p>
            <p>Invoice ini digenerate secara otomatis oleh OpticFlow pada {{.GeneratedAt.Format "02 Jan 2006, 15:04"}}</p>
        </div>
    </div>
</body>
</html>`

	funcMap := template.FuncMap{
		"formatNumber": func(n int64) string {
			return formatNumber(n)
		},
		"add1": func(i int) int {
			return i + 1
		},
		"mul": func(a, b int64) int64 {
			return a * b
		},
		"sub": func(a, b int64) int64 {
			return a - b
		},
	}

	tmpl, err := template.New("invoice").Funcs(funcMap).Parse(invoiceTemplate)
	if err != nil {
		return "", fmt.Errorf("failed to parse template: %w", err)
	}

	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, data); err != nil {
		return "", fmt.Errorf("failed to execute template: %w", err)
	}

	return buf.String(), nil
}

func (s *InvoiceService) GenerateReceiptHTML(data *InvoiceData) (string, error) {
	receiptTemplate := `
<!DOCTYPE html>
<html lang="id">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Receipt {{.Order.InvoiceNo}}</title>
    <style>
        * {
            margin: 0;
            padding: 0;
            box-sizing: border-box;
        }
        body {
            font-family: 'Courier New', Courier, monospace;
            font-size: 11px;
            line-height: 1.4;
            color: #000;
            background: #fff;
            width: 58mm;
        }
        .receipt-container {
            width: 58mm;
            padding: 5mm;
        }
        .header {
            text-align: center;
            border-bottom: 1px dashed #000;
            padding-bottom: 8px;
            margin-bottom: 8px;
        }
        .header h1 {
            font-size: 16px;
            font-weight: 700;
            margin-bottom: 2px;
        }
        .header p {
            font-size: 9px;
        }
        .invoice-info {
            border-bottom: 1px dashed #000;
            padding-bottom: 8px;
            margin-bottom: 8px;
        }
        .invoice-row {
            display: flex;
            justify-content: space-between;
            margin-bottom: 3px;
        }
        .customer-info {
            border-bottom: 1px dashed #000;
            padding-bottom: 8px;
            margin-bottom: 8px;
        }
        .items-table {
            width: 100%;
            border-collapse: collapse;
            margin-bottom: 8px;
        }
        .items-table th {
            border-bottom: 1px solid #000;
            text-align: left;
            font-size: 9px;
            padding: 3px 0;
        }
        .items-table td {
            padding: 3px 0;
            font-size: 9px;
        }
        .items-table .qty {
            text-align: center;
        }
        .items-table .price {
            text-align: right;
        }
        .totals {
            border-top: 1px dashed #000;
            border-bottom: 1px dashed #000;
            padding: 8px 0;
            margin-bottom: 8px;
        }
        .total-row {
            display: flex;
            justify-content: space-between;
            margin-bottom: 3px;
        }
        .total-row.final {
            font-size: 13px;
            font-weight: 700;
            margin-top: 5px;
        }
        .payment-info {
            border-bottom: 1px dashed #000;
            padding-bottom: 8px;
            margin-bottom: 8px;
        }
        .footer {
            text-align: center;
            font-size: 9px;
        }
        .divider {
            text-align: center;
            margin: 8px 0;
        }
        @media print {
            body {
                width: 58mm;
            }
            .receipt-container {
                width: 58mm;
            }
        }
    </style>
</head>
<body>
    <div class="receipt-container">
        <div class="header">
            <h1>👓 OpticFlow</h1>
            <p>Solusi Optik Modern</p>
            <p>{{.TenantPhone}}</p>
        </div>

        <div class="invoice-info">
            <div class="invoice-row">
                <span>No. Invoice:</span>
                <strong>{{.Order.InvoiceNo}}</strong>
            </div>
            <div class="invoice-row">
                <span>Tanggal:</span>
                <span>{{.Order.CreatedAt.Format "02/01/2006 15:04"}}</span>
            </div>
        </div>

        {{if .Customer}}
        <div class="customer-info">
            <div class="invoice-row">
                <span>Pelanggan:</span>
                <strong>{{.Customer.Name}}</strong>
            </div>
            {{if .Customer.Phone}}
            <div class="invoice-row">
                <span>Telp:</span>
                <span>{{.Customer.Phone}}</span>
            </div>
            {{end}}
        </div>
        {{end}}

        <table class="items-table">
            <thead>
                <tr>
                    <th style="width: 45%;">Item</th>
                    <th class="qty">Qty</th>
                    <th class="price">Total</th>
                </tr>
            </thead>
            <tbody>
                {{range $item := .Items}}
                <tr>
                    <td>
                        <div>{{$item.ItemName}}</div>
                        {{if $item.Variant}}<div style="font-size: 8px;">{{$item.Variant}}</div>{{end}}
                    </td>
                    <td class="qty">{{$item.Quantity}}</td>
                    <td class="price">{{formatNumber (mul $item.Price $item.Quantity)}}</td>
                </tr>
                {{end}}
            </tbody>
        </table>

        <div class="totals">
            <div class="total-row">
                <span>Subtotal:</span>
                <span>{{formatNumber .Order.TotalAmount}}</span>
            </div>
            {{if .Order.Discount}}
            <div class="total-row">
                <span>Diskon:</span>
                <span>-{{formatNumber .Order.Discount}}</span>
            </div>
            {{end}}
            {{if and .Order.DPAmount (eq .Order.PaymentStatus "dp")}}
            <div class="total-row">
                <span>DP:</span>
                <span>{{formatNumber .Order.DPAmount}}</span>
            </div>
            <div class="total-row">
                <span>Sisa:</span>
                <span>{{formatNumber (sub .Order.FinalTotal .Order.DPAmount)}}</span>
            </div>
            {{end}}
            <div class="total-row final">
                <span>TOTAL:</span>
                <span>{{formatNumber .Order.FinalTotal}}</span>
            </div>
        </div>

        <div class="payment-info">
            <div class="invoice-row">
                <span>Metode:</span>
                <strong>{{.Order.PaymentMethod}}</strong>
            </div>
            <div class="invoice-row">
                <span>Status:</span>
                <strong>{{.Order.PaymentStatus}}</strong>
            </div>
        </div>

        {{if .Order.Notes}}
        <div class="customer-info">
            <div style="font-size: 9px;">Catatan: {{.Order.Notes}}</div>
        </div>
        {{end}}

        <div class="footer">
            <p>Terima kasih!</p>
            <p>Barang yang sudah dibeli tidak dapat ditukar</p>
        </div>
    </div>
</body>
</html>`

	funcMap := template.FuncMap{
		"formatNumber": func(n int64) string {
			return formatNumber(n)
		},
		"mul": func(a, b int64) int64 {
			return a * b
		},
		"sub": func(a, b int64) int64 {
			return a - b
		},
	}

	tmpl, err := template.New("receipt").Funcs(funcMap).Parse(receiptTemplate)
	if err != nil {
		return "", fmt.Errorf("failed to parse template: %w", err)
	}

	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, data); err != nil {
		return "", fmt.Errorf("failed to execute template: %w", err)
	}

	return buf.String(), nil
}

func formatNumber(n int64) string {
	return fmt.Sprintf("%d", n)
}
