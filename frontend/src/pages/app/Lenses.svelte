<script lang="ts">
    import { router } from "@inertiajs/svelte";
    import { fly } from "svelte/transition";
    import {
        Search,
        Plus,
        Aperture,
        Trash2,
        ChevronRight,
        X,
        QrCode,
        Printer,
        Download,
    } from "lucide-svelte";
    import { getCsrfToken } from "@/lib/utils/helpers";
    import {
        generateQRData,
        createQRCode,
        downloadQRCode,
        printQRLabels,
        type QRProductData,
    } from "@/lib/utils/barcode";

    interface Lens {
        id: number;
        brand: string;
        lens_type: string;
        base_price: number;
        created_at: string;
    }

    interface Props {
        lenses?: Lens[];
        search?: string;
    }

    let { lenses = [], search = "" }: Props = $props();

    let searchQuery = $state(search ?? "");
    let showAddModal = $state(false);
    let showQRModal = $state<Lens | null>(null);
    let isSubmitting = $state(false);
    let newLens = $state({
        brand: "",
        lens_type: "",
        base_price: 0,
    });
    let qrContainer = $state<HTMLElement | null>(null);
    let qrCodeInstance = $state<any>(null);

    $effect(() => {
        if (showQRModal && qrContainer) {
            const qrData = generateQRData({
                id: showQRModal.id,
                name: `${showQRModal.brand} ${showQRModal.lens_type}`,
                price: showQRModal.base_price,
                type: 'lens',
            });
            qrCodeInstance = createQRCode(qrContainer, qrData);
        }
    });

    function handleSearch() {
        router.visit(`/app/lenses?search=${encodeURIComponent(searchQuery)}`, {
            preserveState: true,
            preserveScroll: true,
        });
    }

    function clearSearch() {
        searchQuery = "";
        router.visit("/app/lenses", {
            preserveState: true,
            preserveScroll: true,
        });
    }

    function openAddModal() {
        showAddModal = true;
        newLens = { brand: "", lens_type: "", base_price: 0 };
    }

    function closeAddModal() {
        showAddModal = false;
    }

    async function handleAddLens(e: Event) {
        e.preventDefault();
        if (!newLens.brand.trim()) return;

        isSubmitting = true;
        try {
            const response = await fetch("/app/lenses", {
                method: "POST",
                headers: {
                    "Content-Type": "application/json",
                    "X-CSRF-Token": getCsrfToken() || "",
                },
                body: JSON.stringify(newLens),
            });

            if (response.ok) {
                showAddModal = false;
                router.visit("/app/lenses");
            } else {
                const data = await response.json();
                alert(data.error || "Gagal menambah lensa");
            }
        } catch (err) {
            console.error("Failed to create lens:", err);
            alert("Gagal menambah lensa");
        } finally {
            isSubmitting = false;
        }
    }

    async function handleDelete(lens: Lens) {
        if (!confirm(`Hapus lensa ${lens.brand} ${lens.lens_type}?`)) return;

        try {
            const response = await fetch(`/app/lenses/${lens.id}`, {
                method: "DELETE",
                headers: { "X-CSRF-Token": getCsrfToken() || "" },
            });
            if (response.ok) {
                router.visit("/app/lenses");
            } else {
                const data = await response.json();
                alert(data.error || "Gagal menghapus lensa");
            }
        } catch (err) {
            console.error("Failed to delete lens:", err);
            alert("Gagal menghapus lensa");
        }
    }

    function formatRupiah(amount: number): string {
        return "Rp " + amount.toLocaleString("id-ID");
    }

    function openQRModal(lens: Lens) {
        showQRModal = lens;
    }

    function closeQRModal() {
        showQRModal = null;
        qrCodeInstance = null;
    }

    function handleDownloadQR(lens: Lens) {
        const qrData: QRProductData = {
            id: lens.id,
            name: `${lens.brand} ${lens.lens_type}`,
            price: lens.base_price,
            type: 'lens',
        };
        downloadQRCode(qrData);
    }

    function handlePrintQR(lens: Lens) {
        const qrData: QRProductData = {
            id: lens.id,
            name: `${lens.brand} ${lens.lens_type}`,
            price: lens.base_price,
            type: 'lens',
        };
        printQRLabels([qrData]);
    }
