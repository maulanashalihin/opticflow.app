<script lang="ts">
    import { router } from "@inertiajs/svelte";
    import { ArrowLeft, Save } from "lucide-svelte";
    import ImageUpload from "@/components/ImageUpload.svelte";

    interface Frame {
        id: number;
        brand: string;
        model: string;
        color: string;
        price: number;
        stock: number;
        images?: string[];
    }

    interface Props {
        frame?: Frame | null;
        editing?: boolean;
    }

    let { frame = null, editing = false }: Props = $props();

    let isSubmitting = $state(false);
    let images = $state<string[]>(frame?.images ?? []);

    let form = $state({
        brand: frame?.brand ?? "",
        model: frame?.model ?? "",
        color: frame?.color ?? "",
        price: frame?.price ?? 0,
        stock: frame?.stock ?? 0,
    });

    function getCsrfToken(): string | null {
        const match = document.cookie.match(/csrf_token=([^;]+)/);
        return match ? match[1] : null;
    }

    async function handleSubmit(e: Event) {
        e.preventDefault();
        if (!form.brand.trim()) return;

        isSubmitting = true;
        try {
            const payload = { ...form, images };
            
            if (editing && frame) {
                const response = await fetch(`/app/frames/${frame.id}`, {
                    method: "PUT",
                    headers: {
                        "Content-Type": "application/json",
                        "X-CSRF-Token": getCsrfToken() || "",
                    },
                    body: JSON.stringify(payload),
                });

                if (response.ok) {
                    router.visit("/app/frames");
                } else {
                    const data = await response.json();
                    alert(data.error || "Gagal mengupdate frame");
                }
            } else {
                const response = await fetch("/app/frames", {
                    method: "POST",
                    headers: {
                        "Content-Type": "application/json",
                        "X-CSRF-Token": getCsrfToken() || "",
                    },
                    body: JSON.stringify(payload),
                });

                if (response.ok) {
                    router.visit("/app/frames");
                } else {
                    const data = await response.json();
                    alert(data.error || "Gagal menambah frame");
                }
            }
        } catch (err) {
            console.error("Failed to save frame:", err);
            alert("Gagal menyimpan frame");
        } finally {
            isSubmitting = false;
        }
    }
</script>

