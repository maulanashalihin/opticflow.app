<script lang="ts">
    import { page } from "@inertiajs/svelte";
    import { Shield, Users, Plus, Pencil, Trash2, Check, X } from "lucide-svelte";

    interface Props {
        roles: Role[];
        user_name?: string;
    }

    interface Role {
        id: number;
        tenant_id: number;
        name: string;
        display_name: string;
        description: string;
        permissions: string; // JSON array
        is_system: boolean;
        created_at: string;
        updated_at: string;
    }

    let { roles = [], user_name = "Admin" }: Props = $props();

    let showAddModal = $state(false);
    let showEditModal = $state(false);
    let selectedRole = $state<Role | null>(null);
    let isSubmitting = $state(false);

    const allPermissions = [
        { module: "pos", actions: ["view", "create", "update", "delete"] },
        { module: "customers", actions: ["view", "create", "update", "delete"] },
        { module: "orders", actions: ["view", "create", "update", "delete"] },
        { module: "inventory", actions: ["view", "create", "update", "delete"] },
        { module: "lab", actions: ["view", "update"] },
        { module: "reports", actions: ["view", "export"] },
        { module: "roles", actions: ["view", "create", "update", "delete"] },
        { module: "users", actions: ["view", "create", "update", "delete"] },
        { module: "settings", actions: ["view", "update"] },
    ];

    function parsePermissions(permStr: string): string[] {
        try {
            return JSON.parse(permStr);
        } catch {
            return [];
        }
    }

    function formatPermissions(permStr: string): string {
        const perms = parsePermissions(permStr);
        if (perms.includes("*")) return "All Access";
        if (perms.length === 0) return "No Permissions";
        return perms.map(p => p.replace(/:/g, " → ")).join(", ");
    }

    function openEditModal(role: Role) {
        selectedRole = { ...role };
        showEditModal = true;
    }

    function closeEditModal() {
        selectedRole = null;
        showEditModal = false;
    }

    function togglePermission(permission: string) {
        if (!selectedRole) return;

        const current = parsePermissions(selectedRole.permissions);
        const index = current.indexOf(permission);

        if (index > -1) {
            current.splice(index, 1);
        } else {
            current.push(permission);
        }

        selectedRole = {
            ...selectedRole,
            permissions: JSON.stringify(current),
        };
    }

    function toggleModule(module: string) {
        if (!selectedRole) return;

        const current = parsePermissions(selectedRole.permissions);
        const modulePerms = allPermissions
            .find(m => m.module === module)
            ?.actions.map(a => `${module}:${a}`) || [];

        const allExist = modulePerms.every(p => current.includes(p));

        if (allExist) {
            // Remove all module permissions
            const filtered = current.filter(p => !p.startsWith(`${module}:`));
            selectedRole = {
                ...selectedRole,
                permissions: JSON.stringify(filtered),
            };
        } else {
            // Add all module permissions
            modulePerms.forEach(p => {
                if (!current.includes(p)) {
                    current.push(p);
                }
            });
            selectedRole = {
                ...selectedRole,
                permissions: JSON.stringify(current),
            };
        }
    }

    function isPermissionSelected(permission: string): boolean {
        if (!selectedRole) return false;
        const current = parsePermissions(selectedRole.permissions);
        return current.includes(permission);
    }

    function isModuleSelected(module: string): boolean {
        if (!selectedRole) return false;
        const current = parsePermissions(selectedRole.permissions);
        const modulePerms = allPermissions
            .find(m => m.module === module)
            ?.actions.map(a => `${module}:${a}`) || [];
        return modulePerms.every(p => current.includes(p));
    }

    function hasWildcardPermission(): boolean {
        if (!selectedRole) return false;
        const current = parsePermissions(selectedRole.permissions);
        return current.includes("*");
    }

    function toggleWildcard() {
        if (!selectedRole) return;

        const current = parsePermissions(selectedRole.permissions);
        const index = current.indexOf("*");

        if (index > -1) {
            current.splice(index, 1);
        } else {
            current.splice(0, current.length, "*");
        }

        selectedRole = {
            ...selectedRole,
            permissions: JSON.stringify(current),
        };
    }
</script>

<svelte:head>
    <title>Role Management - OpticFlow</title>
</svelte:head>

