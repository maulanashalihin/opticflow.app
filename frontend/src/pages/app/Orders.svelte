<script lang="ts">
    import { page } from "@inertiajs/svelte";
    import { 
        Search, 
        FileText, 
        Download, 
        Printer, 
        MessageCircle,
        Clock,
        CheckCircle,
        AlertCircle,
        Package
    } from "lucide-svelte";
    import { getCsrfToken } from "@/lib/utils/helpers";
    import { openWhatsAppChat, generateReceiptMessage } from "@/lib/utils/whatsapp";

    interface Props {
        orders: Order[];
        status_filter: string;
        search_query: string;
    }

    interface Order {
        id: number;
        invoice_no: string;
        customer_name: string;
        customer_phone: string;
        final_total: number;
        payment_status: string;
        payment_method: string;
        lab_status: string;
        created_at: string;
    }

    let { orders = [], status_filter = "all", search_query = "" }: Props = $props();

    const statusOptions = [
        { value: "all", label: "Semua Order", color: "slate" },
        { value: "pending", label: "DP", color: "yellow" },
        { value: "lunas", label: "Lunas", color: "green" },
    ];

    const labStatusOptions: Record<string, string> = {
        "MENUNGGU_LAB": "Menunggu Lab",
        "PROSES_LAB": "Proses Lab",
        "SELESAI": "Selesai",
    };

    function getPaymentStatusBadgeClass(status: string): string {
        const statusClasses: Record<string, string> = {
            dp: "bg-yellow-100 text-yellow-800 dark:bg-yellow-900/30 dark:text-yellow-400",
            lunas: "bg-green-100 text-green-800 dark:bg-green-900/30 dark:text-green-400",
        };
        return statusClasses[status] || statusClasses.dp;
    }

    function formatDate(dateString: string): string {
        const date = new Date(dateString);
        return date.toLocaleDateString("id-ID", {
            day: "numeric",
            month: "short",
            year: "numeric",
            hour: "2-digit",
            minute: "2-digit",
        });
    }

    function formatRupiah(amount: number): string {
        return new Intl.NumberFormat("id-ID", {
            style: "currency",
            currency: "IDR",
            minimumFractionDigits: 0,
        }).format(amount);
    }

    function downloadInvoice(orderId: number) {
        window.open(`/app/invoices/${orderId}/download`, '_blank');
    }

    function printReceipt(orderId: number) {
        window.open(`/app/invoices/${orderId}/receipt`, '_blank');
    }

    function sendWhatsApp(order: Order) {
        const message = generateReceiptMessage({
            invoice_no: order.invoice_no,
            customer_name: order.customer_name,
            total: order.final_total,
            payment_method: order.payment_method,
            date: formatDate(order.created_at),
        });
        openWhatsAppChat(order.customer_phone, message);
    }

    function exportOrders() {
        const url = `/app/export/orders?status=${status_filter}&q=${encodeURIComponent(search_query)}`;
        window.open(url, '_blank');
    }
</script>

<svelte:head>
    <title>Order History - OpticFlow</title>
</svelte:head>

