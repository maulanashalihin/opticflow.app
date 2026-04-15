<script lang="ts">
    import { Upload, Trash2, GripVertical } from "lucide-svelte";
    import { fly } from "svelte/transition";
    import { createEventDispatcher } from "svelte";

    interface Props {
        images?: string[];
        frameId?: number;
        maxImages?: number;
        disabled?: boolean;
    }

    let {
        images = [],
        frameId,
        maxImages = 5,
        disabled = false,
    }: Props = $props();

    let localImages = $state<string[]>([...images]);
    let isDragging = $state(false);
    let isUploading = $state(false);
    let dragIndex = $state<number | null>(null);

    $effect(() => {
        localImages = [...images];
    });

    const dispatch = createEventDispatcher<{
        change: string[];
        upload: { file: File; index: number };
        remove: { url: string; index: number };
        reorder: { images: string[] };
    }>();

    function getCsrfToken(): string | null {
        const match = document.cookie.match(/csrf_token=([^;]+)/);
        return match ? match[1] : null;
    }

    function handleFileSelect(files: FileList | null | undefined) {
        if (!files || !frameId || disabled) return;

        const newFiles = Array.from(files).filter(
            (file) => file.type.startsWith("image/") && file.size <= 5 * 1024 * 1024
        );

        if (newFiles.length === 0) return;

        const availableSlots = maxImages - localImages.length;
        const filesToUpload = newFiles.slice(0, availableSlots);

        filesToUpload.forEach((file, index) => {
            dispatch("upload", { file, index: localImages.length + index });
        });
    }

    async function handleDrop(e: DragEvent) {
        e.preventDefault();
        isDragging = false;

        if (!frameId || disabled) return;

        const files = e.dataTransfer?.files;
        handleFileSelect(files);
    }

    function handleDragOver(e: DragEvent) {
        e.preventDefault();
        if (!disabled) {
            isDragging = true;
        }
    }

    function handleDragLeave() {
        isDragging = false;
    }

    async function uploadImage(file: File) {
        if (!frameId) return;

        isUploading = true;
        try {
            const formData = new FormData();
            formData.append("file", file);

            const response = await fetch(`/app/frames/${frameId}/images`, {
                method: "POST",
                headers: { "X-CSRF-Token": getCsrfToken() || "" },
                body: formData,
            });

            if (response.ok) {
                const data = await response.json();
                localImages = [...localImages, data.url];
                dispatch("change", localImages);
            } else {
                const error = await response.json();
                alert(error.error || "Gagal mengupload gambar");
            }
        } catch (err) {
            console.error("Upload failed:", err);
            alert("Gagal mengupload gambar");
        } finally {
            isUploading = false;
        }
    }

    async function removeImage(url: string, index: number) {
        if (!frameId) return;

        try {
            const response = await fetch(`/app/frames/${frameId}/images?image=${encodeURIComponent(url)}`, {
                method: "DELETE",
                headers: { "X-CSRF-Token": getCsrfToken() || "" },
            });

            if (response.ok) {
                localImages = localImages.filter((_, i) => i !== index);
                dispatch("change", localImages);
                dispatch("remove", { url, index });
            } else {
                const error = await response.json();
                alert(error.error || "Gagal menghapus gambar");
            }
        } catch (err) {
            console.error("Delete failed:", err);
            alert("Gagal menghapus gambar");
        }
    }

    function handleDragStart(index: number) {
        dragIndex = index;
    }

    function handleDragOverImage(e: DragEvent, index: number) {
        e.preventDefault();
        if (dragIndex === null || dragIndex === index) return;
    }

    function handleDropImage(e: DragEvent, targetIndex: number) {
        e.preventDefault();
        if (dragIndex === null || dragIndex === targetIndex) return;

        const newImages = [...localImages];
        const [removed] = newImages.splice(dragIndex, 1);
        newImages.splice(targetIndex, 0, removed);

        localImages = newImages;
        dragIndex = null;

        dispatch("change", localImages);
        dispatch("reorder", { images: localImages });

        // Send reorder request to server
        reorderImagesOnServer(localImages);
    }

    function handleDragEnd() {
        dragIndex = null;
    }

    async function reorderImagesOnServer(imageOrder: string[]) {
        if (!frameId) return;

        try {
            await fetch(`/app/frames/${frameId}/images/reorder`, {
                method: "PUT",
                headers: {
                    "Content-Type": "application/json",
                    "X-CSRF-Token": getCsrfToken() || "",
                },
                body: JSON.stringify({ images: imageOrder }),
            });
        } catch (err) {
            console.error("Reorder failed:", err);
        }
    }

    function canUpload() {
        return localImages.length < maxImages && !disabled && frameId;
    }
