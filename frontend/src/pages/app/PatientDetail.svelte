<script lang="ts">
    import { page } from "@inertiajs/svelte";
    import { router } from "@inertiajs/svelte";
    import { fly } from "svelte/transition";
    import { onMount } from "svelte";
    import { Chart, registerables } from "chart.js";
    import {
        ArrowLeft,
        Phone,
        Mail,
        MapPin,
        Calendar,
        Edit3,
        Plus,
        FileText,
        Eye,
        X,
        Save,
        TrendingUp,
        AlertTriangle,
        Download,
    } from "lucide-svelte";
    import { getCsrfToken } from "@/lib/utils/helpers";

    Chart.register(...registerables);

    interface Patient {
        id: number;
        name: string;
        email: string;
        phone: string;
        address: string;
        notes: string;
        created_at: string;
        updated_at: string;
    }

    interface Prescription {
        id: number;
        customer_id: number | null;
        sph_od: string;
        cyl_od: string;
        axis_od: string;
        pd_od: string;
        sph_os: string;
        cyl_os: string;
        axis_os: string;
        pd_os: string;
        created_at: string;
        invoice_no: string | null;
        order_id: number | null;
    }

    interface PrescriptionWithChange extends Prescription {
        has_significant_change?: boolean;
    }

    interface Props {
        patient?: Patient;
        prescriptions?: Prescription[];
    }

    let { patient, prescriptions = [] }: Props = $props();

    let isEditing = $state(false);
    let showPrescriptionModal = $state(false);
    let isSaving = $state(false);
    let isSubmittingPrescription = $state(false);
    let apiPrescriptions: PrescriptionWithChange[] = $state([]);
    let loadingTimeline = $state(true);
    let showChart = $state(false);
    let trendChartCanvas: HTMLCanvasElement | undefined;
    let trendChart: Chart | null = null;

    let editForm = $state({
        name: "",
        phone: "",
        email: "",
        address: "",
        notes: "",
    });

    let newPrescription = $state({
        sph_od: "",
        cyl_od: "",
        axis_od: "",
        pd_od: "",
        sph_os: "",
        cyl_os: "",
        axis_os: "",
        pd_os: "",
    });

    $effect(() => {
        if (patient) {
            editForm = {
                name: patient.name || "",
                phone: patient.phone || "",
                email: patient.email || "",
                address: patient.address || "",
                notes: patient.notes || "",
            };
        }
    });

    function startEditing() {
        if (patient) {
            editForm = {
                name: patient.name || "",
                phone: patient.phone || "",
                email: patient.email || "",
                address: patient.address || "",
                notes: patient.notes || "",
            };
        }
        isEditing = true;
    }

    function cancelEditing() {
        isEditing = false;
    }

    async function saveEdit() {
        if (!patient) return;
        isSaving = true;
        try {
            const response = await fetch(`/app/patients/${patient.id}`, {
                method: "PUT",
                headers: {
                    "Content-Type": "application/json",
                    "X-CSRF-Token": getCsrfToken() || "",
                },
                body: JSON.stringify(editForm),
            });
            if (response.ok) {
                isEditing = false;
                router.visit(`/app/patients/${patient.id}`, { preserveScroll: true });
            }
        } catch (err) {
            console.error("Failed to update patient:", err);
        } finally {
            isSaving = false;
        }
    }

    function openPrescriptionModal() {
        newPrescription = {
            sph_od: "", cyl_od: "", axis_od: "", pd_od: "",
            sph_os: "", cyl_os: "", axis_os: "", pd_os: "",
        };
        showPrescriptionModal = true;
    }

    function closePrescriptionModal() {
        showPrescriptionModal = false;
    }

    async function handleAddPrescription(e: Event) {
        e.preventDefault();
        if (!patient) return;

        isSubmittingPrescription = true;
        try {
            const response = await fetch(`/app/patients/${patient.id}/prescriptions`, {
                method: "POST",
                headers: {
                    "Content-Type": "application/json",
                    "X-CSRF-Token": getCsrfToken() || "",
                    "X-Inertia": "true",
                },
                body: JSON.stringify(newPrescription),
            });

            if (response.ok || response.redirected) {
                showPrescriptionModal = false;
                router.visit(`/app/patients/${patient.id}`, { preserveScroll: true });
            }
        } catch (err) {
            console.error("Failed to create prescription:", err);
        } finally {
            isSubmittingPrescription = false;
        }
    }

    function formatDate(dateStr: string): string {
        if (!dateStr) return "-";
        const date = new Date(dateStr);
        return date.toLocaleDateString("id-ID", {
            day: "numeric",
            month: "long",
            year: "numeric",
        });
    }

    function getInitials(name: string): string {
        return name
            .split(" ")
            .map((n) => n.charAt(0))
            .join("")
            .toUpperCase()
            .slice(0, 2);
    }

    const avatarColors = [
        "bg-teal-500",
        "bg-blue-500",
        "bg-purple-500",
        "bg-amber-500",
        "bg-rose-500",
        "bg-indigo-500",
        "bg-emerald-500",
        "bg-cyan-500",
    ];

    function getAvatarColor(id: number): string {
        return avatarColors[id % avatarColors.length];
    }

    function hasPrescriptionData(p: Prescription): boolean {
        return !!(p.sph_od || p.cyl_od || p.axis_od || p.pd_od || p.sph_os || p.cyl_os || p.axis_os || p.pd_os);
    }

    // Load prescription history from API
    async function loadPrescriptionHistory() {
        if (!patient) return;
        loadingTimeline = true;
        try {
            const res = await fetch(`/app/api/patients/${patient.id}/prescriptions`);
            if (res.ok) {
                apiPrescriptions = await res.json();
            }
        } catch (err) {
            console.error("Failed to load prescription history:", err);
        } finally {
            loadingTimeline = false;
        }
    }

    // Format date for chart labels
    function formatChartDate(dateStr: string): string {
        const date = new Date(dateStr);
        return date.toLocaleDateString("id-ID", { day: "numeric", month: "short" });
    }

    // Parse sphere value to number
    function parseSphere(sph: string): number {
        const val = parseFloat(sph);
        return isNaN(val) ? 0 : val;
    }

    // Create trend chart
    function exportPrescription(prescriptionId: number) {
        window.open(`/app/export/prescriptions/${prescriptionId}`, '_blank');
    }

    function createTrendChart() {
        if (trendChart) trendChart.destroy();
        if (!trendChartCanvas || apiPrescriptions.length === 0) return;

        const ctx = trendChartCanvas.getContext("2d");
        if (!ctx) return;

        // Reverse to show oldest to newest
        const reversed = [...apiPrescriptions].reverse();
        const labels = reversed.map((p) => formatChartDate(p.created_at));
        const sphOdData = reversed.map((p) => parseSphere(p.sph_od));
        const sphOsData = reversed.map((p) => parseSphere(p.sph_os));
        const cylOdData = reversed.map((p) => parseSphere(p.cyl_od));
        const cylOsData = reversed.map((p) => parseSphere(p.cyl_os));

        trendChart = new Chart(ctx, {
            type: "line",
            data: {
                labels,
                datasets: [
                    {
                        label: "SPH OD (Kanan)",
                        data: sphOdData,
                        borderColor: "rgb(20, 184, 166)",
                        backgroundColor: "rgba(20, 184, 166, 0.1)",
                        borderWidth: 2,
                        tension: 0.4,
                        pointRadius: 4,
                        pointHoverRadius: 6,
                        pointBackgroundColor: "rgb(20, 184, 166)",
                        pointBorderColor: "#fff",
                        pointBorderWidth: 2,
                    },
                    {
                        label: "SPH OS (Kiri)",
                        data: sphOsData,
                        borderColor: "rgb(139, 92, 246)",
                        backgroundColor: "rgba(139, 92, 246, 0.1)",
                        borderWidth: 2,
                        tension: 0.4,
                        pointRadius: 4,
                        pointHoverRadius: 6,
                        pointBackgroundColor: "rgb(139, 92, 246)",
                        pointBorderColor: "#fff",
                        pointBorderWidth: 2,
                    },
                    {
                        label: "CYL OD (Kanan)",
                        data: cylOdData,
                        borderColor: "rgb(59, 130, 246)",
                        backgroundColor: "rgba(59, 130, 246, 0.1)",
                        borderWidth: 2,
                        borderDash: [5, 5],
                        tension: 0.4,
                        pointRadius: 3,
                        pointHoverRadius: 5,
                    },
                    {
                        label: "CYL OS (Kiri)",
                        data: cylOsData,
                        borderColor: "rgb(236, 72, 153)",
                        backgroundColor: "rgba(236, 72, 153, 0.1)",
                        borderWidth: 2,
                        borderDash: [5, 5],
                        tension: 0.4,
                        pointRadius: 3,
                        pointHoverRadius: 5,
                    },
                ],
            },
            options: {
                responsive: true,
                maintainAspectRatio: false,
                plugins: {
                    legend: {
                        position: "bottom",
                        labels: {
                            color: "#64748b",
                            font: { size: 11 },
                            usePointStyle: true,
                            padding: 15,
                        },
                    },
                    tooltip: {
                        backgroundColor: "rgba(15, 23, 42, 0.9)",
                        titleColor: "#fff",
                        bodyColor: "#fff",
                        padding: 12,
                        cornerRadius: 8,
                        callbacks: {
                            label: (context) => `${context.dataset.label}: ${(context.parsed.y ?? 0).toFixed(2)}`,
                        },
                    },
                },
                scales: {
                    x: {
                        grid: { display: false },
                        ticks: { color: "#64748b", font: { size: 10 } },
                    },
                    y: {
                        grid: { color: "rgba(148, 163, 184, 0.1)" },
                        ticks: {
                            color: "#64748b",
                            font: { size: 10 },
                            callback: (value) => `${value} D`,
                        },
                        reverse: false,
                    },
                },
            },
        });
    }

    onMount(() => {
        loadPrescriptionHistory();
    });

    $effect(() => {
        if (!loadingTimeline && apiPrescriptions.length > 0 && trendChartCanvas && showChart) {
            createTrendChart();
        }
    });
