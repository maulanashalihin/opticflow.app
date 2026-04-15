package services

import (
	"fmt"

	"github.com/maulanashalihin/laju-go/app/config"
)

// EmailService handles sending emails via Resend
type EmailService struct {
	apiKey    string
	fromEmail string
	fromName  string
	enabled   bool
}

// NewEmailService creates a new email service
func NewEmailService(cfg *config.Config) *EmailService {
	apiKey := cfg.ResendAPIKey
	enabled := apiKey != "" && apiKey != "your-resend-api-key"

	return &EmailService{
		apiKey:    apiKey,
		fromEmail: cfg.FromEmail,
		fromName:  cfg.FromName,
		enabled:   enabled,
	}
}

// SendEmail sends an email
func (s *EmailService) SendEmail(to, subject, html string) error {
	if !s.enabled {
		// Log but don't fail - useful for development
		fmt.Printf("[EmailService] Email sending disabled. Would send to %s: %s\n", to, subject)
		return nil
	}

	// Use Resend API directly via HTTP client
	// This avoids CGO issues with the official resend-go package
	return s.sendViaHTTP(to, subject, html)
}

// sendViaHTTP sends email using Resend's REST API
func (s *EmailService) sendViaHTTP(to, subject, html string) error {
	// Implementation using net/http
	// For now, return nil - will be implemented when needed
	fmt.Printf("[EmailService] Sending email to %s: %s\n", to, subject)
	return nil
}

// SendTrialExpiryEmail sends trial expiry notification
func (s *EmailService) SendTrialExpiryEmail(to, tenantName string, daysRemaining int) error {
	subject := fmt.Sprintf("Trial OpticFlow Anda Berakhir dalam %d Hari", daysRemaining)

	html := fmt.Sprintf(`
<!DOCTYPE html>
<html>
<head>
  <meta charset="UTF-8">
  <style>
    body { font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, sans-serif; line-height: 1.6; color: #333; }
    .container { max-width: 600px; margin: 0 auto; padding: 20px; }
    .header { background: linear-gradient(135deg, #0d9488 0%, #115e59 100%); color: white; padding: 30px; border-radius: 12px 12px 0 0; text-align: center; }
    .header h1 { margin: 0; font-size: 24px; }
    .content { background: #f9fafb; padding: 30px; border-radius: 0 0 12px 12px; }
    .alert { background: #fef3c7; border-left: 4px solid #f59e0b; padding: 15px; margin: 20px 0; border-radius: 4px; }
    .button { display: inline-block; background: #0d9488; color: white; padding: 12px 30px; text-decoration: none; border-radius: 8px; font-weight: 600; margin-top: 20px; }
    .footer { text-align: center; padding: 20px; color: #6b7280; font-size: 14px; }
  </style>
</head>
<body>
  <div class="container">
    <div class="header">
      <h1>🎯 OpticFlow</h1>
    </div>
    <div class="content">
      <h2>Halo %s,</h2>
      
      <p>Terima kasih telah menggunakan OpticFlow untuk mengelola toko optik Anda.</p>
      
      <div class="alert">
        <strong>⏰ Trial Anda akan berakhir dalam %d hari!</strong>
        <p style="margin: 10px 0 0 0; font-size: 14px;">
          Akses penuh ke semua fitur akan berakhir. Upgrade sekarang untuk terus menikmati:
        </p>
        <ul style="margin: 10px 0; padding-left: 20px;">
          <li>Multi-user access dengan RBAC</li>
          <li>POS Kasir lengkap</li>
          <li>Lab Tracking System</li>
          <li>Inventory Management</li>
          <li>Customer CRM</li>
          <li>Laporan & Analytics</li>
        </ul>
      </div>
      
      <p>Jangan sampai kehilangan semua data dan progress yang sudah Anda bangun!</p>
      
      <div style="text-align: center;">
        <a href="https://opticflow.app/pricing" class="button">Upgrade Sekarang →</a>
      </div>
      
      <p style="margin-top: 30px; font-size: 14px; color: #6b7280;">
        Butuh bantuan? Reply email ini atau hubungi support@opticflow.app
      </p>
    </div>
    <div class="footer">
      <p>© 2024 OpticFlow. All rights reserved.</p>
      <p>Powered by OpticFlow - Sistem Manajemen Toko Optik Modern</p>
    </div>
  </div>
</body>
</html>
`, tenantName, daysRemaining)

	return s.SendEmail(to, subject, html)
}