<div class="flex h-full">
    <div class="flex-1 p-6 overflow-y-auto">
        <div class="flex items-center gap-4 mb-6">
            <a
                href="/app/frames"
                class="p-2 rounded-xl text-slate-400 hover:text-slate-600 dark:hover:text-slate-300 hover:bg-slate-100 dark:hover:bg-slate-800 transition"
            >
                <ArrowLeft class="w-5 h-5" />
            </a>
            <div>
                <h1 class="text-2xl font-bold text-slate-800 dark:text-white">
                    {editing ? 'Edit Frame' : 'Tambah Frame'}
                </h1>
                <p class="text-sm text-slate-500 dark:text-slate-400 mt-1">
                    {editing ? 'Ubah informasi frame' : 'Masukkan data frame baru'}
                </p>
            </div>
        </div>

        <div class="max-w-2xl">
            <form onsubmit={handleSubmit} class="bg-white dark:bg-slate-800 rounded-2xl border border-slate-200 dark:border-slate-700 p-6 space-y-5">
                <div>
                    <label class="block text-sm font-semibold text-slate-700 dark:text-slate-300 mb-1.5">Brand *</label>
                    <input
                        type="text"
                        bind:value={form.brand}
                        required
                        placeholder="Cth: Ray-Ban, Oakley"
                        class="w-full px-4 py-2.5 bg-slate-50 dark:bg-slate-700 border border-slate-200 dark:border-slate-600 rounded-xl text-sm text-slate-800 dark:text-white focus:border-teal-500 focus:ring-2 focus:ring-teal-500/20 outline-none transition"
                    />
                </div>

                <div>
                    <label class="block text-sm font-semibold text-slate-700 dark:text-slate-300 mb-1.5">Model</label>
                    <input
                        type="text"
                        bind:value={form.model}
                        placeholder="Cth: Aviator, Wayfarer"
                        class="w-full px-4 py-2.5 bg-slate-50 dark:bg-slate-700 border border-slate-200 dark:border-slate-600 rounded-xl text-sm text-slate-800 dark:text-white focus:border-teal-500 focus:ring-2 focus:ring-teal-500/20 outline-none transition"
                    />
                </div>

                <div>
                    <label class="block text-sm font-semibold text-slate-700 dark:text-slate-300 mb-1.5">Warna</label>
                    <input
                        type="text"
                        bind:value={form.color}
                        placeholder="Cth: Hitam, Coklat, Gold"
                        class="w-full px-4 py-2.5 bg-slate-50 dark:bg-slate-700 border border-slate-200 dark:border-slate-600 rounded-xl text-sm text-slate-800 dark:text-white focus:border-teal-500 focus:ring-2 focus:ring-teal-500/20 outline-none transition"
                    />
                </div>

                <div class="grid grid-cols-2 gap-4">
                    <div>
                        <label class="block text-sm font-semibold text-slate-700 dark:text-slate-300 mb-1.5">Harga (Rp)</label>
                        <div class="relative">
                            <span class="absolute left-3 top-1/2 -translate-y-1/2 text-sm font-bold text-slate-400">Rp</span>
                            <input
                                type="number"
                                bind:value={form.price}
                                min="0"
                                placeholder="0"
                                class="w-full pl-10 pr-4 py-2.5 bg-slate-50 dark:bg-slate-700 border border-slate-200 dark:border-slate-600 rounded-xl text-sm text-slate-800 dark:text-white focus:border-teal-500 focus:ring-2 focus:ring-teal-500/20 outline-none transition"
                            />
                        </div>
                    </div>

                    <div>
                        <label class="block text-sm font-semibold text-slate-700 dark:text-slate-300 mb-1.5">Stok</label>
                        <input
                            type="number"
                            bind:value={form.stock}
                            min="0"
                            placeholder="0"
                            class="w-full px-4 py-2.5 bg-slate-50 dark:bg-slate-700 border border-slate-200 dark:border-slate-600 rounded-xl text-sm text-slate-800 dark:text-white focus:border-teal-500 focus:ring-2 focus:ring-teal-500/20 outline-none transition"
                        />
                    </div>
                </div>

                <div>
                    <label class="block text-sm font-semibold text-slate-700 dark:text-slate-300 mb-1.5">Foto Produk</label>
                    <ImageUpload 
                        frameId={editing && frame ? frame.id : undefined}
                        bind:images
                        maxImages={5}
                    />
                </div>

                <div class="flex gap-3 pt-4 border-t border-slate-100 dark:border-slate-700">
                    <a
                        href="/app/frames"
                        class="flex-1 py-2.5 border border-slate-200 dark:border-slate-600 text-slate-600 dark:text-slate-400 rounded-xl font-semibold text-sm hover:bg-slate-50 dark:hover:bg-slate-700 transition text-center"
                    >
                        Batal
                    </a>
                    <button
                        type="submit"
                        disabled={isSubmitting || !form.brand.trim()}
                        class="flex-1 py-2.5 bg-teal-600 hover:bg-teal-700 disabled:opacity-50 disabled:cursor-not-allowed text-white rounded-xl font-semibold text-sm shadow-lg shadow-teal-500/25 transition flex items-center justify-center gap-2"
                    >
                        {#if isSubmitting}
                            <div class="w-4 h-4 border-2 border-white border-t-transparent rounded-full animate-spin"></div>
                            Menyimpan...
                        {:else}
                            <Save class="w-4 h-4" />
                            {editing ? 'Update Frame' : 'Simpan Frame'}
                        {/if}
                    </button>
                </div>
            </form>
        </div>
    </div>
</div>