</script>

<svelte:window onkeydown={(e) => { if (e.key === 'Escape' && showAddModal) closeAddModal(); }} />

<div class="flex h-full">
    <div class="flex-1 p-6 overflow-y-auto">
        <div class="flex items-center justify-between mb-6">
            <div>
                <h1 class="text-2xl font-bold text-slate-800 dark:text-white">Data Lensa</h1>
                <p class="text-sm text-slate-500 dark:text-slate-400 mt-1">
                    {lenses.length} tipe lensa terdaftar
                </p>
            </div>
            <button
                onclick={openAddModal}
                class="flex items-center gap-2 px-4 py-2.5 bg-teal-600 hover:bg-teal-700 text-white rounded-xl font-semibold text-sm shadow-lg shadow-teal-500/25 transition-all"
            >
                <Plus class="w-4 h-4" />
                Tambah Lensa
            </button>
        </div>

        <div class="relative mb-6" in:fly={{ y: 10, duration: 300 }}>
            <Search class="absolute left-4 top-1/2 -translate-y-1/2 w-5 h-5 text-slate-400" />
            <input
                type="text"
                bind:value={searchQuery}
                onkeydown={(e) => { if (e.key === 'Enter') handleSearch(); }}
                placeholder="Cari brand atau tipe lensa..."
                class="w-full pl-12 pr-12 py-3 bg-white dark:bg-slate-800 border border-slate-200 dark:border-slate-700 rounded-2xl text-sm text-slate-800 dark:text-white focus:border-teal-500 focus:ring-2 focus:ring-teal-500/20 outline-none transition shadow-sm"
            />
            {#if searchQuery}
                <button
                    onclick={clearSearch}
                    class="absolute right-4 top-1/2 -translate-y-1/2 text-slate-400 hover:text-slate-600 dark:hover:text-slate-300 transition"
                >
                    <X class="w-4 h-4" />
                </button>
            {/if}
        </div>

        {#if lenses.length === 0}
            <div class="text-center py-16" in:fly={{ y: 20, duration: 400 }}>
                <div class="w-20 h-20 bg-slate-100 dark:bg-slate-800 rounded-2xl flex items-center justify-center mx-auto mb-4">
                    <Aperture class="w-10 h-10 text-slate-300 dark:text-slate-600" />
                </div>
                <h3 class="text-lg font-semibold text-slate-700 dark:text-slate-300 mb-2">
                    {search ? 'Tidak ada hasil' : 'Belum ada lensa'}
                </h3>
                <p class="text-sm text-slate-500 dark:text-slate-400">
                    {search ? 'Coba kata kunci lain' : 'Tambahkan tipe lensa pertama Anda'}
                </p>
                {#if !search}
                    <button
                        onclick={openAddModal}
                        class="mt-4 inline-flex items-center gap-2 px-4 py-2 bg-teal-600 hover:bg-teal-700 text-white rounded-xl font-semibold text-sm transition"
                    >
                        <Plus class="w-4 h-4" />
                        Tambah Lensa
                    </button>
                {/if}
            </div>
        {:else}
            <div class="grid grid-cols-1 md:grid-cols-2 xl:grid-cols-3 gap-4">
                {#each lenses as lens, i (lens.id)}
                    <a
                        href="/app/lenses/{lens.id}/variants"
                        class="group bg-white dark:bg-slate-800 rounded-2xl border border-slate-200 dark:border-slate-700 p-5 hover:border-teal-300 dark:hover:border-teal-600 hover:shadow-lg hover:shadow-teal-500/5 transition-all cursor-pointer"
                        in:fly={{ y: 20, duration: 400, delay: i * 50 }}
                    >
                        <div class="flex items-start justify-between">
                            <div class="flex items-start gap-3">
                                <div class="w-12 h-12 bg-purple-50 dark:bg-purple-900/20 border border-purple-100 dark:border-purple-800 rounded-xl flex items-center justify-center shrink-0">
                                    <Aperture class="w-6 h-6 text-purple-600 dark:text-purple-400" />
                                </div>
                                <div class="min-w-0">
                                    <h3 class="font-bold text-slate-800 dark:text-white truncate group-hover:text-teal-600 dark:group-hover:text-teal-400 transition-colors">
                                        {lens.brand}
                                    </h3>
                                    <p class="text-sm text-slate-500 dark:text-slate-400 truncate">{lens.lens_type}</p>
                                </div>
                            </div>
                            <div class="flex items-center gap-1">
                                <button
                                    onclick={(e) => { e.stopPropagation(); openQRModal(lens); }}
                                    class="p-1.5 rounded-lg text-slate-400 hover:text-teal-600 hover:bg-teal-50 dark:hover:bg-teal-900/20 transition"
                                    title="Generate QR"
                                >
                                    <QrCode class="w-4 h-4" />
                                </button>
                                <button
                                    onclick={(e) => { e.stopPropagation(); handleDelete(lens); }}
                                    class="p-1.5 rounded-lg text-slate-400 hover:text-red-500 hover:bg-red-50 dark:hover:bg-red-900/20 transition"
                                >
                                    <Trash2 class="w-4 h-4" />
                                </button>
                                <ChevronRight class="w-4 h-4 text-slate-400 group-hover:text-teal-500 transition" />
                            </div>
                        </div>

                        <div class="mt-4 pt-3 border-t border-slate-100 dark:border-slate-700 flex items-center justify-between">
                            <span class="text-lg font-bold text-teal-600 dark:text-teal-400">{formatRupiah(lens.base_price)}</span>
                            <span class="text-xs text-slate-400 dark:text-slate-500">Harga dasar</span>
                        </div>
                    </a>
                {/each}
            </div>
        {/if}
    </div>
</div>

{#if showAddModal}
    <div class="fixed inset-0 z-50 flex items-center justify-center p-4" in:fly={{ y: -10, duration: 200 }}>
        <div class="absolute inset-0 bg-black/50 backdrop-blur-sm" onclick={closeAddModal}></div>
        <div class="relative bg-white dark:bg-slate-800 rounded-2xl shadow-2xl border border-slate-200 dark:border-slate-700 w-full max-w-lg max-h-[90vh] overflow-y-auto">
            <div class="p-6">
                <div class="flex items-center justify-between mb-6">
                    <h2 class="text-xl font-bold text-slate-800 dark:text-white">Tambah Lensa Baru</h2>
                    <button onclick={closeAddModal} class="text-slate-400 hover:text-slate-600 dark:hover:text-slate-300 transition">
                        <X class="w-5 h-5" />
                    </button>
                </div>

                <form onsubmit={handleAddLens} class="space-y-4">
                    <div>
                        <label class="block text-sm font-semibold text-slate-700 dark:text-slate-300 mb-1.5">Brand *</label>
                        <input
                            type="text"
                            bind:value={newLens.brand}
                            required
                            placeholder="Cth: Essilor, Zeiss, Nikon"
                            class="w-full px-4 py-2.5 bg-slate-50 dark:bg-slate-700 border border-slate-200 dark:border-slate-600 rounded-xl text-sm text-slate-800 dark:text-white focus:border-teal-500 focus:ring-2 focus:ring-teal-500/20 outline-none transition"
                        />
                    </div>

                    <div>
                        <label class="block text-sm font-semibold text-slate-700 dark:text-slate-300 mb-1.5">Tipe Lensa</label>
                        <input
                            type="text"
                            bind:value={newLens.lens_type}
                            placeholder="Cth: Single Vision, Progressive, Bifocal"
                            class="w-full px-4 py-2.5 bg-slate-50 dark:bg-slate-700 border border-slate-200 dark:border-slate-600 rounded-xl text-sm text-slate-800 dark:text-white focus:border-teal-500 focus:ring-2 focus:ring-teal-500/20 outline-none transition"
                        />
                    </div>

                    <div>
                        <label class="block text-sm font-semibold text-slate-700 dark:text-slate-300 mb-1.5">Harga Dasar (Rp)</label>
                        <div class="relative">
                            <span class="absolute left-3 top-1/2 -translate-y-1/2 text-sm font-bold text-slate-400">Rp</span>
                            <input
                                type="number"
                                bind:value={newLens.base_price}
                                min="0"
                                placeholder="0"
                                class="w-full pl-10 pr-4 py-2.5 bg-slate-50 dark:bg-slate-700 border border-slate-200 dark:border-slate-600 rounded-xl text-sm text-slate-800 dark:text-white focus:border-teal-500 focus:ring-2 focus:ring-teal-500/20 outline-none transition"
                            />
                        </div>
                    </div>

                    <div class="flex gap-3 pt-4">
                        <button
                            type="button"
                            onclick={closeAddModal}
                            class="flex-1 py-2.5 border border-slate-200 dark:border-slate-600 text-slate-600 dark:text-slate-400 rounded-xl font-semibold text-sm hover:bg-slate-50 dark:hover:bg-slate-700 transition"
                        >
                            Batal
                        </button>
                        <button
                            type="submit"
                            disabled={isSubmitting || !newLens.brand.trim()}
                            class="flex-1 py-2.5 bg-teal-600 hover:bg-teal-700 disabled:opacity-50 disabled:cursor-not-allowed text-white rounded-xl font-semibold text-sm shadow-lg shadow-teal-500/25 transition"
                        >
                            {#if isSubmitting}
                                <div class="flex items-center justify-center gap-2">
                                    <div class="w-4 h-4 border-2 border-white border-t-transparent rounded-full animate-spin"></div>
                                    Menyimpan...
                                </div>
                            {:else}
                                Simpan Lensa
                            {/if}
                        </button>
                    </div>
                </form>
            </div>
        </div>
    </div>
{/if}

{#if showQRModal}
    <div class="fixed inset-0 z-50 flex items-center justify-center p-4" in:fly={{ y: -10, duration: 200 }}>
        <div class="absolute inset-0 bg-black/50 backdrop-blur-sm" onclick={closeQRModal}></div>
        <div class="relative bg-white dark:bg-slate-800 rounded-2xl shadow-2xl border border-slate-200 dark:border-slate-700 w-full max-w-md">
            <div class="p-6">
                <div class="flex items-center justify-between mb-6">
                    <h2 class="text-xl font-bold text-slate-800 dark:text-white">QR Code - {showQRModal.brand} {showQRModal.lens_type}</h2>
                    <button onclick={closeQRModal} class="text-slate-400 hover:text-slate-600 dark:hover:text-slate-300 transition">
                        <X class="w-5 h-5" />
                    </button>
                </div>

                <div class="flex flex-col items-center">
                    <div 
                        bind:this={qrContainer}
                        class="bg-white p-4 rounded-xl border border-slate-200 dark:border-slate-700 mb-6"
                    ></div>

                    <div class="text-center mb-6">
                        <p class="font-semibold text-slate-800 dark:text-white mb-1">
                            {showQRModal.brand} {showQRModal.lens_type}
                        </p>
                        <p class="text-lg font-bold text-teal-600 dark:text-teal-400">
                            {formatRupiah(showQRModal.base_price)}
                        </p>
                        <p class="text-xs text-slate-500 dark:text-slate-400 mt-2">
                            Scan untuk melihat detail produk di POS
                        </p>
                    </div>

                    <div class="flex gap-3 w-full">
                        <button
                            onclick={() => showQRModal && handlePrintQR(showQRModal)}
                            class="flex-1 flex items-center justify-center gap-2 py-2.5 border border-slate-200 dark:border-slate-600 text-slate-600 dark:text-slate-400 rounded-xl font-semibold text-sm hover:bg-slate-50 dark:hover:bg-slate-700 transition"
                        >
                            <Printer class="w-4 h-4" />
                            Print Label
                        </button>
                        <button
                            onclick={() => showQRModal && handleDownloadQR(showQRModal)}
                            class="flex-1 flex items-center justify-center gap-2 py-2.5 bg-teal-600 hover:bg-teal-700 text-white rounded-xl font-semibold text-sm shadow-lg shadow-teal-500/25 transition"
                        >
                            <Download class="w-4 h-4" />
                            Download PNG
                        </button>
                    </div>
                </div>
            </div>
        </div>
    </div>
{/if}