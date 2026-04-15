<script lang="ts">
    import { router } from "@inertiajs/svelte";
    import { fly } from "svelte/transition";
    import { onMount } from "svelte";
    import {
        Search,
        Plus,
        Glasses,
        Trash2,
        Pencil,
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

    interface Frame {
        id: number;
        brand: string;
        model: string;
        color: string;
        price: number;
        stock: number;
        images?: string[];
        created_at: string;
    }

    let showImageModal = $state<Frame | null>(null);
    let currentImageIndex = $state(0);

    interface Props {
        frames?: Frame[];
        search?: string;
    }

    let { frames = [], search = "" }: Props = $props();

    let searchQuery = $state(search ?? "");
    let showAddModal = $state(false);
    let showQRModal = $state<Frame | null>(null);
    let isSubmitting = $state(false);
    let deleteTarget = $state<Frame | null>(null);
    let newFrame = $state({
        brand: "",
        model: "",
        color: "",
        price: 0,
        stock: 0,
    });
    let qrContainer = $state<HTMLElement | null>(null);
    let qrCodeInstance = $state<any>(null);

    $effect(() => {
        if (showQRModal && qrContainer) {
            const qrData = generateQRData({
                id: showQRModal.id,
                name: `${showQRModal.brand} ${showQRModal.model}`,
                price: showQRModal.price,
                type: 'frame',
            });
            qrCodeInstance = createQRCode(qrContainer, qrData);
        }
    });

    function handleSearch() {
        router.visit(`/app/frames?search=${encodeURIComponent(searchQuery)}`, {
            preserveState: true,
            preserveScroll: true,
        });
    }

    function clearSearch() {
        searchQuery = "";
        router.visit("/app/frames", {
            preserveState: true,
            preserveScroll: true,
        });
    }

    function openAddModal() {
        showAddModal = true;
        newFrame = { brand: "", model: "", color: "", price: 0, stock: 0 };
    }

    function closeAddModal() {
        showAddModal = false;
    }

    async function handleAddFrame(e: Event) {
        e.preventDefault();
        if (!newFrame.brand.trim()) return;

        isSubmitting = true;
        try {
            const response = await fetch("/app/frames", {
                method: "POST",
                headers: {
                    "Content-Type": "application/json",
                    "X-CSRF-Token": getCsrfToken() || "",
                },
                body: JSON.stringify(newFrame),
            });

            if (response.ok) {
                showAddModal = false;
                router.visit("/app/frames");
            } else {
                const data = await response.json();
                alert(data.error || "Gagal menambah frame");
            }
        } catch (err) {
            console.error("Failed to create frame:", err);
            alert("Gagal menambah frame");
        } finally {
            isSubmitting = false;
        }
    }

    async function handleDelete(frame: Frame) {
        if (!confirm(`Hapus frame ${frame.brand} ${frame.model}?`)) return;

        try {
            const response = await fetch(`/app/frames/${frame.id}`, {
                method: "DELETE",
                headers: { "X-CSRF-Token": getCsrfToken() || "" },
            });
            if (response.ok) {
                router.visit("/app/frames");
            } else {
                const data = await response.json();
                alert(data.error || "Gagal menghapus frame");
            }
        } catch (err) {
            console.error("Failed to delete frame:", err);
            alert("Gagal menghapus frame");
        }
    }

    function formatRupiah(amount: number): string {
        return "Rp " + amount.toLocaleString("id-ID");
    }

    function openQRModal(frame: Frame) {
        showQRModal = frame;
    }

    function closeQRModal() {
        showQRModal = null;
        qrCodeInstance = null;
    }

    function handleDownloadQR(frame: Frame) {
        const qrData: QRProductData = {
            id: frame.id,
            name: `${frame.brand} ${frame.model}`,
            price: frame.price,
            type: 'frame',
        };
        downloadQRCode(qrData);
    }

    function handlePrintQR(frame: Frame) {
        const qrData: QRProductData = {
            id: frame.id,
            name: `${frame.brand} ${frame.model}`,
            price: frame.price,
            type: 'frame',
        };
        printQRLabels([qrData]);
    }
</script>

<svelte:window onkeydown={(e) => { if (e.key === 'Escape' && showAddModal) closeAddModal(); }} />

<div class="flex h-full">
    <div class="flex-1 p-6 overflow-y-auto">
        <div class="flex items-center justify-between mb-6">
            <div>
                <h1 class="text-2xl font-bold text-slate-800 dark:text-white">Data Frame</h1>
                <p class="text-sm text-slate-500 dark:text-slate-400 mt-1">
                    {frames.length} frame terdaftar
                </p>
            </div>
            <button
                onclick={openAddModal}
                class="flex items-center gap-2 px-4 py-2.5 bg-teal-600 hover:bg-teal-700 text-white rounded-xl font-semibold text-sm shadow-lg shadow-teal-500/25 transition-all"
            >
                <Plus class="w-4 h-4" />
                Tambah Frame
            </button>
        </div>

        <div class="relative mb-6" in:fly={{ y: 10, duration: 300 }}>
            <Search class="absolute left-4 top-1/2 -translate-y-1/2 w-5 h-5 text-slate-400" />
            <input
                type="text"
                bind:value={searchQuery}
                onkeydown={(e) => { if (e.key === 'Enter') handleSearch(); }}
                placeholder="Cari brand, model, atau warna..."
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

        {#if frames.length === 0}
            <div class="text-center py-16" in:fly={{ y: 20, duration: 400 }}>
                <div class="w-20 h-20 bg-slate-100 dark:bg-slate-800 rounded-2xl flex items-center justify-center mx-auto mb-4">
                    <Glasses class="w-10 h-10 text-slate-300 dark:text-slate-600" />
                </div>
                <h3 class="text-lg font-semibold text-slate-700 dark:text-slate-300 mb-2">
                    {search ? 'Tidak ada hasil' : 'Belum ada frame'}
                </h3>
                <p class="text-sm text-slate-500 dark:text-slate-400">
                    {search ? 'Coba kata kunci lain' : 'Tambahkan frame pertama Anda'}
                </p>
                {#if !search}
                    <button
                        onclick={openAddModal}
                        class="mt-4 inline-flex items-center gap-2 px-4 py-2 bg-teal-600 hover:bg-teal-700 text-white rounded-xl font-semibold text-sm transition"
                    >
                        <Plus class="w-4 h-4" />
                        Tambah Frame
                    </button>
                {/if}
            </div>
        {:else}
            <div class="grid grid-cols-1 md:grid-cols-2 xl:grid-cols-3 gap-4">
                {#each frames as frame, i (frame.id)}
                    <div
                        class="group bg-white dark:bg-slate-800 rounded-2xl border border-slate-200 dark:border-slate-700 p-5 hover:border-teal-300 dark:hover:border-teal-600 hover:shadow-lg hover:shadow-teal-500/5 transition-all"
                        in:fly={{ y: 20, duration: 400, delay: i * 50 }}
                    >
                        {#if frame.images && frame.images.length > 0}
                            <div 
                                class="relative aspect-video rounded-xl overflow-hidden mb-4 cursor-pointer bg-slate-100 dark:bg-slate-700"
                                onclick={() => { showImageModal = frame; currentImageIndex = 0; }}
                            >
                                <img
                                    src={frame.images[0]}
                                    alt="{frame.brand} {frame.model}"
                                    class="w-full h-full object-cover hover:scale-105 transition-transform duration-300"
                                    loading="lazy"
                                />
                                {#if frame.images.length > 1}
                                    <div class="absolute bottom-2 right-2 px-2 py-1 bg-black/70 text-white text-xs rounded-md">
                                        {frame.images.length} foto
                                    </div>
                                {/if}
                            </div>
                        {/if}
                        
                        <div class="flex items-start justify-between">
                            <div class="flex items-start gap-3">
                                <div class="w-12 h-12 bg-teal-50 dark:bg-teal-900/20 border border-teal-100 dark:border-teal-800 rounded-xl flex items-center justify-center shrink-0">
                                    <Glasses class="w-6 h-6 text-teal-600 dark:text-teal-400" />
                                </div>
                                <div class="min-w-0">
                                    <h3 class="font-bold text-slate-800 dark:text-white truncate group-hover:text-teal-600 dark:group-hover:text-teal-400 transition-colors">
                                        {frame.brand}
                                    </h3>
                                    <p class="text-sm text-slate-500 dark:text-slate-400 truncate">{frame.model}</p>
                                </div>
                            </div>
                            <div class="flex items-center gap-1 opacity-0 group-hover:opacity-100 transition-opacity">
                                <button
                                    onclick={() => openQRModal(frame)}
                                    class="p-1.5 rounded-lg text-slate-400 hover:text-teal-600 hover:bg-teal-50 dark:hover:bg-teal-900/20 transition"
                                    title="Generate QR"
                                >
                                    <QrCode class="w-4 h-4" />
                                </button>
                                <a
                                    href="/app/frames/{frame.id}/edit"
                                    class="p-1.5 rounded-lg text-slate-400 hover:text-teal-600 hover:bg-teal-50 dark:hover:bg-teal-900/20 transition"
                                >
                                    <Pencil class="w-4 h-4" />
                                </a>
                                <button
                                    onclick={() => handleDelete(frame)}
                                    class="p-1.5 rounded-lg text-slate-400 hover:text-red-500 hover:bg-red-50 dark:hover:bg-red-900/20 transition"
                                >
                                    <Trash2 class="w-4 h-4" />
                                </button>
                            </div>
                        </div>

                        <div class="mt-4 flex items-center gap-2">
                            {#if frame.color}
                                <span class="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium bg-slate-100 dark:bg-slate-700 text-slate-700 dark:text-slate-300">
                                    {frame.color}
                                </span>
                            {/if}
                            <span class="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium {frame.stock > 0 ? 'bg-emerald-50 dark:bg-emerald-900/20 text-emerald-700 dark:text-emerald-400' : 'bg-red-50 dark:bg-red-900/20 text-red-700 dark:text-red-400'}">
                                Stok: {frame.stock}
                            </span>
                        </div>

                        <div class="mt-3 pt-3 border-t border-slate-100 dark:border-slate-700">
                            <span class="text-lg font-bold text-teal-600 dark:text-teal-400">{formatRupiah(frame.price)}</span>
                        </div>
                    </div>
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
                    <h2 class="text-xl font-bold text-slate-800 dark:text-white">Tambah Frame Baru</h2>
                    <button onclick={closeAddModal} class="text-slate-400 hover:text-slate-600 dark:hover:text-slate-300 transition">
                        <X class="w-5 h-5" />
                    </button>
                </div>

                <form onsubmit={handleAddFrame} class="space-y-4">
                    <div>
                        <label class="block text-sm font-semibold text-slate-700 dark:text-slate-300 mb-1.5">Brand *</label>
                        <input
                            type="text"
                            bind:value={newFrame.brand}
                            required
                            placeholder="Cth: Ray-Ban, Oakley"
                            class="w-full px-4 py-2.5 bg-slate-50 dark:bg-slate-700 border border-slate-200 dark:border-slate-600 rounded-xl text-sm text-slate-800 dark:text-white focus:border-teal-500 focus:ring-2 focus:ring-teal-500/20 outline-none transition"
                        />
                    </div>

                    <div>
                        <label class="block text-sm font-semibold text-slate-700 dark:text-slate-300 mb-1.5">Model</label>
                        <input
                            type="text"
                            bind:value={newFrame.model}
                            placeholder="Cth: Aviator, Wayfarer"
                            class="w-full px-4 py-2.5 bg-slate-50 dark:bg-slate-700 border border-slate-200 dark:border-slate-600 rounded-xl text-sm text-slate-800 dark:text-white focus:border-teal-500 focus:ring-2 focus:ring-teal-500/20 outline-none transition"
                        />
                    </div>

                    <div>
                        <label class="block text-sm font-semibold text-slate-700 dark:text-slate-300 mb-1.5">Warna</label>
                        <input
                            type="text"
                            bind:value={newFrame.color}
                            placeholder="Cth: Hitam, Coklat"
                            class="w-full px-4 py-2.5 bg-slate-50 dark:bg-slate-700 border border-slate-200 dark:border-slate-600 rounded-xl text-sm text-slate-800 dark:text-white focus:border-teal-500 focus:ring-2 focus:ring-teal-500/20 outline-none transition"
                        />
                    </div>

                    <div>
                        <label class="block text-sm font-semibold text-slate-700 dark:text-slate-300 mb-1.5">Harga (Rp)</label>
                        <input
                            type="number"
                            bind:value={newFrame.price}
                            min="0"
                            placeholder="0"
                            class="w-full px-4 py-2.5 bg-slate-50 dark:bg-slate-700 border border-slate-200 dark:border-slate-600 rounded-xl text-sm text-slate-800 dark:text-white focus:border-teal-500 focus:ring-2 focus:ring-teal-500/20 outline-none transition"
                        />
                    </div>

                    <div>
                        <label class="block text-sm font-semibold text-slate-700 dark:text-slate-300 mb-1.5">Stok</label>
                        <input
                            type="number"
                            bind:value={newFrame.stock}
                            min="0"
                            placeholder="0"
                            class="w-full px-4 py-2.5 bg-slate-50 dark:bg-slate-700 border border-slate-200 dark:border-slate-600 rounded-xl text-sm text-slate-800 dark:text-white focus:border-teal-500 focus:ring-2 focus:ring-teal-500/20 outline-none transition"
                        />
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
                            disabled={isSubmitting || !newFrame.brand.trim()}
                            class="flex-1 py-2.5 bg-teal-600 hover:bg-teal-700 disabled:opacity-50 disabled:cursor-not-allowed text-white rounded-xl font-semibold text-sm shadow-lg shadow-teal-500/25 transition"
                        >
                            {#if isSubmitting}
                                <div class="flex items-center justify-center gap-2">
                                    <div class="w-4 h-4 border-2 border-white border-t-transparent rounded-full animate-spin"></div>
                                    Menyimpan...
                                </div>
                            {:else}
                                Simpan Frame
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
                    <h2 class="text-xl font-bold text-slate-800 dark:text-white">QR Code - {showQRModal.brand} {showQRModal.model}</h2>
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
                            {showQRModal.brand} {showQRModal.model}
                        </p>
                        <p class="text-lg font-bold text-teal-600 dark:text-teal-400">
                            {formatRupiah(showQRModal.price)}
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

{#if showImageModal}
    <div class="fixed inset-0 z-50 flex items-center justify-center p-4" in:fly={{ y: -10, duration: 200 }}>
        <div class="absolute inset-0 bg-black/50 backdrop-blur-sm" onclick={() => showImageModal = null}></div>
        <div class="relative bg-white dark:bg-slate-800 rounded-2xl shadow-2xl border border-slate-200 dark:border-slate-700 w-full max-w-4xl max-h-[90vh] overflow-y-auto">
            <div class="p-6">
                <div class="flex items-center justify-between mb-6">
                    <h2 class="text-xl font-bold text-slate-800 dark:text-white">
                        {showImageModal.brand} {showImageModal.model} - Foto
                    </h2>
                    <button onclick={() => showImageModal = null} class="text-slate-400 hover:text-slate-600 dark:hover:text-slate-300 transition">
                        <X class="w-5 h-5" />
                    </button>
                </div>

                        {#if showImageModal && showImageModal.images && showImageModal.images.length > 0}
                    <div class="relative">
                        <div class="aspect-video rounded-xl overflow-hidden bg-slate-100 dark:bg-slate-700">
                            <img
                                src={showImageModal.images[currentImageIndex]}
                                alt="Frame photo {currentImageIndex + 1}"
                                class="w-full h-full object-contain"
                            />
                        </div>

                        {#if showImageModal.images.length > 1}
                            <div class="flex items-center justify-between mt-4">
                                <button
                                    onclick={() => currentImageIndex = (currentImageIndex - 1 + showImageModal.images.length) % showImageModal.images.length}
                                    class="p-3 rounded-full bg-slate-100 dark:bg-slate-700 hover:bg-slate-200 dark:hover:bg-slate-600 transition"
                                >
                                    <svg class="w-6 h-6 text-slate-700 dark:text-slate-300" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                                        <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M15 19l-7-7 7-7" />
                                    </svg>
                                </button>
                                
                                <div class="flex items-center gap-2">
                                    {#each showImageModal.images as _, idx}
                                        <button
                                            onclick={() => currentImageIndex = idx}
                                            class="w-2 h-2 rounded-full transition {idx === currentImageIndex ? 'bg-teal-600 w-4' : 'bg-slate-300 dark:bg-slate-600'}"
                                        ></button>
                                    {/each}
                                </div>

                                <button
                                    onclick={() => currentImageIndex = (currentImageIndex + 1) % showImageModal.images.length}
                                    class="p-3 rounded-full bg-slate-100 dark:bg-slate-700 hover:bg-slate-200 dark:hover:bg-slate-600 transition"
                                >
                                    <svg class="w-6 h-6 text-slate-700 dark:text-slate-300" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                                        <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M9 5l7 7-7 7" />
                                    </svg>
                                </button>
                            </div>
                        {/if}

                        <div class="mt-4 text-center text-sm text-slate-500 dark:text-slate-400">
                            Foto {currentImageIndex + 1} dari {showImageModal.images.length}
                        </div>
                    </div>
                {:else}
                    <div class="text-center py-16">
                        <Glasses class="w-16 h-16 text-slate-300 dark:text-slate-600 mx-auto mb-4" />
                        <p class="text-slate-500 dark:text-slate-400">Tidak ada foto</p>
                    </div>
                {/if}
            </div>
        </div>
    </div>
{/if}