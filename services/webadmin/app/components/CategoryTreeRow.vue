<template>
  <li class="flex justify-between gap-x-6 py-3.5 px-6 hover:bg-gray-50/50 transition-colors" :style="{ paddingLeft: (depth * 1.5 + 1.5) + 'rem' }">
    <div class="flex min-w-0 gap-x-3">
      <div class="size-9 flex-none rounded-lg bg-gradient-to-br from-indigo-500 to-purple-600 flex items-center justify-center text-xs font-bold text-white uppercase shadow-sm" :class="{ 'opacity-70': depth > 0 }">
        {{ node.name?.charAt(0) }}
      </div>
      <div class="min-w-0 flex-auto">
        <p class="text-sm font-medium text-gray-900">
          <span v-if="depth > 0" class="text-gray-300 mr-1">&mdash;</span>
          <NuxtLink :to="`/categories/${node.id}`" class="text-indigo-600 hover:text-indigo-500">{{ node.name }}</NuxtLink>
        </p>
        <div class="mt-0.5 flex items-center gap-x-2">
          <span class="text-xs text-gray-500 font-mono">{{ node.slug }}</span>
          <span class="inline-flex items-center rounded-md bg-gray-50 px-1.5 py-0.5 text-xs font-medium text-gray-500 ring-1 ring-inset ring-gray-500/10">Sort: {{ node.sort_order }}</span>
        </div>
      </div>
    </div>
    <div class="hidden shrink-0 sm:flex sm:items-center gap-x-2">
      <NuxtLink :to="`/categories/${node.id}/edit`" class="text-xs font-semibold text-indigo-600 hover:text-indigo-500">Edit</NuxtLink>
      <span class="text-gray-200">|</span>
      <button type="button" class="text-xs font-semibold text-red-600 hover:text-red-500 cursor-pointer" @click="onDelete(node.id)">Delete</button>
    </div>
  </li>
  <template v-if="node.children && node.children.length">
    <CategoryTreeRow
      v-for="child in node.children"
      :key="child.id"
      :node="child"
      :depth="depth + 1"
      @deleted="$emit('deleted')"
    />
  </template>
</template>

<script setup lang="ts">
import type { TreeNode } from '~/composables/useCategories'

defineProps<{
  node: TreeNode
  depth: number
}>()

const emit = defineEmits<{
  deleted: []
}>()

const handleDelete = inject<(id: number) => Promise<void>>('deleteCategory')

async function onDelete(id: number) {
  if (handleDelete) {
    await handleDelete(id)
    emit('deleted')
  }
}
</script>