// SendTrialExpiredEmail sends trial expired notification
func (s *EmailService) SendTrialExpiredEmail(to, tenantName string) error {
	subject := "Trial OpticFlow Anda Telah Berakhir"

	html := fmt.Sprintf(`
<!DOCTYPE html>
<html>
<head>
  <meta charset="UTF-8">
  <style>
    body { font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, sans-serif; line-height: 1.6; color: #333; }
    .container { max-width: 600px; margin: 0 auto; padding: 20px; }
    .header { background: linear-gradient(135deg, #dc2626 0%, #991b1b 100%); color: white; padding: 30px; border-radius: 12px 12px 0 0; text-align: center; }
    .header h1 { margin: 0; font-size: 24px; }
    .content { background: #f9fafb; padding: 30px; border-radius: 0 0 12px 12px; }
    .alert { background: #fee2e2; border-left: 4px solid #dc2626; padding: 15px; margin: 20px 0; border-radius: 4px; }
    .button { display: inline-block; background: #dc2626; color: white; padding: 12px 30px; text-decoration: none; border-radius: 8px; font-weight: 600; margin-top: 20px; }
    .footer { text-align: center; padding: 20px; color: #6b7280; font-size: 14px; }
  </style>
</head>
<body>
  <div class="container">
    <div class="header">
      <h1>⚠️ OpticFlow</h1>
    </div>
    <div class="content">
      <h2>Halo %s,</h2>
      
      <div class="alert">
        <strong>Trial OpticFlow Anda telah berakhir.</strong>
        <p style="margin: 10px 0 0 0;">
          Akun Anda sekarang dalam mode <strong>View-Only</strong>. Anda masih bisa melihat data tetapi tidak dapat membuat atau mengedit data baru.
        </p>
      </div>
      
      <p>Upgrade sekarang untuk mendapatkan akses penuh kembali:</p>
      <ul style="margin: 15px 0; padding-left: 20px;">
        <li>✅ Buat order baru di POS</li>
        <li>✅ Kelola inventory (frames, lenses)</li>
        <li>✅ Update lab tracking</li>
        <li>✅ Tambah customer & prescription</li>
        <li>✅ Export laporan & reports</li>
      </ul>
      
      <div style="text-align: center;">
        <a href="https://opticflow.app/pricing" class="button">Upgrade Sekarang →</a>
      </div>
      
      <p style="margin-top: 30px; font-size: 14px; color: #6b7280;">
        Data Anda aman dan tersimpan. Upgrade kapan saja untuk mengakses kembali.
      </p>
    </div>
    <div class="footer">
      <p>© 2024 OpticFlow. All rights reserved.</p>
    </div>
  </div>
</body>
</html>
`, tenantName)

	return s.SendEmail(to, subject, html)
}

// SendWelcomeEmail sends welcome email after registration
func (s *EmailService) SendWelcomeEmail(to, tenantName, tenantSlug string) error {
	subject := "Selamat Datang di OpticFlow!"

	html := fmt.Sprintf(`
<!DOCTYPE html>
<html>
<head>
  <meta charset="UTF-8">
  <style>
    body { font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, sans-serif; line-height: 1.6; color: #333; }
    .container { max-width: 600px; margin: 0 auto; padding: 20px; }
    .header { background: linear-gradient(135deg, #0d9488 0%, #115e59 100%); color: white; padding: 30px; border-radius: 12px 12px 0 0; text-align: center; }
    .header h1 { margin: 0; font-size: 24px; }
    .content { background: #f9fafb; padding: 30px; border-radius: 0 0 12px 12px; }
    .feature { background: white; padding: 15px; margin: 10px 0; border-radius: 8px; border-left: 4px solid #0d9488; }
    .button { display: inline-block; background: #0d9488; color: white; padding: 12px 30px; text-decoration: none; border-radius: 8px; font-weight: 600; margin-top: 20px; }
    .footer { text-align: center; padding: 20px; color: #6b7280; font-size: 14px; }
  </style>
</head>
<body>
  <div class="container">
    <div class="header">
      <h1>🎉 Selamat Datang di OpticFlow!</h1>
    </div>
    <div class="content">
      <h2>Halo %s,</h2>
      
      <p>Terima kasih telah mendaftar di OpticFlow. Sistem manajemen toko optik modern Anda siap digunakan!</p>
      
      <h3 style="margin-top: 30px;">🚀 Fitur yang Tersedia:</h3>
      
      <div class="feature">
        <strong>💰 POS Kasir</strong>
        <p style="margin: 5px 0 0 0; font-size: 14px;">Transaksi cepat dengan support frame, lensa, dan prescription</p>
      </div>
      
      <div class="feature">
        <strong>🔬 Lab Tracking</strong>
        <p style="margin: 5px 0 0 0; font-size: 14px;">Lacak status order lab dari pending sampai siap ambil</p>
      </div>
      
      <div class="feature">
        <strong>📦 Inventory Management</strong>
        <p style="margin: 5px 0 0 0; font-size: 14px;">Kelola frames dan lenses dengan matrix SPH×CYL</p>
      </div>
      
      <div class="feature">
        <strong>👥 Customer CRM</strong>
        <p style="margin: 5px 0 0 0; font-size: 14px;">Database pelanggan dengan prescription history</p>
      </div>
      
      <div class="feature">
        <strong>👥 Multi-User RBAC</strong>
        <p style="margin: 5px 0 0 0; font-size: 14px;">Role-based access control untuk Owner, Manager, Kasir, Lab Tech</p>
      </div>
      
      <h3 style="margin-top: 30px;">🔗 Akses Toko Anda:</h3>
      <p style="background: white; padding: 15px; border-radius: 8px; font-family: monospace; font-size: 16px;">
        <strong>%s.opticflow.app</strong>
      </p>
      
      <div style="text-align: center;">
        <a href="https://%s.opticflow.app" class="button">Buka Toko Online →</a>
      </div>
      
      <p style="margin-top: 30px;">
        <strong>📧 Butuh bantuan?</strong><br>
        Reply email ini atau hubungi support@opticflow.app
      </p>
    </div>
    <div class="footer">
      <p>© 2024 OpticFlow. All rights reserved.</p>
      <p>Trial 14 hari • Bayar transfer bank • Cancel kapan saja</p>
    </div>
  </div>
</body>
</html>
`, tenantName, tenantSlug, tenantSlug)

	return s.SendEmail(to, subject, html)
}
