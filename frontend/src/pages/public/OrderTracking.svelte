<script lang="ts">
    import { Clock, Package, CheckCircle, AlertCircle, Phone, Calendar, DollarSign, MessageCircle } from "lucide-svelte";

    interface Props {
        order: TrackingOrder;
    }

    interface TrackingOrder {
        id: number;
        invoice_no: string;
        customer_name: string;
        customer_phone_partial: string;
        lab_status: string;
        total_amount: number;
        discount: number;
        final_total: number;
        payment_status: string;
        notes: string;
        created_at: string;
        updated_at: string;
        items: OrderItem[];
    }

    interface OrderItem {
        id: number;
        type: string;
        name: string;
        variant: string;
        quantity: number;
        price: number;
    }

    let { order }: Props = $props();

    const statusFlow = [
        { value: "pending", label: "Menunggu Lab", icon: Clock },
        { value: "in_progress", label: "Proses Lab", icon: Package },
        { value: "quality_check", label: "Cek Kualitas", icon: AlertCircle },
        { value: "ready", label: "Siap Ambil", icon: CheckCircle },
    ];

    function getCurrentStatusIndex(): number {
        return statusFlow.findIndex(s => s.value === order.lab_status);
    }

    function getStatusBadgeClass(status: string): string {
        const classes: Record<string, string> = {
            pending: "bg-yellow-100 text-yellow-800 dark:bg-yellow-900/30 dark:text-yellow-400",
            in_progress: "bg-blue-100 text-blue-800 dark:bg-blue-900/30 dark:text-blue-400",
            quality_check: "bg-purple-100 text-purple-800 dark:bg-purple-900/30 dark:text-purple-400",
            ready: "bg-green-100 text-green-800 dark:bg-green-900/30 dark:text-green-400",
        };
        return classes[status] || classes.pending;
    }

    function formatDate(dateString: string): string {
        const date = new Date(dateString);
        return date.toLocaleDateString("id-ID", {
            weekday: "long",
            day: "numeric",
            month: "long",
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

    function formatItemType(type: string): string {
        const types: Record<string, string> = {
            frame: "Frame",
            lens: "Lensa",
            service: "Layanan",
        };
        return types[type] || type;
    }

    function getWhatsAppLink(): string {
        const phone = "6281234567890";
        const message = `Halo, saya ingin menanyakan tentang order ${order.invoice_no}`;
        return `https://wa.me/${phone}?text=${encodeURIComponent(message)}`;
    }
</script>

<svelte:head>
    <title>{order.invoice_no} - Tracking Order | OpticFlow</title>
</svelte:head>

<div class="min-h-screen bg-gradient-to-br from-teal-50 via-white to-blue-50 dark:from-slate-900 dark:via-slate-800 dark:to-teal-900">
    <div class="bg-white/80 dark:bg-slate-800/80 backdrop-blur-sm border-b border-gray-200 dark:border-slate-700">
        <div class="px-6 py-4 max-w-6xl mx-auto">
            <div class="flex items-center justify-between">
                <div>
                    <h1 class="text-2xl font-bold text-gray-900 dark:text-white">
                        {order.invoice_no}
                    </h1>
                    <p class="text-sm text-gray-500 dark:text-slate-400 mt-1">
                        Tracking Order OpticFlow
                    </p>
                </div>
                <a
                    href={getWhatsAppLink()}
                    target="_blank"
                    rel="noopener noreferrer"
                    class="inline-flex items-center px-4 py-2 bg-green-600 hover:bg-green-700 text-white rounded-xl text-sm font-medium transition-colors"
                >
                    <MessageCircle class="w-4 h-4 mr-2" />
                    Hubungi Kami
                </a>
            </div>
        </div>
    </div>

    <div class="p-6 max-w-6xl mx-auto">
        <div class="grid gap-6 md:grid-cols-2 lg:grid-cols-3">
            <div class="lg:col-span-3">
                <div class="bg-white dark:bg-slate-800 rounded-2xl border border-gray-200 dark:border-slate-700 p-6 shadow-sm">
                    <h2 class="text-lg font-semibold text-gray-900 dark:text-white mb-4">
                        Status Order
                    </h2>
                    <div class="flex items-center justify-between">
                        {#each statusFlow as status, index}
                            {@const StatusIcon = status.icon}
                            {@const isActive = index <= getCurrentStatusIndex()}
                            {@const isCurrent = index === getCurrentStatusIndex()}
                            <div class="flex-1 flex items-center">
                                <div class="flex flex-col items-center">
                                    <div
                                        class="w-12 h-12 rounded-full flex items-center justify-center transition-colors {isActive
                                            ? 'bg-teal-600 text-white'
                                            : 'bg-gray-200 dark:bg-slate-700 text-gray-400 dark:text-slate-500'}"
                                    >
                                        <StatusIcon class="w-6 h-6" />
                                    </div>
                                    <span class="text-xs font-medium mt-2 text-center {isActive
                                        ? 'text-teal-600 dark:text-teal-400'
                                        : 'text-gray-500 dark:text-slate-500'}">
                                        {status.label}
                                    </span>
                                </div>
                                {#if index < statusFlow.length - 1}
                                    <div class="flex-1 h-1 mx-4 {index < getCurrentStatusIndex()
                                        ? 'bg-teal-600'
                                        : 'bg-gray-200 dark:bg-slate-700'}" />
                                {/if}
                            </div>
                        {/each}
                    </div>
                </div>
            </div>

            <div class="bg-white dark:bg-slate-800 rounded-2xl border border-gray-200 dark:border-slate-700 p-6 shadow-sm">
                <h2 class="text-lg font-semibold text-gray-900 dark:text-white mb-4 flex items-center">
                    <Calendar class="w-5 h-5 mr-2" />
                    Informasi Pelanggan
                </h2>
                <div class="space-y-3">
                    <div>
                        <p class="text-sm text-gray-500 dark:text-slate-400">Nama</p>
                        <p class="text-base font-medium text-gray-900 dark:text-white">
                            {order.customer_name}
                        </p>
                    </div>
                    <div>
                        <p class="text-sm text-gray-500 dark:text-slate-400">Telepon</p>
                        <p class="text-base font-medium text-gray-900 dark:text-white flex items-center">
                            <Phone class="w-4 h-4 mr-1.5" />
                            {order.customer_phone_partial}
                        </p>
                    </div>
                    <div>
                        <p class="text-sm text-gray-500 dark:text-slate-400">Tanggal Order</p>
                        <p class="text-base font-medium text-gray-900 dark:text-white">
                            {formatDate(order.created_at)}
                        </p>
                    </div>
                </div>
            </div>

            <div class="bg-white dark:bg-slate-800 rounded-2xl border border-gray-200 dark:border-slate-700 p-6 shadow-sm">
                <h2 class="text-lg font-semibold text-gray-900 dark:text-white mb-4 flex items-center">
                    <DollarSign class="w-5 h-5 mr-2" />
                    Informasi Pembayaran
                </h2>
                <div class="space-y-3">
                    <div>
                        <p class="text-sm text-gray-500 dark:text-slate-400">Status Pembayaran</p>
                        <p class="text-base font-medium capitalize text-gray-900 dark:text-white">
                            {order.payment_status}
                        </p>
                    </div>
                    <div>
                        <p class="text-sm text-gray-500 dark:text-slate-400">Total</p>
                        <p class="text-base font-bold text-teal-600 dark:text-teal-400">
                            {formatRupiah(order.final_total)}
                        </p>
                    </div>
                </div>
            </div>

            <div class="lg:col-span-3">
                <div class="bg-white dark:bg-slate-800 rounded-2xl border border-gray-200 dark:border-slate-700 p-6 shadow-sm">
                    <h2 class="text-lg font-semibold text-gray-900 dark:text-white mb-4">
                        Item Order
                    </h2>
                    <div class="overflow-x-auto">
                        <table class="w-full">
                            <thead>
                                <tr class="border-b border-gray-200 dark:border-slate-700">
                                    <th class="text-left py-3 px-4 text-sm font-medium text-gray-500 dark:text-slate-400">
                                        Item
                                    </th>
                                    <th class="text-left py-3 px-4 text-sm font-medium text-gray-500 dark:text-slate-400">
                                        Tipe
                                    </th>
                                    <th class="text-left py-3 px-4 text-sm font-medium text-gray-500 dark:text-slate-400">
                                        Varian
                                    </th>
                                    <th class="text-right py-3 px-4 text-sm font-medium text-gray-500 dark:text-slate-400">
                                        Qty
                                    </th>
                                    <th class="text-right py-3 px-4 text-sm font-medium text-gray-500 dark:text-slate-400">
                                        Harga
                                    </th>
                                    <th class="text-right py-3 px-4 text-sm font-medium text-gray-500 dark:text-slate-400">
                                        Subtotal
                                    </th>
                                </tr>
                            </thead>
                            <tbody>
                                {#each order.items as item}
                                    <tr class="border-b border-gray-100 dark:border-slate-700/50">
                                        <td class="py-3 px-4 text-sm font-medium text-gray-900 dark:text-white">
                                            {item.name}
                                        </td>
                                        <td class="py-3 px-4 text-sm text-gray-600 dark:text-slate-400">
                                            {formatItemType(item.type)}
                                        </td>
                                        <td class="py-3 px-4 text-sm text-gray-600 dark:text-slate-400">
                                            {item.variant || '-'}
                                        </td>
                                        <td class="py-3 px-4 text-sm text-gray-600 dark:text-slate-400 text-right">
                                            {item.quantity}
                                        </td>
                                        <td class="py-3 px-4 text-sm text-gray-600 dark:text-slate-400 text-right">
                                            {formatRupiah(item.price)}
                                        </td>
                                        <td class="py-3 px-4 text-sm font-semibold text-gray-900 dark:text-white text-right">
                                            {formatRupiah(item.price * item.quantity)}
                                        </td>
                                    </tr>
                                {/each}
                            </tbody>
                            <tfoot>
                                {#if order.discount > 0}
                                    <tr>
                                        <td colspan="4" class="pt-2 px-4 text-right text-sm font-medium text-gray-500 dark:text-slate-400">
                                            Diskon
                                        </td>
                                        <td class="pt-2 px-4 text-right text-sm font-semibold text-red-600 dark:text-red-400">
                                            -{formatRupiah(order.discount)}
                                        </td>
                                    </tr>
                                {/if}
                                <tr>
                                    <td colspan="4" class="pt-4 px-4 text-right text-base font-bold text-gray-900 dark:text-white">
                                        Total
                                    </td>
                                    <td class="pt-4 px-4 text-right text-base font-bold text-teal-600 dark:text-teal-400">
                                        {formatRupiah(order.final_total)}
                                    </td>
                                </tr>
                            </tfoot>
                        </table>
                    </div>
                </div>
            </div>

            {#if order.notes}
                <div class="lg:col-span-3">
                    <div class="bg-white dark:bg-slate-800 rounded-2xl border border-gray-200 dark:border-slate-700 p-6 shadow-sm">
                        <h2 class="text-lg font-semibold text-gray-900 dark:text-white mb-2">
                            Catatan
                        </h2>
                        <p class="text-gray-600 dark:text-slate-400 whitespace-pre-wrap">
                            {order.notes}
                        </p>
                    </div>
                </div>
            {/if}
        </div>

        <div class="mt-8 text-center">
            <p class="text-sm text-gray-500 dark:text-slate-400">
                Butuh bantuan? 
                <a href={getWhatsAppLink()} target="_blank" rel="noopener noreferrer" class="text-teal-600 dark:text-teal-400 hover:underline font-medium">
                    Hubungi kami via WhatsApp
                </a>
            </p>
        </div>
    </div>
</div>