<div class="min-h-screen bg-gray-50 dark:bg-slate-900">
    <div class="bg-white dark:bg-slate-800 border-b border-gray-200 dark:border-slate-700">
        <div class="px-6 py-4 flex items-center justify-between">
            <div>
                <h1 class="text-2xl font-bold text-gray-900 dark:text-white">Riwayat Order</h1>
                <p class="mt-1 text-sm text-gray-500 dark:text-slate-400">
                    Kelola dan cetak invoice order Anda
                </p>
            </div>
            <button
                onclick={exportOrders}
                class="flex items-center gap-2 px-4 py-2.5 bg-green-600 hover:bg-green-700 text-white rounded-xl font-semibold text-sm shadow-lg shadow-green-500/25 transition-all"
            >
                <Download class="w-4 h-4" />
                Export Excel
            </button>
        </div>
    </div>

    <div class="p-6">
        <div class="mb-6">
            <div class="flex gap-2 overflow-x-auto pb-2">
                {#each statusOptions as option}
                    <a
                        href="/app/orders?status={option.value}&q={search_query}"
                        class="inline-flex items-center px-4 py-2 rounded-xl text-sm font-medium whitespace-nowrap transition-colors {status_filter === option.value
                            ? 'bg-teal-600 text-white'
                            : 'bg-white dark:bg-slate-800 text-gray-700 dark:text-slate-300 hover:bg-gray-50 dark:hover:bg-slate-700 border border-gray-200 dark:border-slate-700'}"
                    >
                        {option.label}
                    </a>
                {/each}
            </div>
        </div>

        <div class="mb-6">
            <form action="/app/orders" method="GET" class="relative">
                <input
                    type="hidden"
                    name="status"
                    value={status_filter}
                />
                <Search
                    class="absolute left-3 top-1/2 -translate-y-1/2 w-5 h-5 text-gray-400 dark:text-slate-500"
                />
                <input
                    type="text"
                    name="q"
                    value={search_query}
                    placeholder="Cari berdasarkan nomor invoice atau nama pelanggan..."
                    class="w-full pl-10 pr-4 py-3 rounded-xl border border-gray-200 dark:border-slate-700 bg-white dark:bg-slate-800 text-gray-900 dark:text-white placeholder-gray-400 dark:placeholder-slate-500 focus:outline-none focus:ring-2 focus:ring-teal-500 focus:border-transparent"
                />
            </form>
        </div>

        {#if orders.length === 0}
            <div class="text-center py-12">
                <FileText class="w-16 h-16 mx-auto text-gray-300 dark:text-slate-600 mb-4" />
                <h3 class="text-lg font-medium text-gray-900 dark:text-white mb-2">
                    Tidak ada order
                </h3>
                <p class="text-gray-500 dark:text-slate-400">
                    Belum ada order dengan filter yang dipilih
                </p>
            </div>
        {:else}
            <div class="grid gap-4">
                {#each orders as order}
                    <div
                        class="bg-white dark:bg-slate-800 rounded-2xl border border-gray-200 dark:border-slate-700 p-5 hover:shadow-lg hover:border-teal-300 dark:hover:border-teal-700 transition-all"
                    >
                        <div class="flex items-start justify-between">
                            <div class="flex-1">
                                <div class="flex items-center gap-3 mb-2">
                                    <span class="inline-flex items-center px-2.5 py-1 rounded-lg text-xs font-medium font-bold {getPaymentStatusBadgeClass(order.payment_status)}">
                                        {order.payment_status === 'dp' ? 'DP' : 'LUNAS'}
                                    </span>
                                    <span class="text-xs text-gray-500 dark:text-slate-400">
                                        {order.invoice_no}
                                    </span>
                                </div>
                                
                                <h3 class="text-base font-bold text-gray-900 dark:text-white mb-1">
                                    {order.customer_name || 'Pelanggan Umum'}
                                </h3>
                                
                                <div class="flex items-center gap-4 text-sm text-gray-500 dark:text-slate-400 mb-3">
                                    <span class="flex items-center gap-1">
                                        <Clock class="w-3.5 h-3.5" />
                                        {formatDate(order.created_at)}
                                    </span>
                                    <span>•</span>
                                    <span class="font-bold text-teal-600 dark:text-teal-400">
                                        {formatRupiah(order.final_total)}
                                    </span>
                                </div>

                                <div class="flex items-center gap-2 text-xs">
                                    <span class="px-2 py-1 bg-slate-100 dark:bg-slate-700 rounded text-slate-600 dark:text-slate-300">
                                        {order.payment_method}
                                    </span>
                                    <span class="px-2 py-1 bg-slate-100 dark:bg-slate-700 rounded text-slate-600 dark:text-slate-300">
                                        {labStatusOptions[order.lab_status] || order.lab_status}
                                    </span>
                                </div>
                            </div>

                            <div class="flex flex-col gap-2 ml-4">
                                <button
                                    onclick={() => downloadInvoice(order.id)}
                                    class="inline-flex items-center gap-1.5 px-3 py-2 bg-teal-600 hover:bg-teal-700 text-white rounded-lg text-xs font-semibold transition"
                                    title="Download Invoice PDF"
                                >
                                    <Download class="w-3.5 h-3.5" />
                                    PDF
                                </button>
                                <button
                                    onclick={() => printReceipt(order.id)}
                                    class="inline-flex items-center gap-1.5 px-3 py-2 bg-blue-600 hover:bg-blue-700 text-white rounded-lg text-xs font-semibold transition"
                                    title="Print Receipt"
                                >
                                    <Printer class="w-3.5 h-3.5" />
                                    Print
                                </button>
                                {#if order.customer_phone}
                                <button
                                    onclick={() => sendWhatsApp(order)}
                                    class="inline-flex items-center gap-1.5 px-3 py-2 bg-green-600 hover:bg-green-700 text-white rounded-lg text-xs font-semibold transition"
                                    title="Send via WhatsApp"
                                >
                                    <MessageCircle class="w-3.5 h-3.5" />
                                    WA
                                </button>
                                {/if}
                            </div>
                        </div>
                    </div>
                {/each}
            </div>
        {/if}
    </div>
</div>