<div class="min-h-screen bg-gray-50 dark:bg-slate-900">
    <!-- Header -->
    <div class="bg-white dark:bg-slate-800 border-b border-gray-200 dark:border-slate-700">
        <div class="px-6 py-4">
            <div class="flex items-center justify-between">
                <div>
                    <h1 class="text-2xl font-bold text-gray-900 dark:text-white">Role Management</h1>
                    <p class="text-sm text-gray-500 dark:text-slate-400 mt-1">
                        Kelola roles dan permissions untuk tim Anda
                    </p>
                </div>
                <button
                    onclick={() => showAddModal = true}
                    class="inline-flex items-center px-4 py-2 bg-teal-600 hover:bg-teal-700 text-white rounded-xl text-sm font-medium transition-colors"
                >
                    <Plus class="w-4 h-4 mr-2" />
                    Tambah Role
                </button>
            </div>
        </div>
    </div>

    <div class="p-6">
        <!-- Roles Grid -->
        <div class="grid gap-4 md:grid-cols-2 lg:grid-cols-3">
            {#each roles as role}
                <div class="bg-white dark:bg-slate-800 rounded-2xl border border-gray-200 dark:border-slate-700 p-5 hover:shadow-lg transition-shadow">
                    <div class="flex items-start justify-between mb-3">
                        <div class="flex items-center gap-3">
                            <div class="w-10 h-10 rounded-xl bg-teal-100 dark:bg-teal-900/30 flex items-center justify-center">
                                <Shield class="w-5 h-5 text-teal-600 dark:text-teal-400" />
                            </div>
                            <div>
                                <h3 class="font-semibold text-gray-900 dark:text-white">{role.display_name}</h3>
                                <p class="text-xs text-gray-500 dark:text-slate-400">{role.name}</p>
                            </div>
                        </div>
                        {#if role.is_system}
                            <span class="inline-flex items-center px-2 py-1 rounded-lg text-xs font-medium bg-blue-100 text-blue-800 dark:bg-blue-900/30 dark:text-blue-400">
                                System
                            </span>
                        {/if}
                    </div>

                    <p class="text-sm text-gray-600 dark:text-slate-400 mb-4 line-clamp-2">
                        {role.description || "No description"}
                    </p>

                    <div class="flex items-center gap-2 text-xs text-gray-500 dark:text-slate-400 mb-4">
                        <Users class="w-3.5 h-3.5" />
                        <span>{formatPermissions(role.permissions)}</span>
                    </div>

                    <div class="flex gap-2">
                        <button
                            onclick={() => openEditModal(role)}
                            class="flex-1 inline-flex items-center justify-center px-3 py-2 bg-gray-100 dark:bg-slate-700 hover:bg-gray-200 dark:hover:bg-slate-600 text-gray-700 dark:text-slate-300 rounded-lg text-sm font-medium transition-colors"
                        >
                            <Pencil class="w-3.5 h-3.5 mr-1.5" />
                            Edit
                        </button>
                        {#if !role.is_system}
                            <button
                                class="inline-flex items-center justify-center px-3 py-2 bg-red-100 dark:bg-red-900/30 hover:bg-red-200 dark:hover:bg-red-900/50 text-red-700 dark:text-red-400 rounded-lg text-sm font-medium transition-colors"
                            >
                                <Trash2 class="w-3.5 h-3.5" />
                            </button>
                        {/if}
                    </div>
                </div>
            {/each}
        </div>

        {#if roles.length === 0}
            <div class="text-center py-12">
                <Shield class="w-16 h-16 mx-auto text-gray-300 dark:text-slate-600 mb-4" />
                <h3 class="text-lg font-medium text-gray-900 dark:text-white mb-2">
                    Belum ada role
                </h3>
                <p class="text-gray-500 dark:text-slate-400 mb-4">
                    Buat role pertama Anda untuk mulai mengelola permissions
                </p>
                <button
                    onclick={() => showAddModal = true}
                    class="inline-flex items-center px-4 py-2 bg-teal-600 hover:bg-teal-700 text-white rounded-xl text-sm font-medium transition-colors"
                >
                    <Plus class="w-4 h-4 mr-2" />
                    Tambah Role
                </button>
            </div>
        {/if}
    </div>
</div>

<!-- Edit Modal -->
{#if showEditModal && selectedRole}
    <div class="fixed inset-0 z-50 flex items-center justify-center p-4">
        <div class="absolute inset-0 bg-black/50 backdrop-blur-sm" onclick={closeEditModal}></div>
        <div class="relative bg-white dark:bg-slate-800 rounded-2xl shadow-2xl border border-gray-200 dark:border-slate-700 w-full max-w-4xl max-h-[90vh] overflow-y-auto">
            <div class="p-6">
                <div class="flex items-center justify-between mb-6">
                    <h2 class="text-xl font-bold text-gray-900 dark:text-white">
                        Edit Role: {selectedRole.display_name}
                    </h2>
                    <button
                        onclick={closeEditModal}
                        class="text-gray-400 hover:text-gray-600 dark:hover:text-gray-300"
                    >
                        <X class="w-6 h-6" />
                    </button>
                </div>

                <div class="space-y-6">
                    <!-- Role Info -->
                    <div class="grid grid-cols-2 gap-4">
                        <div>
                            <label class="block text-sm font-medium text-gray-700 dark:text-slate-300 mb-1">
                                Display Name
                            </label>
                            <input
                                type="text"
                                bind:value={selectedRole.display_name}
                                class="w-full px-3 py-2 rounded-lg border border-gray-300 dark:border-slate-600 bg-white dark:bg-slate-700 text-gray-900 dark:text-white focus:outline-none focus:ring-2 focus:ring-teal-500"
                            />
                        </div>
                        <div>
                            <label class="block text-sm font-medium text-gray-700 dark:text-slate-300 mb-1">
                                Name (System)
                            </label>
                            <input
                                type="text"
                                value={selectedRole.name}
                                disabled
                                class="w-full px-3 py-2 rounded-lg border border-gray-300 dark:border-slate-600 bg-gray-100 dark:bg-slate-700 text-gray-500 dark:text-slate-400"
                            />
                        </div>
                    </div>

                    <div>
                        <label class="block text-sm font-medium text-gray-700 dark:text-slate-300 mb-1">
                            Description
                        </label>
                        <textarea
                            bind:value={selectedRole.description}
                            rows="2"
                            class="w-full px-3 py-2 rounded-lg border border-gray-300 dark:border-slate-600 bg-white dark:bg-slate-700 text-gray-900 dark:text-white focus:outline-none focus:ring-2 focus:ring-teal-500"
                        ></textarea>
                    </div>

                    <!-- Permissions -->
                    <div>
                        <div class="flex items-center justify-between mb-3">
                            <label class="block text-sm font-medium text-gray-700 dark:text-slate-300">
                                Permissions
                            </label>
                            <button
                                onclick={toggleWildcard}
                                class="inline-flex items-center px-3 py-1.5 rounded-lg text-sm font-medium {hasWildcardPermission()
                                    ? 'bg-teal-600 text-white'
                                    : 'bg-gray-100 dark:bg-slate-700 text-gray-700 dark:text-slate-300'}"
                            >
                                {#if hasWildcardPermission()}
                                    <Check class="w-3.5 h-3.5 mr-1.5 inline" />
                                    All Access
                                {:else}
                                    <Shield class="w-3.5 h-3.5 mr-1.5 inline" />
                                    Grant All
                                {/if}
                            </button>
                        </div>

                        <div class="space-y-4">
                            {#each allPermissions as moduleGroup}
                                <div class="border border-gray-200 dark:border-slate-700 rounded-lg p-4">
                                    <div class="flex items-center justify-between mb-3">
                                        <h4 class="text-sm font-semibold text-gray-900 dark:text-white capitalize">
                                            {moduleGroup.module}
                                        </h4>
                                        <button
                                            onclick={() => toggleModule(moduleGroup.module)}
                                            class="text-xs font-medium text-teal-600 dark:text-teal-400 hover:underline"
                                        >
                                            {isModuleSelected(moduleGroup.module) ? "Deselect All" : "Select All"}
                                        </button>
                                    </div>
                                    <div class="grid grid-cols-2 gap-2">
                                        {#each moduleGroup.actions as action}
                                            {@const permission = `${moduleGroup.module}:${action}`}
                                            <button
                                                onclick={() => togglePermission(permission)}
                                                class="inline-flex items-center px-3 py-2 rounded-lg text-sm font-medium transition-colors {isPermissionSelected(permission)
                                                    ? 'bg-teal-600 text-white'
                                                    : 'bg-gray-100 dark:bg-slate-700 text-gray-700 dark:text-slate-300 hover:bg-gray-200 dark:hover:bg-slate-600'}"
                                            >
                                                {action}
                                            </button>
                                        {/each}
                                    </div>
                                </div>
                            {/each}
                        </div>
                    </div>

                    <!-- Actions -->
                    <div class="flex justify-end gap-3 pt-4 border-t border-gray-200 dark:border-slate-700">
                        <button
                            onclick={closeEditModal}
                            class="px-4 py-2 text-gray-700 dark:text-slate-300 hover:bg-gray-100 dark:hover:bg-slate-700 rounded-lg text-sm font-medium transition-colors"
                        >
                            Cancel
                        </button>
                        <button
                            class="inline-flex items-center px-4 py-2 bg-teal-600 hover:bg-teal-700 text-white rounded-lg text-sm font-medium transition-colors"
                        >
                            <Check class="w-4 h-4 mr-2" />
                            Save Changes
                        </button>
                    </div>
                </div>
            </div>
        </div>
    </div>
{/if}
