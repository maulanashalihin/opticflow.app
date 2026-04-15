/**
 * QR Code Generation Utility for Products
 * Generates QR codes for frame/lens products with POS scan URLs
 */

import QRCodeStyling from 'qr-code-styling';

/**
 * Product data interface for QR generation
 */
export interface QRProductData {
	id: number;
	name: string;
	price: number;
	type: 'frame' | 'lens';
}

/**
 * Generate QR code URL for POS scanning
 * Format: https://[tenant].opticflow.app/pos/scan/[product_id]
 */
export function generateQRUrl(productId: number): string {
	return `/pos/scan/${productId}`;
}

/**
 * Generate QR code data payload
 * Encodes: product ID + name + price for quick POS lookup
 */
export function generateQRData(product: QRProductData): string {
	const data = {
		id: product.id,
		name: product.name,
		price: product.price,
		type: product.type,
		url: generateQRUrl(product.id),
	};
	return JSON.stringify(data);
}

/**
 * QR Code styling options
 */
export interface QROptions {
	size?: number;
	margin?: number;
	color?: {
		dots: string;
		background: string;
	};
	image?: string;
}

/**
 * Default QR code options
 */
const DEFAULT_OPTIONS: QROptions = {
	size: 300,
	margin: 10,
	color: {
		dots: '#0d9488',
		background: '#ffffff',
	},
};

/**
 * Generate QR code as canvas element
 * Returns QRCodeStyling instance for further manipulation
 */
export function createQRCode(
	container: HTMLElement,
	data: string,
	options: QROptions = DEFAULT_OPTIONS
): QRCodeStyling {
	const qrCode = new QRCodeStyling({
		width: options.size,
		height: options.size,
		type: 'canvas',
		data: data,
		image: options.image,
		dotsOptions: {
			color: options.color?.dots || '#0d9488',
			type: 'rounded',
		},
		backgroundOptions: {
			color: options.color?.background || '#ffffff',
		},
		margin: options.margin || 10,
		cornersSquareOptions: {
			type: 'extra-rounded',
			color: options.color?.dots || '#0d9488',
		},
		cornersDotOptions: {
			type: 'square',
			color: options.color?.dots || '#0d9488',
		},
	});

	qrCode.append(container);
	return qrCode;
}

/**
 * Generate QR code and return as data URL (for printing/downloading)
 */
export async function generateQRAsDataURL(
	data: string,
	options: QROptions = DEFAULT_OPTIONS
): Promise<string> {
	const qrCode = new QRCodeStyling({
		width: options.size,
		height: options.size,
		type: 'canvas',
		data: data,
		image: options.image,
		dotsOptions: {
			color: options.color?.dots || '#0d9488',
			type: 'rounded',
		},
		backgroundOptions: {
			color: options.color?.background || '#ffffff',
		},
		margin: options.margin || 10,
		cornersSquareOptions: {
			type: 'extra-rounded',
			color: options.color?.dots || '#0d9488',
		},
		cornersDotOptions: {
			type: 'square',
			color: options.color?.dots || '#0d9488',
		},
	});

	return await qrCode.getRawData('png');
}

/**
 * Download QR code as PNG file
 */
export async function downloadQRCode(
	product: QRProductData,
	options: QROptions = DEFAULT_OPTIONS
): Promise<void> {
	const qrData = generateQRData(product);
	const qrCode = new QRCodeStyling({
		width: options.size,
		height: options.size,
		type: 'canvas',
		data: qrData,
		dotsOptions: {
			color: options.color?.dots || '#0d9488',
			type: 'rounded',
		},
		backgroundOptions: {
			color: options.color?.background || '#ffffff',
		},
		margin: options.margin || 10,
		cornersSquareOptions: {
			type: 'extra-rounded',
			color: options.color?.dots || '#0d9488',
		},
		cornersDotOptions: {
			type: 'square',
			color: options.color?.dots || '#0d9488',
		},
	});

	const fileName = `qr-${product.type}-${product.id}-${product.name.replace(/\s+/g, '-').toLowerCase()}.png`;
	await qrCode.download({ name: fileName, extension: 'png' });
}

/**
 * Print QR code labels on A4 sheet (21 labels per page - Avery standard)
 * Label size: 63.5mm x 38.1mm (Avery 3474 / L7163)
 */
export interface PrintLabelOptions {
	labelsPerPage?: number;
	labelWidth?: number;
	labelHeight?: number;
	marginTop?: number;
	marginLeft?: number;
	gapHorizontal?: number;
	gapVertical?: number;
}

const DEFAULT_PRINT_OPTIONS: PrintLabelOptions = {
	labelsPerPage: 21,
	labelWidth: 63.5,
	labelHeight: 38.1,
	marginTop: 15.5,
	marginLeft: 7,
	gapHorizontal: 2.5,
	gapVertical: 0,
};

