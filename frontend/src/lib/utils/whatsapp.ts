/**
 * WhatsApp Click-to-Chat helper
 * Generates wa.me links for tenant → customer communication
 */

/**
 * Format phone number for WhatsApp (remove +, spaces, dashes)
 */
export function formatPhoneForWhatsApp(phone: string): string {
	return phone.replace(/[\s\-\+]/g, '');
}

/**
 * Generate WhatsApp click-to-chat link
 */
export function createWhatsAppLink(phone: string, message: string): string {
	const formattedPhone = formatPhoneForWhatsApp(phone);
	const encodedMessage = encodeURIComponent(message);
	return `https://wa.me/${formattedPhone}?text=${encodedMessage}`;
}

/**
 * Open WhatsApp chat in new tab
 */
export function openWhatsAppChat(phone: string, message: string): void {
	const link = createWhatsAppLink(phone, message);
	window.open(link, '_blank');
}

/**
 * Generate receipt message for WhatsApp
 */
export function generateReceiptMessage(order: {
	invoice_no: string;
	customer_name: string;
	total: number;
	payment_method: string;
	date: string;
}): string {
	return `Terima kasih telah berbelanja di ${order.customer_name}!

📋 *INVOICE*
No: ${order.invoice_no}
Tanggal: ${order.date}

💰 *PEMBAYARAN*
Total: Rp ${order.total.toLocaleString('id-ID')}
Metode: ${order.payment_method}

Terima kasih atas kepercayaan Anda!
Jika ada pertanyaan, silakan hubungi kami.`;
}

/**
 * Generate lab status update message
 */
export function generateLabStatusMessage(order: {
	invoice_no: string;
	customer_name: string;
	status: string;
}): string {
	const statusLabels: Record<string, string> = {
		pending: 'Menunggu Lab',
		in_progress: 'Proses Lab',
		quality_check: 'Cek Kualitas',
		ready: 'Siap Ambil',
	};

	return `Halo ${order.customer_name}!

📋 *UPDATE STATUS ORDER*
No: ${order.invoice_no}
Status: ${statusLabels[order.status] || order.status}

Terima kasih atas kesabaran Anda.`;
}

/**
 * Generate payment reminder message
 */
export function generatePaymentReminderMessage(order: {
	invoice_no: string;
	customer_name: string;
	remaining: number;
}): string {
	return `Halo ${order.customer_name}!

📋 *PENGINGAT PEMBAYARAN*
No: ${order.invoice_no}
Sisa yang harus dibayar: Rp ${order.remaining.toLocaleString('id-ID')}

Silakan segera melakukan pembayaran.
Terima kasih!`;
}
