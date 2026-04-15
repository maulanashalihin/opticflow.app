<script lang="ts">
    import { router } from "@inertiajs/svelte";
    import { ArrowLeft, Save, Plus, X } from "lucide-svelte";
    import { fly } from "svelte/transition";
    import { getCsrfToken } from "@/lib/utils/helpers";

    interface Lens {
        id: number;
        brand: string;
        lens_type: string;
        base_price: number;
    }

    interface Variant {
        id: number;
        lens_id: number;
        sph: number;
        cyl: number;
        stock: number;
    }

    interface Props {
        lens?: Lens | null;
        variants?: Variant[];
    }

    let { lens = null, variants = [] }: Props = $props();

    let localVariants = $state(variants.map(v => ({ ...v })));
    let isSaving = $state(false);
    let showAddModal = $state(false);
    let newSPH = $state(0);
    let newCYL = $state(0);

    let sphValues = $derived([...new Set(localVariants.map(v => v.sph))].sort((a, b) => a - b));
    let cylValues = $derived([...new Set(localVariants.map(v => v.cyl))].sort((a, b) => a - b));

    function getStock(sph: number, cyl: number): number {
        const v = localVariants.find(v => v.sph === sph && v.cyl === cyl);
        return v?.stock ?? 0;
    }

    function updateStock(sph: number, cyl: number, newStock: number) {
        const idx = localVariants.findIndex(v => v.sph === sph && v.cyl === cyl);
        if (idx >= 0) {
            localVariants[idx].stock = newStock;
        } else {
            localVariants = [...localVariants, { id: 0, lens_id: lens?.id ?? 0, sph, cyl, stock: newStock }];
        }
    }

    function addCombination() {
        const exists = localVariants.some(v => v.sph === newSPH && v.cyl === newCYL);
        if (!exists) {
            localVariants = [...localVariants, { id: 0, lens_id: lens?.id ?? 0, sph: newSPH, cyl: newCYL, stock: 0 }];
        }
        showAddModal = false;
        newSPH = 0;
        newCYL = 0;
    }

    function removeRow(sph: number) {
        localVariants = localVariants.filter(v => v.sph !== sph);
    }

    function removeColumn(cyl: number) {
        localVariants = localVariants.filter(v => v.cyl !== cyl);
    }

    async function handleSave() {
        if (!lens) return;
        isSaving = true;

        const payload = localVariants.map(v => ({
            sph: v.sph,
            cyl: v.cyl,
            stock: v.stock,
        }));

        try {
            const response = await fetch(`/app/lenses/${lens.id}/variants`, {
                method: "PUT",
                headers: {
                    "Content-Type": "application/json",
                    "X-CSRF-Token": getCsrfToken() || "",
                },
                body: JSON.stringify({ variants: payload }),
            });

            if (response.ok) {
                router.visit(`/app/lenses/${lens.id}/variants`);
            } else {
                const data = await response.json();
                alert(data.error || "Gagal menyimpan varian lensa");
            }
        } catch (err) {
            console.error("Failed to save variants:", err);
            alert("Gagal menyimpan varian lensa");
        } finally {
            isSaving = false;
        }
    }

    function formatRupiah(amount: number): string {
        return "Rp " + amount.toLocaleString("id-ID");
    }

    function fmt(val: number): string {
        return val >= 0 ? "+" + val.toFixed(2) : val.toFixed(2);
    }
</script>