/**
 * Generate print window for QR labels
 * Creates a new window with formatted labels for printing
 */
export function printQRLabels(
	products: QRProductData[],
	printOptions: PrintLabelOptions = DEFAULT_PRINT_OPTIONS
): void {
	const printWindow = window.open('', '_blank', 'width=800,height=600');
	if (!printWindow) {
		alert('Please allow popups to print QR labels');
		return;
	}

	const mmToPx = (mm: number) => Math.round(mm * 3.78);

	const labelWidthPx = mmToPx(printOptions.labelWidth!);
	const labelHeightPx = mmToPx(printOptions.labelHeight!);
	const marginTopPx = mmToPx(printOptions.marginTop!);
	const marginLeftPx = mmToPx(printOptions.marginLeft!);
	const gapHPx = mmToPx(printOptions.gapHorizontal!);
	const gapVPx = mmToPx(printOptions.gapVertical!);

	const a4WidthMm = 210;
	const usableWidthMm = a4WidthMm - (printOptions.marginLeft! * 2);
	const columns = Math.floor(
		(usableWidthMm + printOptions.gapHorizontal!) /
			(printOptions.labelWidth! + printOptions.gapHorizontal!)
	);

	const html = `
<!DOCTYPE html>
<html>
<head>
	<title>QR Labels - ${products.length} Products</title>
	<style>
		@page {
			size: A4;
			margin: 0;
		}
		body {
			margin: 0;
			padding: ${marginTopPx}px 0 0 ${marginLeftPx}px;
			font-family: Arial, sans-serif;
			font-size: 10px;
		}
		.label-sheet {
			width: ${mmToPx(a4WidthMm)}px;
			display: flex;
			flex-wrap: wrap;
			gap: ${gapVPx}px ${gapHPx}px;
		}
		.label {
			width: ${labelWidthPx}px;
			height: ${labelHeightPx}px;
			border: 1px dashed #ccc;
			padding: 4px;
			box-sizing: border-box;
			display: flex;
			flex-direction: column;
			align-items: center;
			justify-content: center;
			page-break-inside: avoid;
		}
		.label-qr {
			width: ${Math.min(labelWidthPx - 20, 80)}px;
			height: ${Math.min(labelHeightPx - 40, 80)}px;
			margin-bottom: 4px;
		}
		.label-name {
			font-weight: bold;
			text-align: center;
			overflow: hidden;
			text-overflow: ellipsis;
			white-space: nowrap;
			width: 100%;
			margin-bottom: 2px;
		}
		.label-price {
			text-align: center;
			color: #0d9488;
			font-weight: bold;
		}
		.label-id {
			text-align: center;
			color: #666;
			font-size: 8px;
			margin-top: 2px;
		}
		@media print {
			body {
				print-color-adjust: exact;
				-webkit-print-color-adjust: exact;
			}
			.label {
				border: none;
			}
		}
	</style>
</head>
<body>
	<div class="label-sheet" id="labels"></div>
	<script>
		const products = ${JSON.stringify(products)};
		const container = document.getElementById('labels');
		
		products.forEach((product, index) => {
			const label = document.createElement('div');
			label.className = 'label';
			
			const qrImg = document.createElement('img');
			qrImg.className = 'label-qr';
			qrImg.src = 'data:image/png;base64,';
			
			const name = document.createElement('div');
			name.className = 'label-name';
			name.textContent = product.name;
			
			const price = document.createElement('div');
			price.className = 'label-price';
			price.textContent = 'Rp ' + product.price.toLocaleString('id-ID');
			
			const id = document.createElement('div');
			id.className = 'label-id';
			id.textContent = 'ID: ' + product.id;
			
			label.appendChild(qrImg);
			label.appendChild(name);
			label.appendChild(price);
			label.appendChild(id);
			container.appendChild(label);
			
			// Generate QR for this product
			fetch('/api/qr/generate', {
				method: 'POST',
				headers: { 'Content-Type': 'application/json' },
				body: JSON.stringify({
					id: product.id,
					name: product.name,
					price: product.price,
					type: product.type
				})
			})
			.then(res => res.blob())
			.then(blob => {
				const reader = new FileReader();
				reader.onloadend = () => {
					qrImg.src = reader.result;
				};
				reader.readAsDataURL(blob);
			});
		});
		
		// Auto-print after QR codes are generated
		setTimeout(() => {
			window.print();
			window.close();
		}, 2000);
	</script>
</body>
</html>
	`;

	printWindow.document.write(html);
	printWindow.document.close();
}

/**
 * Format product name for QR display
 */
export function formatProductName(product: QRProductData): string {
	return `${product.name}`;
}

/**
 * Format price for QR display
 */
export function formatProductPrice(price: number): string {
	return `Rp ${price.toLocaleString('id-ID')}`;
}