</script>

<svelte:window onkeydown={(e) => { if (e.key === 'Escape') { if (showPrescriptionModal) closePrescriptionModal(); } }} />

<div class="flex h-full">
    <div class="flex-1 p-6 overflow-y-auto">
        <!-- Back Button & Header -->
        <div class="flex items-center gap-4 mb-6" in:fly={{ y: 10, duration: 300 }}>
            <a
                href="/app/patients"
                class="w-10 h-10 flex items-center justify-center rounded-xl bg-white dark:bg-slate-800 border border-slate-200 dark:border-slate-700 text-slate-500 hover:text-teal-600 hover:border-teal-300 dark:hover:border-teal-600 transition"
            >
                <ArrowLeft class="w-5 h-5" />
            </a>
            <div class="flex-1">
                <h1 class="text-2xl font-bold text-slate-800 dark:text-white">
                    {patient?.name || "Pasien"}
                </h1>
                <p class="text-sm text-slate-500 dark:text-slate-400">Detail pasien</p>
            </div>
        </div>

        {#if patient}
            <!-- Patient Info Card -->
            <div class="bg-white dark:bg-slate-800 rounded-2xl shadow-sm border border-slate-200 dark:border-slate-700 p-6 mb-6" in:fly={{ y: 20, duration: 400 }}>
                {#if isEditing}
                    <div class="space-y-4">
                        <div class="grid grid-cols-1 md:grid-cols-2 gap-4">
                            <div>
                                <label class="block text-sm font-semibold text-slate-700 dark:text-slate-300 mb-1.5">Nama *</label>
                                <input
                                    type="text"
                                    bind:value={editForm.name}
                                    class="w-full px-4 py-2.5 bg-slate-50 dark:bg-slate-700 border border-slate-200 dark:border-slate-600 rounded-xl text-sm text-slate-800 dark:text-white focus:border-teal-500 focus:ring-2 focus:ring-teal-500/20 outline-none transition"
                                />
                            </div>
                            <div>
                                <label class="block text-sm font-semibold text-slate-700 dark:text-slate-300 mb-1.5">Telepon</label>
                                <input
                                    type="text"
                                    bind:value={editForm.phone}
                                    class="w-full px-4 py-2.5 bg-slate-50 dark:bg-slate-700 border border-slate-200 dark:border-slate-600 rounded-xl text-sm text-slate-800 dark:text-white focus:border-teal-500 focus:ring-2 focus:ring-teal-500/20 outline-none transition"
                                />
                            </div>
                            <div>
                                <label class="block text-sm font-semibold text-slate-700 dark:text-slate-300 mb-1.5">Email</label>
                                <input
                                    type="email"
                                    bind:value={editForm.email}
                                    class="w-full px-4 py-2.5 bg-slate-50 dark:bg-slate-700 border border-slate-200 dark:border-slate-600 rounded-xl text-sm text-slate-800 dark:text-white focus:border-teal-500 focus:ring-2 focus:ring-teal-500/20 outline-none transition"
                                />
                            </div>
                            <div>
                                <label class="block text-sm font-semibold text-slate-700 dark:text-slate-300 mb-1.5">Alamat</label>
                                <input
                                    type="text"
                                    bind:value={editForm.address}
                                    class="w-full px-4 py-2.5 bg-slate-50 dark:bg-slate-700 border border-slate-200 dark:border-slate-600 rounded-xl text-sm text-slate-800 dark:text-white focus:border-teal-500 focus:ring-2 focus:ring-teal-500/20 outline-none transition"
                                />
                            </div>
                        </div>
                        <div>
                            <label class="block text-sm font-semibold text-slate-700 dark:text-slate-300 mb-1.5">Catatan</label>
                            <textarea
                                bind:value={editForm.notes}
                                rows="2"
                                class="w-full px-4 py-2.5 bg-slate-50 dark:bg-slate-700 border border-slate-200 dark:border-slate-600 rounded-xl text-sm text-slate-800 dark:text-white focus:border-teal-500 focus:ring-2 focus:ring-teal-500/20 outline-none transition resize-none"
                            ></textarea>
                        </div>
                        <div class="flex gap-3">
                            <button
                                onclick={cancelEditing}
                                class="px-4 py-2 border border-slate-200 dark:border-slate-600 text-slate-600 dark:text-slate-400 rounded-xl font-semibold text-sm hover:bg-slate-50 dark:hover:bg-slate-700 transition"
                            >
                                Batal
                            </button>
                            <button
                                onclick={saveEdit}
                                disabled={isSaving}
                                class="flex items-center gap-2 px-4 py-2 bg-teal-600 hover:bg-teal-700 disabled:opacity-50 text-white rounded-xl font-semibold text-sm shadow-lg shadow-teal-500/25 transition"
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
                {:else}
                    <div class="flex items-start gap-5">
                        <div class="w-16 h-16 {getAvatarColor(patient.id)} rounded-2xl flex items-center justify-center text-white font-bold text-xl shrink-0 shadow-lg">
                            {getInitials(patient.name)}
                        </div>
                        <div class="flex-1 min-w-0">
                            <div class="flex items-start justify-between">
                                <div>
                                    <h2 class="text-xl font-bold text-slate-800 dark:text-white">{patient.name}</h2>
                                    <div class="flex items-center gap-1.5 mt-1.5">
                                        <Calendar class="w-3.5 h-3.5 text-slate-400" />
                                        <span class="text-sm text-slate-500 dark:text-slate-400">Bergabung {formatDate(patient.created_at)}</span>
                                    </div>
                                </div>
                                <button
                                    onclick={startEditing}
                                    class="flex items-center gap-1.5 px-3 py-1.5 text-sm font-semibold text-teal-600 dark:text-teal-400 bg-teal-50 dark:bg-teal-900/20 border border-teal-200 dark:border-teal-800 rounded-lg hover:bg-teal-100 dark:hover:bg-teal-900/30 transition"
                                >
                                    <Edit3 class="w-3.5 h-3.5" />
                                    Edit
                                </button>
                            </div>

                            <div class="grid grid-cols-1 md:grid-cols-3 gap-4 mt-4">
                                {#if patient.phone}
                                    <div class="flex items-center gap-2">
                                        <div class="w-8 h-8 bg-slate-100 dark:bg-slate-700 rounded-lg flex items-center justify-center">
                                            <Phone class="w-4 h-4 text-slate-500" />
                                        </div>
                                        <div>
                                            <p class="text-xs text-slate-400 dark:text-slate-500">Telepon</p>
                                            <p class="text-sm font-medium text-slate-700 dark:text-slate-300">{patient.phone}</p>
                                        </div>
                                    </div>
                                {/if}
                                {#if patient.email}
                                    <div class="flex items-center gap-2">
                                        <div class="w-8 h-8 bg-slate-100 dark:bg-slate-700 rounded-lg flex items-center justify-center">
                                            <Mail class="w-4 h-4 text-slate-500" />
                                        </div>
                                        <div>
                                            <p class="text-xs text-slate-400 dark:text-slate-500">Email</p>
                                            <p class="text-sm font-medium text-slate-700 dark:text-slate-300">{patient.email}</p>
                                        </div>
                                    </div>
                                {/if}
                                {#if patient.address}
                                    <div class="flex items-center gap-2">
                                        <div class="w-8 h-8 bg-slate-100 dark:bg-slate-700 rounded-lg flex items-center justify-center">
                                            <MapPin class="w-4 h-4 text-slate-500" />
                                        </div>
                                        <div>
                                            <p class="text-xs text-slate-400 dark:text-slate-500">Alamat</p>
                                            <p class="text-sm font-medium text-slate-700 dark:text-slate-300 line-clamp-1">{patient.address}</p>
                                        </div>
                                    </div>
                                {/if}
                            </div>

                            {#if patient.notes}
                                <div class="mt-4 p-3 bg-slate-50 dark:bg-slate-700/50 rounded-xl border border-slate-100 dark:border-slate-700">
                                    <p class="text-xs font-semibold text-slate-500 dark:text-slate-400 uppercase tracking-wide mb-1">Catatan</p>
                                    <p class="text-sm text-slate-600 dark:text-slate-300">{patient.notes}</p>
                                </div>
                            {/if}
                        </div>
                    </div>
                {/if}
            </div>

            <!-- Prescription Timeline & Chart -->
            <div class="space-y-6">
                <!-- Chart Toggle -->
                {#if apiPrescriptions.length > 1}
                    <div class="flex items-center justify-between">
                        <h2 class="text-sm font-bold text-slate-800 dark:text-white uppercase tracking-wide flex items-center gap-2">
                            <TrendingUp class="w-4 h-4 text-teal-600 dark:text-teal-400" />
                            Trend Analisis
                        </h2>
                        <button
                            onclick={() => showChart = !showChart}
                            class="text-xs font-semibold px-3 py-1.5 rounded-lg border transition {showChart ? 'bg-teal-600 text-white border-teal-600' : 'bg-white dark:bg-slate-800 text-slate-600 dark:text-slate-400 border-slate-200 dark:border-slate-700 hover:border-teal-300'}"
                        >
                            {showChart ? 'Sembunyikan Grafik' : 'Tampilkan Grafik'}
                        </button>
                    </div>

                    {#if showChart}
                        <div class="bg-white dark:bg-slate-800 rounded-2xl shadow-sm border border-slate-200 dark:border-slate-700 p-6" in:fly={{ y: 20, duration: 400 }}>
                            <div class="h-64">
                                <canvas bind:this={trendChartCanvas}></canvas>
                            </div>
                        </div>
                    {/if}
                {/if}

                <!-- Timeline Cards -->
                <div class="bg-white dark:bg-slate-800 rounded-2xl shadow-sm border border-slate-200 dark:border-slate-700 p-6" in:fly={{ y: 20, duration: 400, delay: 100 }}>
                    <div class="flex items-center justify-between mb-5">
                        <h2 class="text-sm font-bold text-slate-800 dark:text-white uppercase tracking-wide flex items-center gap-2">
                            <FileText class="w-4 h-4 text-teal-600 dark:text-teal-400" />
                            Timeline Resep ({loadingTimeline ? '...' : apiPrescriptions.length})
                        </h2>
                        <div class="flex gap-2">
                            <button
                                onclick={openPrescriptionModal}
                                class="flex items-center gap-1.5 px-3 py-1.5 bg-teal-600 hover:bg-teal-700 text-white rounded-lg font-semibold text-sm shadow-sm shadow-teal-500/25 transition"
                            >
                                <Plus class="w-4 h-4" />
                                Tambah Resep
                            </button>
                        </div>
                    </div>

                    {#if loadingTimeline}
                        <div class="flex items-center justify-center py-10">
                            <div class="animate-spin rounded-full h-8 w-8 border-b-2 border-teal-500"></div>
                        </div>
                    {:else if apiPrescriptions.length === 0}
                        <div class="text-center py-10">
                            <div class="w-16 h-16 bg-slate-100 dark:bg-slate-700 rounded-2xl flex items-center justify-center mx-auto mb-3">
                                <Eye class="w-8 h-8 text-slate-300 dark:text-slate-600" />
                            </div>
                            <h3 class="text-sm font-semibold text-slate-600 dark:text-slate-400 mb-1">Belum ada resep</h3>
                            <p class="text-xs text-slate-400 dark:text-slate-500">Tambahkan resep pertama untuk pasien ini</p>
                        </div>
                    {:else}
                        <div class="space-y-4">
                            {#each apiPrescriptions as pres, i (pres.id)}
                                <div
                                    class="border border-slate-200 dark:border-slate-700 rounded-xl p-4 hover:border-teal-200 dark:hover:border-teal-700 transition relative"
                                    in:fly={{ y: 20, duration: 400, delay: i * 50 + 150 }}
                                >
                                    <!-- Significant Change Badge -->
                                    {#if pres.has_significant_change}
                                        <div class="absolute -top-3 -right-3 flex items-center gap-1 bg-red-500 text-white px-2.5 py-1 rounded-full text-xs font-bold shadow-lg shadow-red-500/30 animate-pulse">
                                            <AlertTriangle class="w-3 h-3" />
                                            Perubahan Signifikan
                                        </div>
                                    {/if}

                                    <div class="flex items-center justify-between mb-3">
                                        <div class="flex items-center gap-2">
                                            <div class="w-8 h-8 bg-teal-50 dark:bg-teal-900/20 border border-teal-200 dark:border-teal-800 rounded-lg flex items-center justify-center">
                                                <FileText class="w-4 h-4 text-teal-600 dark:text-teal-400" />
                                            </div>
                                            <div>
                                                <p class="text-sm font-bold text-slate-800 dark:text-white">Resep #{pres.id}</p>
                                                <p class="text-xs text-slate-400 dark:text-slate-500">{formatDate(pres.created_at)}</p>
                                            </div>
                                        </div>
                                        <div class="flex items-center gap-2">
                                            {#if pres.invoice_no}
                                                <a
                                                    href="/app/pos/orders/{pres.order_id}"
                                                    class="text-xs font-semibold text-teal-600 dark:text-teal-400 bg-teal-50 dark:bg-teal-900/20 px-2.5 py-1 rounded-md border border-teal-200 dark:border-teal-800 hover:bg-teal-100 dark:hover:bg-teal-900/30 transition"
                                                >
                                                    {pres.invoice_no}
                                                </a>
                                            {/if}
                                            <button
                                                onclick={() => exportPrescription(pres.id)}
                                                class="flex items-center gap-1.5 px-2.5 py-1.5 bg-green-600 hover:bg-green-700 text-white rounded-lg text-xs font-semibold transition"
                                                title="Export PDF"
                                            >
                                                <Download class="w-3.5 h-3.5" />
                                                PDF
                                            </button>
                                        </div>
                                    </div>

                                    {#if hasPrescriptionData(pres)}
                                        <div class="grid grid-cols-2 gap-4">
                                            <!-- OD (Right Eye) -->
                                            <div class="bg-slate-50 dark:bg-slate-700/50 rounded-lg p-3">
                                                <div class="bg-slate-100 dark:bg-slate-700 px-2.5 py-1 rounded-md font-bold text-xs text-slate-700 dark:text-slate-300 mb-2 inline-block">
                                                    R (OD) Kanan
                                                </div>
                                                <div class="grid grid-cols-4 gap-2 text-center">
                                                    <div>
                                                        <p class="text-[10px] font-bold text-slate-400 dark:text-slate-500 uppercase">SPH</p>
                                                        <p class="text-sm font-mono font-semibold text-slate-800 dark:text-white">{pres.sph_od || '-'}</p>
                                                    </div>
                                                    <div>
                                                        <p class="text-[10px] font-bold text-slate-400 dark:text-slate-500 uppercase">CYL</p>
                                                        <p class="text-sm font-mono font-semibold text-slate-800 dark:text-white">{pres.cyl_od || '-'}</p>
                                                    </div>
                                                    <div>
                                                        <p class="text-[10px] font-bold text-slate-400 dark:text-slate-500 uppercase">AXIS</p>
                                                        <p class="text-sm font-mono font-semibold text-slate-800 dark:text-white">{pres.axis_od || '-'}</p>
                                                    </div>
                                                    <div>
                                                        <p class="text-[10px] font-bold text-slate-400 dark:text-slate-500 uppercase">PD</p>
                                                        <p class="text-sm font-mono font-semibold text-slate-800 dark:text-white">{pres.pd_od || '-'}</p>
                                                    </div>
                                                </div>
                                            </div>
                                            <!-- OS (Left Eye) -->
                                            <div class="bg-slate-50 dark:bg-slate-700/50 rounded-lg p-3">
                                                <div class="bg-slate-100 dark:bg-slate-700 px-2.5 py-1 rounded-md font-bold text-xs text-slate-700 dark:text-slate-300 mb-2 inline-block">
                                                    L (OS) Kiri
                                                </div>
                                                <div class="grid grid-cols-4 gap-2 text-center">
                                                    <div>
                                                        <p class="text-[10px] font-bold text-slate-400 dark:text-slate-500 uppercase">SPH</p>
                                                        <p class="text-sm font-mono font-semibold text-slate-800 dark:text-white">{pres.sph_os || '-'}</p>
                                                    </div>
                                                    <div>
                                                        <p class="text-[10px] font-bold text-slate-400 dark:text-slate-500 uppercase">CYL</p>
                                                        <p class="text-sm font-mono font-semibold text-slate-800 dark:text-white">{pres.cyl_os || '-'}</p>
                                                    </div>
                                                    <div>
                                                        <p class="text-[10px] font-bold text-slate-400 dark:text-slate-500 uppercase">AXIS</p>
                                                        <p class="text-sm font-mono font-semibold text-slate-800 dark:text-white">{pres.axis_os || '-'}</p>
                                                    </div>
                                                    <div>
                                                        <p class="text-[10px] font-bold text-slate-400 dark:text-slate-500 uppercase">PD</p>
                                                        <p class="text-sm font-mono font-semibold text-slate-800 dark:text-white">{pres.pd_os || '-'}</p>
                                                    </div>
                                                </div>
                                            </div>
                                        </div>
                                    {:else}
                                        <p class="text-sm text-slate-400 dark:text-slate-500 text-center py-2">Tidak ada data resep</p>
                                    {/if}
                                </div>
                            {/each}
                        </div>
                    {/if}
                </div>
            </div>
        {/if}
    </div>
</div>

<!-- Add Prescription Modal -->
{#if showPrescriptionModal}
    <div class="fixed inset-0 z-50 flex items-center justify-center p-4" in:fly={{ y: -10, duration: 200 }}>
        <!-- svelte-ignore a11y_click_events_have_key_events a11y_no_static_element_interactions -->
        <div class="absolute inset-0 bg-black/50 backdrop-blur-sm" onclick={closePrescriptionModal}></div>
        <div class="relative bg-white dark:bg-slate-800 rounded-2xl shadow-2xl border border-slate-200 dark:border-slate-700 w-full max-w-lg max-h-[90vh] overflow-y-auto">
            <div class="p-6">
                <div class="flex items-center justify-between mb-6">
                    <h2 class="text-xl font-bold text-slate-800 dark:text-white">Tambah Resep Baru</h2>
                    <button onclick={closePrescriptionModal} class="text-slate-400 hover:text-slate-600 dark:hover:text-slate-300 transition">
                        <X class="w-5 h-5" />
                    </button>
                </div>

                <form onsubmit={handleAddPrescription} class="space-y-5">
                    <!-- OD (Right Eye) -->
                    <div>
                        <div class="bg-slate-100 dark:bg-slate-700 px-3 py-1.5 rounded-md font-bold text-xs text-slate-700 dark:text-slate-300 inline-block mb-3">
                            R (OD) Kanan
                        </div>
                        <div class="grid grid-cols-4 gap-2">
                            <div>
                                <label class="text-[10px] font-bold text-slate-500 dark:text-slate-400 uppercase">SPH</label>
                                <input
                                    type="number"
                                    step="0.25"
                                    bind:value={newPrescription.sph_od}
                                    class="w-full mt-1 px-3 py-2 bg-slate-50 dark:bg-slate-700 border border-slate-200 dark:border-slate-600 rounded-lg text-sm font-mono text-center text-slate-800 dark:text-white focus:border-teal-500 focus:ring-2 focus:ring-teal-500/20 outline-none transition"
                                />
                            </div>
                            <div>
                                <label class="text-[10px] font-bold text-slate-500 dark:text-slate-400 uppercase">CYL</label>
                                <input
                                    type="number"
                                    step="0.25"
                                    bind:value={newPrescription.cyl_od}
                                    class="w-full mt-1 px-3 py-2 bg-slate-50 dark:bg-slate-700 border border-slate-200 dark:border-slate-600 rounded-lg text-sm font-mono text-center text-slate-800 dark:text-white focus:border-teal-500 focus:ring-2 focus:ring-teal-500/20 outline-none transition"
                                />
                            </div>
                            <div>
                                <label class="text-[10px] font-bold text-slate-500 dark:text-slate-400 uppercase">AXIS</label>
                                <input
                                    type="number"
                                    bind:value={newPrescription.axis_od}
                                    class="w-full mt-1 px-3 py-2 bg-slate-50 dark:bg-slate-700 border border-slate-200 dark:border-slate-600 rounded-lg text-sm font-mono text-center text-slate-800 dark:text-white focus:border-teal-500 focus:ring-2 focus:ring-teal-500/20 outline-none transition"
                                />
                            </div>
                            <div>
                                <label class="text-[10px] font-bold text-slate-500 dark:text-slate-400 uppercase">PD</label>
                                <input
                                    type="number"
                                    step="0.5"
                                    bind:value={newPrescription.pd_od}
                                    class="w-full mt-1 px-3 py-2 bg-slate-50 dark:bg-slate-700 border border-slate-200 dark:border-slate-600 rounded-lg text-sm font-mono text-center text-slate-800 dark:text-white focus:border-teal-500 focus:ring-2 focus:ring-teal-500/20 outline-none transition"
                                />
                            </div>
                        </div>
                    </div>

                    <!-- OS (Left Eye) -->
                    <div>
                        <div class="bg-slate-100 dark:bg-slate-700 px-3 py-1.5 rounded-md font-bold text-xs text-slate-700 dark:text-slate-300 inline-block mb-3">
                            L (OS) Kiri
                        </div>
                        <div class="grid grid-cols-4 gap-2">
                            <div>
                                <label class="text-[10px] font-bold text-slate-500 dark:text-slate-400 uppercase">SPH</label>
                                <input
                                    type="number"
                                    step="0.25"
                                    bind:value={newPrescription.sph_os}
                                    class="w-full mt-1 px-3 py-2 bg-slate-50 dark:bg-slate-700 border border-slate-200 dark:border-slate-600 rounded-lg text-sm font-mono text-center text-slate-800 dark:text-white focus:border-teal-500 focus:ring-2 focus:ring-teal-500/20 outline-none transition"
                                />
                            </div>
                            <div>
                                <label class="text-[10px] font-bold text-slate-500 dark:text-slate-400 uppercase">CYL</label>
                                <input
                                    type="number"
                                    step="0.25"
                                    bind:value={newPrescription.cyl_os}
                                    class="w-full mt-1 px-3 py-2 bg-slate-50 dark:bg-slate-700 border border-slate-200 dark:border-slate-600 rounded-lg text-sm font-mono text-center text-slate-800 dark:text-white focus:border-teal-500 focus:ring-2 focus:ring-teal-500/20 outline-none transition"
                                />
                            </div>
                            <div>
                                <label class="text-[10px] font-bold text-slate-500 dark:text-slate-400 uppercase">AXIS</label>
                                <input
                                    type="number"
                                    bind:value={newPrescription.axis_os}
                                    class="w-full mt-1 px-3 py-2 bg-slate-50 dark:bg-slate-700 border border-slate-200 dark:border-slate-600 rounded-lg text-sm font-mono text-center text-slate-800 dark:text-white focus:border-teal-500 focus:ring-2 focus:ring-teal-500/20 outline-none transition"
                                />
                            </div>
                            <div>
                                <label class="text-[10px] font-bold text-slate-500 dark:text-slate-400 uppercase">PD</label>
                                <input
                                    type="number"
                                    step="0.5"
                                    bind:value={newPrescription.pd_os}
                                    class="w-full mt-1 px-3 py-2 bg-slate-50 dark:bg-slate-700 border border-slate-200 dark:border-slate-600 rounded-lg text-sm font-mono text-center text-slate-800 dark:text-white focus:border-teal-500 focus:ring-2 focus:ring-teal-500/20 outline-none transition"
                                />
                            </div>
                        </div>
                    </div>

                    <div class="flex gap-3 pt-2">
                        <button
                            type="button"
                            onclick={closePrescriptionModal}
                            class="flex-1 py-2.5 border border-slate-200 dark:border-slate-600 text-slate-600 dark:text-slate-400 rounded-xl font-semibold text-sm hover:bg-slate-50 dark:hover:bg-slate-700 transition"
                        >
                            Batal
                        </button>
                        <button
                            type="submit"
                            disabled={isSubmittingPrescription}
                            class="flex-1 py-2.5 bg-teal-600 hover:bg-teal-700 disabled:opacity-50 disabled:cursor-not-allowed text-white rounded-xl font-semibold text-sm shadow-lg shadow-teal-500/25 transition"
                        >
                            {#if isSubmittingPrescription}
                                <div class="flex items-center justify-center gap-2">
                                    <div class="w-4 h-4 border-2 border-white border-t-transparent rounded-full animate-spin"></div>
                                    Menyimpan...
                                </div>
                            {:else}
                                Simpan Resep
                            {/if}
                        </button>
                    </div>
                </form>
            </div>
        </div>
    </div>
{/if}