<div class="flex h-full">
    <div class="flex-1 p-6 overflow-y-auto">
        <div class="flex items-center gap-4 mb-6">
            <a
                href="/app/lenses"
                class="p-2 rounded-xl text-slate-400 hover:text-slate-600 dark:hover:text-slate-300 hover:bg-slate-100 dark:hover:bg-slate-800 transition"
            >
                <ArrowLeft class="w-5 h-5" />
            </a>
            <div class="flex-1">
                <h1 class="text-2xl font-bold text-slate-800 dark:text-white">
                    {lens ? `${lens.brand} - ${lens.lens_type}` : 'Matriks Lensa'}
                </h1>
                <p class="text-sm text-slate-500 dark:text-slate-400 mt-1">
                    {lens ? `Harga dasar: ${formatRupiah(lens.base_price)}` : 'Kelola stok per kombinasi SPH/CYL'}
                </p>
            </div>
            <div class="flex items-center gap-2">
                <button
                    onclick={() => showAddModal = true}
                    class="flex items-center gap-2 px-3 py-2 border border-slate-200 dark:border-slate-600 text-slate-600 dark:text-slate-400 rounded-xl font-semibold text-sm hover:bg-slate-50 dark:hover:bg-slate-700 transition"
                >
                    <Plus class="w-4 h-4" />
                    Tambah Kombinasi
                </button>
                <button
                    onclick={handleSave}
                    disabled={isSaving}
                    class="flex items-center gap-2 px-4 py-2 bg-teal-600 hover:bg-teal-700 disabled:opacity-50 disabled:cursor-not-allowed text-white rounded-xl font-semibold text-sm shadow-lg shadow-teal-500/25 transition"
                >
                    {#if isSaving}
                        <div class="w-4 h-4 border-2 border-white border-t-transparent rounded-full animate-spin"></div>
                        Menyimpan...
                    {:else}
                        <Save class="w-4 h-4" />
                        Simpan
                    {/if}
                </button>
            </div>
        </div>

        {#if localVariants.length === 0}
            <div class="text-center py-16">
                <div class="w-20 h-20 bg-slate-100 dark:bg-slate-800 rounded-2xl flex items-center justify-center mx-auto mb-4">
                    <Plus class="w-10 h-10 text-slate-300 dark:text-slate-600" />
                </div>
                <h3 class="text-lg font-semibold text-slate-700 dark:text-slate-300 mb-2">Belum ada kombinasi</h3>
                <p class="text-sm text-slate-500 dark:text-slate-400 mb-4">
                    Tambahkan kombinasi SPH/CYL untuk mulai mengisi stok
                </p>
                <button
                    onclick={() => showAddModal = true}
                    class="inline-flex items-center gap-2 px-4 py-2 bg-teal-600 hover:bg-teal-700 text-white rounded-xl font-semibold text-sm transition"
                >
                    <Plus class="w-4 h-4" />
                    Tambah Kombinasi
                </button>
            </div>
        {:else}
            <div class="bg-white dark:bg-slate-800 rounded-2xl border border-slate-200 dark:border-slate-700 overflow-hidden">
                <div class="overflow-x-auto">
                    <table class="w-full">
                        <thead>
                            <tr class="bg-slate-50 dark:bg-slate-700/50">
                                <th class="sticky left-0 z-10 bg-slate-50 dark:bg-slate-700/50 px-3 py-3 text-xs font-bold text-slate-500 dark:text-slate-400 uppercase tracking-wider border-b border-r border-slate-200 dark:border-slate-600">
                                    SPH \ CYL
                                </th>
                                {#each cylValues as cyl}
                                    <th class="px-2 py-3 text-xs font-mono font-bold text-slate-600 dark:text-slate-300 border-b border-slate-200 dark:border-slate-700 min-w-[80px] relative group">
                                        <span>{fmt(cyl)}</span>
                                        <button
                                            onclick={() => removeColumn(cyl)}
                                            class="absolute -top-1 -right-1 w-4 h-4 bg-red-500 text-white rounded-full text-[10px] leading-none opacity-0 group-hover:opacity-100 transition-opacity flex items-center justify-center"
                                        >×</button>
                                    </th>
                                {/each}
                            </tr>
                        </thead>
                        <tbody>
                            {#each sphValues as sph}
                                <tr class="hover:bg-slate-50/50 dark:hover:bg-slate-700/30 transition-colors">
                                    <td class="sticky left-0 z-10 bg-white dark:bg-slate-800 px-3 py-2 font-mono font-bold text-sm text-slate-700 dark:text-slate-300 border-r border-slate-200 dark:border-slate-600 relative group">
                                        <span>{fmt(sph)}</span>
                                        <button
                                            onclick={() => removeRow(sph)}
                                            class="absolute -top-1 -right-1 w-4 h-4 bg-red-500 text-white rounded-full text-[10px] leading-none opacity-0 group-hover:opacity-100 transition-opacity flex items-center justify-center"
                                        >×</button>
                                    </td>
                                    {#each cylValues as cyl}
                                        {@const stock = getStock(sph, cyl)}
                                        <td class="px-1 py-1 border-b border-slate-100 dark:border-slate-700">
                                            <input
                                                type="number"
                                                value={stock}
                                                min="0"
                                                onchange={(e) => updateStock(sph, cyl, parseInt((e.target as HTMLInputElement).value) || 0)}
                                                class="w-full px-2 py-1.5 text-center text-sm font-mono bg-slate-50 dark:bg-slate-700 border border-slate-200 dark:border-slate-600 rounded-lg text-slate-800 dark:text-white focus:border-teal-500 focus:ring-1 focus:ring-teal-500/20 outline-none transition {stock === 0 ? 'text-red-400 dark:text-red-500' : ''}"
                                            />
                                        </td>
                                    {/each}
                                </tr>
                            {/each}
                        </tbody>
                    </table>
                </div>
            </div>

            <div class="mt-4 flex items-center justify-between text-sm text-slate-500 dark:text-slate-400">
                <span>{localVariants.length} kombinasi SPH/CYL</span>
                <span class="text-xs">Klik angka untuk mengubah stok. Hover baris/kolom untuk menghapus.</span>
            </div>
        {/if}
    </div>
</div>

{#if showAddModal}
    <div class="fixed inset-0 z-50 flex items-center justify-center p-4" in:fly={{ y: -10, duration: 200 }}>
        <div class="absolute inset-0 bg-black/50 backdrop-blur-sm" onclick={() => showAddModal = false}></div>
        <div class="relative bg-white dark:bg-slate-800 rounded-2xl shadow-2xl border border-slate-200 dark:border-slate-700 w-full max-w-sm">
            <div class="p-6">
                <div class="flex items-center justify-between mb-6">
                    <h2 class="text-lg font-bold text-slate-800 dark:text-white">Tambah Kombinasi</h2>
                    <button onclick={() => showAddModal = false} class="text-slate-400 hover:text-slate-600 dark:hover:text-slate-300 transition">
                        <X class="w-5 h-5" />
                    </button>
                </div>

                <div class="space-y-4">
                    <div>
                        <label class="block text-sm font-semibold text-slate-700 dark:text-slate-300 mb-1.5">SPH</label>
                        <input
                            type="number"
                            step="0.25"
                            bind:value={newSPH}
                            placeholder="Cth: -1.50"
                            class="w-full px-4 py-2.5 bg-slate-50 dark:bg-slate-700 border border-slate-200 dark:border-slate-600 rounded-xl text-sm font-mono text-slate-800 dark:text-white focus:border-teal-500 focus:ring-2 focus:ring-teal-500/20 outline-none transition"
                        />
                    </div>

                    <div>
                        <label class="block text-sm font-semibold text-slate-700 dark:text-slate-300 mb-1.5">CYL</label>
                        <input
                            type="number"
                            step="0.25"
                            bind:value={newCYL}
                            placeholder="Cth: -0.75"
                            class="w-full px-4 py-2.5 bg-slate-50 dark:bg-slate-700 border border-slate-200 dark:border-slate-600 rounded-xl text-sm font-mono text-slate-800 dark:text-white focus:border-teal-500 focus:ring-2 focus:ring-teal-500/20 outline-none transition"
                        />
                    </div>

                    <div class="flex gap-3 pt-2">
                        <button
                            type="button"
                            onclick={() => showAddModal = false}
                            class="flex-1 py-2.5 border border-slate-200 dark:border-slate-600 text-slate-600 dark:text-slate-400 rounded-xl font-semibold text-sm hover:bg-slate-50 dark:hover:bg-slate-700 transition"
                        >
                            Batal
                        </button>
                        <button
                            type="button"
                            onclick={addCombination}
                            class="flex-1 py-2.5 bg-teal-600 hover:bg-teal-700 text-white rounded-xl font-semibold text-sm shadow-lg shadow-teal-500/25 transition"
                        >
                            Tambah
                        </button>
                    </div>
                </div>
            </div>
        </div>
    </div>
{/if}