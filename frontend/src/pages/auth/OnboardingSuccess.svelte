<script lang="ts">
    import { CheckCircle, Copy, ExternalLink, Terminal } from "lucide-svelte";

    interface Props {
        slug: string;
        tenantName: string;
        tenantURL: string;
    }

    let { slug, tenantName, tenantURL }: Props = $props();
    
    let copiedCommand = $state(false);

    const setupCommand = `sudo ./scripts/manage-hosts.sh add ${slug}`;

    async function copyCommand() {
        try {
            if (navigator.clipboard) {
                await navigator.clipboard.writeText(setupCommand);
            } else {
                // Fallback untuk browser yang tidak mendukung Clipboard API
                const textarea = document.createElement('textarea');
                textarea.value = setupCommand;
                textarea.style.position = 'fixed';
                textarea.style.opacity = '0';
                document.body.appendChild(textarea);
                textarea.select();
                document.execCommand('copy');
                document.body.removeChild(textarea);
            }
            copiedCommand = true;
            setTimeout(() => {
                copiedCommand = false;
            }, 2000);
        } catch (err) {
            console.error('Failed to copy:', err);
        }
    }
</script>

<svelte:head>
    <title>Toko Berhasil Dibuat - OpticFlow</title>
</svelte:head>

<section class="min-h-screen bg-gradient-to-br from-slate-900 via-slate-800 to-slate-900 flex items-center justify-center p-6">
    <div class="absolute inset-0 overflow-hidden pointer-events-none">
        <div class="absolute -top-40 -right-40 w-80 h-80 bg-teal-500/20 rounded-full blur-3xl"></div>
        <div class="absolute -bottom-40 -left-40 w-80 h-80 bg-teal-500/20 rounded-full blur-3xl"></div>
    </div>

    <div class="w-full max-w-2xl relative z-10">
        <!-- Success Card -->
        <div class="bg-slate-800/50 backdrop-blur-xl rounded-2xl border border-slate-700/50 p-8 shadow-2xl">
            <!-- Success Icon -->
            <div class="text-center mb-8">
                <div class="inline-flex items-center justify-center w-20 h-20 rounded-full bg-teal-500/20 mb-6">
                    <CheckCircle class="w-10 h-10 text-teal-400" />
                </div>
                <h1 class="text-3xl font-bold text-white mb-2">
                    🎉 Toko Berhasil Dibuat!
                </h1>
                <p class="text-slate-400 text-lg">
                    <span class="font-semibold text-white">{tenantName}</span> siap digunakan
                </p>
            </div>

            <!-- Tenant Info -->
            <div class="bg-slate-900/50 rounded-xl p-6 border border-slate-700/50 mb-8">
                <div class="space-y-4">
                    <div>
                        <div class="text-sm text-slate-400 mb-1">Nama Toko</div>
                        <div class="text-lg font-semibold text-white">{tenantName}</div>
                    </div>
                    <div>
                        <div class="text-sm text-slate-400 mb-1">Slug/Domain</div>
                        <div class="text-lg font-mono text-teal-400">{slug}.opticflow.test</div>
                    </div>
                </div>
            </div>

            <!-- Setup Instructions -->
            <div class="bg-gradient-to-br from-amber-500/10 to-orange-500/10 rounded-xl p-6 border border-amber-500/20 mb-8">
                <h2 class="text-xl font-bold text-white mb-4 flex items-center gap-2">
                    <Terminal class="w-5 h-5 text-amber-400" />
                    Langkah Selanjutnya
                </h2>
                
                <div class="space-y-4">
                    <p class="text-slate-300">
                        Untuk mengakses toko Anda, jalankan perintah berikut di terminal:
                    </p>
                    
                    <!-- Command Box -->
                    <div class="relative">
                        <div class="bg-slate-900 rounded-lg p-4 border border-slate-700 font-mono text-sm">
                            <code class="text-teal-400">{setupCommand}</code>
                        </div>
                        <button
                            onclick={copyCommand}
                            class="absolute top-2 right-2 p-2 rounded-lg bg-slate-800 hover:bg-slate-700 transition-colors border border-slate-700"
                            title="Copy command"
                        >
                            {#if copiedCommand}
                                <CheckCircle class="w-4 h-4 text-green-400" />
                            {:else}
                                <Copy class="w-4 h-4 text-slate-400" />
                            {/if}
                        </button>
                    </div>
                    
                    {#if copiedCommand}
                        <p class="text-green-400 text-sm flex items-center gap-2">
                            <CheckCircle class="w-4 h-4" />
                            Command berhasil di-copy!
                        </p>
                    {/if}
                    
                    <div class="text-slate-400 text-sm space-y-2">
                        <p>Setelah menjalankan command di atas, akses toko Anda di:</p>
                        <a
                            href={tenantURL + "/app/dashboard"}
                            target="_blank"
                            class="inline-flex items-center gap-2 text-teal-400 hover:text-teal-300 font-semibold transition-colors"
                        >
                            <ExternalLink class="w-4 h-4" />
                            {tenantURL}/app/dashboard
                        </a>
                    </div>
                </div>
            </div>

            <!-- Quick Tips -->
            <div class="bg-slate-900/30 rounded-xl p-6 border border-slate-700/30">
                <h3 class="font-semibold text-white mb-3">💡 Tips:</h3>
                <ul class="space-y-2 text-slate-400 text-sm">
                    <li class="flex items-start gap-2">
                        <span class="text-teal-400 mt-1">•</span>
                        <span>Command hanya perlu dijalankan sekali per toko</span>
                    </li>
                    <li class="flex items-start gap-2">
                        <span class="text-teal-400 mt-1">•</span>
                        <span>Butuh sudo access untuk edit /etc/hosts</span>
                    </li>
                    <li class="flex items-start gap-2">
                        <span class="text-teal-400 mt-1">•</span>
                        <span>Jika domain tidak bisa diakses, flush DNS cache browser Anda</span>
                    </li>
                </ul>
            </div>

            <!-- CTA Button -->
            <div class="mt-8">
                <a
                    href={tenantURL + "/app/dashboard"}
                    class="block w-full py-4 px-6 bg-gradient-to-r from-teal-500 to-teal-600 text-white font-bold text-lg rounded-xl hover:from-teal-600 hover:to-teal-700 transition-all text-center shadow-lg shadow-teal-500/25"
                >
                    Buka Toko Anda →
                </a>
                <p class="text-center text-slate-500 text-sm mt-3">
                    Atau jalankan command di atas terlebih dahulu
                </p>
            </div>
        </div>
    </div>
</section>
