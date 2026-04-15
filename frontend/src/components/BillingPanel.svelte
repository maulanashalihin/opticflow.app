<script lang="ts">
    import { Printer, ChevronRight } from "lucide-svelte";

    let paymentType = $state<"dp" | "lunas">("dp");
    let paymentMethod = $state<"tunai" | "qris" | "transfer">("qris");
    let dpAmount = $state(1000000);
    let notes = $state("");

    // Placeholder billing data — will be replaced with real data from props/store
    let subtotal = $state(1850000);
    let itemCount = $state(2);
    let discount = $state(50000);
    let total = $derived(subtotal - discount);
    let remaining = $derived(total - dpAmount);

    function formatRupiah(amount: number): string {
        return "Rp " + amount.toLocaleString("id-ID");
    }
</script>

<aside
    class="w-80 lg:w-96 bg-white dark:bg-slate-900 border-l border-slate-200 dark:border-slate-800 shadow-[-4px_0_15px_rgba(0,0,0,0.02)] flex flex-col z-20"
>
    <!-- Header -->
    <div
        class="h-16 flex items-center border-b border-slate-200 dark:border-slate-800 bg-slate-50 dark:bg-slate-800/50"
    >
        <div
            class="w-full h-full flex items-center justify-center font-bold text-teal-700 dark:text-teal-400 bg-white dark:bg-slate-900 border-b-2 border-teal-600"
        >
            Tagihan
        </div>
    </div>

    <!-- Scrollable Content -->
    <div class="flex-1 overflow-y-auto p-6 flex flex-col gap-6">
        <!-- Totals -->
        <div class="space-y-3">
            <div class="flex justify-between text-sm text-slate-600 dark:text-slate-400">
                <span>Subtotal ({itemCount} Item)</span>
                <span class="font-medium">{formatRupiah(subtotal)}</span>
            </div>
            <div class="flex justify-between text-sm text-slate-600 dark:text-slate-400">
                <span>Diskon Manual</span>
                <span
                    class="font-medium text-red-500 cursor-pointer border-b border-dashed border-red-300 dark:border-red-400"
                    >- {formatRupiah(discount)}</span
                >
            </div>
            <hr class="border-slate-200 dark:border-slate-700" />
            <div class="flex justify-between items-end">
                <span class="text-sm font-bold text-slate-900 dark:text-white"
                    >Total Harga</span
                >
                <span
                    class="text-2xl font-extrabold text-teal-600 dark:text-teal-400 tracking-tight"
                    >{formatRupiah(total)}</span
                >
            </div>
        </div>

        <!-- Payment Type -->
        <div
            class="bg-slate-50 dark:bg-slate-800/50 rounded-xl p-4 border border-slate-200 dark:border-slate-700"
        >
            <h3
                class="text-xs font-bold text-slate-500 dark:text-slate-400 uppercase tracking-wide mb-3"
            >
                Tipe Pembayaran
            </h3>

            <div
                class="flex p-1 bg-slate-200/70 dark:bg-slate-700/50 rounded-lg mb-4"
            >
                <button
                    onclick={() => (paymentType = "dp")}
                    class="flex-1 py-1.5 text-sm font-semibold rounded-md transition {paymentType ===
                    'dp'
                        ? 'bg-white dark:bg-slate-900 text-slate-900 dark:text-white shadow-sm'
                        : 'text-slate-500 dark:text-slate-400 hover:text-slate-700 dark:hover:text-slate-300'}"
                >
                    DP (Sebagian)
                </button>
                <button
                    onclick={() => (paymentType = "lunas")}
                    class="flex-1 py-1.5 text-sm font-semibold rounded-md transition {paymentType ===
                    'lunas'
                        ? 'bg-white dark:bg-slate-900 text-slate-900 dark:text-white shadow-sm'
                        : 'text-slate-500 dark:text-slate-400 hover:text-slate-700 dark:hover:text-slate-300'}"
                >
                    Lunas
                </button>
            </div>

            {#if paymentType === "dp"}
                <div class="space-y-4">
                    <div>
                        <label
                            class="text-xs font-bold text-slate-700 dark:text-slate-300 mb-1 block"
                            >Uang Muka (DP) Dibayar</label
                        >
                        <div class="relative">
                            <span
                                class="absolute left-3 top-1/2 -translate-y-1/2 text-sm font-bold text-slate-400"
                                >Rp</span
                            >
                            <input
                                type="number"
                                bind:value={dpAmount}
                                class="w-full pl-10 pr-3 py-2.5 bg-white dark:bg-slate-900 border border-slate-300 dark:border-slate-600 rounded-lg font-bold text-slate-900 dark:text-white focus:border-teal-500 focus:ring-2 focus:ring-teal-500/20 outline-none transition"
                            />
                        </div>
                    </div>

                    <div
                        class="flex justify-between items-center p-3 bg-amber-50 dark:bg-amber-900/20 border border-amber-200 dark:border-amber-800 rounded-lg"
                    >
                        <span class="text-sm font-semibold text-amber-800 dark:text-amber-300"
                            >Sisa Tagihan</span
                        >
                        <span class="font-bold text-amber-700 dark:text-amber-400"
                            >{formatRupiah(remaining)}</span
                        >
                    </div>

                    <div>
                        <label
                            class="text-xs font-bold text-slate-700 dark:text-slate-300 mb-2 block"
                            >Metode DP</label
                        >
                        <div class="grid grid-cols-3 gap-2">
                            <button
                                onclick={() => (paymentMethod = "tunai")}
                                class="py-2 rounded-lg text-xs font-semibold transition {paymentMethod ===
                                'tunai'
                                    ? 'border-2 border-teal-500 bg-teal-50 dark:bg-teal-500/10 text-teal-700 dark:text-teal-400 font-bold'
                                    : 'border border-slate-200 dark:border-slate-600 bg-white dark:bg-slate-800 text-slate-600 dark:text-slate-400 hover:border-teal-500 hover:text-teal-600 dark:hover:text-teal-400'}"
                            >
                                Tunai
                            </button>
                            <button
                                onclick={() => (paymentMethod = "qris")}
                                class="py-2 rounded-lg text-xs font-semibold transition {paymentMethod ===
                                'qris'
                                    ? 'border-2 border-teal-500 bg-teal-50 dark:bg-teal-500/10 text-teal-700 dark:text-teal-400 font-bold'
                                    : 'border border-slate-200 dark:border-slate-600 bg-white dark:bg-slate-800 text-slate-600 dark:text-slate-400 hover:border-teal-500 hover:text-teal-600 dark:hover:text-teal-400'}"
                            >
                                QRIS
                            </button>
                            <button
                                onclick={() => (paymentMethod = "transfer")}
                                class="py-2 rounded-lg text-xs font-semibold transition {paymentMethod ===
                                'transfer'
                                    ? 'border-2 border-teal-500 bg-teal-50 dark:bg-teal-500/10 text-teal-700 dark:text-teal-400 font-bold'
                                    : 'border border-slate-200 dark:border-slate-600 bg-white dark:bg-slate-800 text-slate-600 dark:text-slate-400 hover:border-teal-500 hover:text-teal-600 dark:hover:text-teal-400'}"
                            >
                                Transfer
                            </button>
                        </div>
                    </div>
                </div>
            {:else}
                <div>
                    <label
                        class="text-xs font-bold text-slate-700 dark:text-slate-300 mb-2 block"
                        >Metode Pembayaran</label
                    >
                    <div class="grid grid-cols-3 gap-2">
                        <button
                            onclick={() => (paymentMethod = "tunai")}
                            class="py-2 rounded-lg text-xs font-semibold transition {paymentMethod ===
                            'tunai'
                                ? 'border-2 border-teal-500 bg-teal-50 dark:bg-teal-500/10 text-teal-700 dark:text-teal-400 font-bold'
                                : 'border border-slate-200 dark:border-slate-600 bg-white dark:bg-slate-800 text-slate-600 dark:text-slate-400 hover:border-teal-500 hover:text-teal-600 dark:hover:text-teal-400'}"
                        >
                            Tunai
                        </button>
                        <button
                            onclick={() => (paymentMethod = "qris")}
                            class="py-2 rounded-lg text-xs font-semibold transition {paymentMethod ===
                            'qris'
                                ? 'border-2 border-teal-500 bg-teal-50 dark:bg-teal-500/10 text-teal-700 dark:text-teal-400 font-bold'
                                : 'border border-slate-200 dark:border-slate-600 bg-white dark:bg-slate-800 text-slate-600 dark:text-slate-400 hover:border-teal-500 hover:text-teal-600 dark:hover:text-teal-400'}"
                        >
                            QRIS
                        </button>
                        <button
                            onclick={() => (paymentMethod = "transfer")}
                            class="py-2 rounded-lg text-xs font-semibold transition {paymentMethod ===
                            'transfer'
                                ? 'border-2 border-teal-500 bg-teal-50 dark:bg-teal-500/10 text-teal-700 dark:text-teal-400 font-bold'
                                : 'border border-slate-200 dark:border-slate-600 bg-white dark:bg-slate-800 text-slate-600 dark:text-slate-400 hover:border-teal-500 hover:text-teal-600 dark:hover:text-teal-400'}"
                        >
                            Transfer
                        </button>
                    </div>
                </div>
            {/if}
        </div>

        <!-- Notes -->
        <div>
            <label
                class="text-xs font-bold text-slate-500 dark:text-slate-400 uppercase tracking-wide block mb-1"
                >Catatan Lab / Kasir</label
            >
            <textarea
                bind:value={notes}
                rows="2"
                placeholder="Cth: Lensa difaset tipis ya..."
                class="w-full p-3 bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-600 rounded-lg text-sm focus:border-teal-500 focus:ring-2 focus:ring-teal-500/20 outline-none transition resize-none dark:text-white"
            ></textarea>
        </div>
    </div>

    <!-- Action Buttons -->
    <div
        class="p-4 border-t border-slate-200 dark:border-slate-800 bg-white dark:bg-slate-900 grid grid-cols-4 gap-3"
    >
        <button
            class="col-span-1 py-4 flex flex-col items-center justify-center bg-slate-100 dark:bg-slate-800 hover:bg-slate-200 dark:hover:bg-slate-700 rounded-xl text-slate-600 dark:text-slate-400 transition"
        >
            <Printer class="w-5 h-5 mb-1" />
            <span class="text-[10px] font-bold">Struk</span>
        </button>
        <button
            class="col-span-3 py-4 bg-teal-600 hover:bg-teal-700 text-white rounded-xl font-bold text-lg shadow-lg shadow-teal-500/30 transition flex justify-center items-center gap-2"
        >
            Simpan & Masuk Lab
            <ChevronRight class="w-5 h-5" />
        </button>
    </div>
</aside>