</script>

<div class="space-y-4">
    {#if canUpload()}
        <div
            class="relative border-2 border-dashed rounded-xl p-6 text-center transition-colors {isDragging ? 'border-teal-500 bg-teal-50 dark:bg-teal-900/20' : 'border-slate-300 dark:border-slate-600 hover:border-teal-400'}"
            ondragover={handleDragOver}
            ondragleave={handleDragLeave}
            ondrop={handleDrop}
        >
                <input
                    type="file"
                    accept="image/*"
                    multiple
                    disabled={isUploading || disabled}
                    onchange={(e) => {
                        const target = e.target as HTMLInputElement;
                        handleFileSelect(target?.files);
                    }}
                    class="absolute inset-0 w-full h-full opacity-0 cursor-pointer disabled:cursor-not-allowed"
                />
            
            <div class="flex flex-col items-center gap-2">
                {#if isUploading}
                    <div class="w-8 h-8 border-2 border-teal-600 border-t-transparent rounded-full animate-spin"></div>
                    <p class="text-sm text-slate-600 dark:text-slate-400">Mengupload...</p>
                {:else}
                    <Upload class="w-8 h-8 text-slate-400" />
                    <div>
                        <p class="text-sm font-medium text-slate-700 dark:text-slate-300">
                            Drag & drop foto atau klik untuk upload
                        </p>
                        <p class="text-xs text-slate-500 dark:text-slate-400 mt-1">
                            Maksimal {maxImages} foto (max 5MB per file)
                        </p>
                    </div>
                {/if}
            </div>
        </div>
    {/if}

    {#if localImages.length > 0}
        <div class="grid grid-cols-2 md:grid-cols-3 gap-3">
            {#each localImages as image, index (image)}
                <div
                    class="group relative aspect-square rounded-xl overflow-hidden border border-slate-200 dark:border-slate-700 bg-slate-100 dark:bg-slate-800"
                    transition:fly={{ y: 0, duration: 200 }}
                    draggable={!disabled}
                    ondragstart={() => handleDragStart(index)}
                    ondragover={(e) => handleDragOverImage(e, index)}
                    ondrop={(e) => handleDropImage(e, index)}
                    ondragend={handleDragEnd}
                >
                    <img
                        src={image}
                        alt="Frame photo {index + 1}"
                        class="w-full h-full object-cover"
                        loading="lazy"
                    />
                    
                    {#if !disabled}
                        <div class="absolute inset-0 bg-black/50 opacity-0 group-hover:opacity-100 transition-opacity flex items-center justify-center gap-2">
                            {#if index > 0}
                                <button
                                    onclick={() => {
                                        const newImages = [...localImages];
                                        [newImages[index - 1], newImages[index]] = [newImages[index], newImages[index - 1]];
                                        localImages = newImages;
                                        dispatch("change", localImages);
                                        reorderImagesOnServer(localImages);
                                    }}
                                    class="p-2 bg-white/90 rounded-lg hover:bg-white transition"
                                    title="Move left"
                                >
                                    <GripVertical class="w-4 h-4 text-slate-700" />
                                </button>
                            {/if}
                            
                            <button
                                onclick={() => removeImage(image, index)}
                                class="p-2 bg-red-500/90 rounded-lg hover:bg-red-500 transition"
                                title="Delete"
                            >
                                <Trash2 class="w-4 h-4 text-white" />
                            </button>
                        </div>
                    {/if}
                    
                    {#if index === 0}
                        <div class="absolute top-2 left-2 px-2 py-1 bg-teal-600 text-white text-xs font-medium rounded-md">
                            Utama
                        </div>
                    {/if}
                </div>
            {/each}
        </div>
    {/if}
</div>
