<template>
  <tr>
    <td style="padding: 0.5rem; border-bottom: 1px solid #eee;">
      <span :style="{ paddingLeft: depth * 1.5 + 'rem' }">
        <span v-if="depth > 0">&mdash; </span>
        <NuxtLink :to="`/categories/${node.id}`">{{ node.name }}</NuxtLink>
      </span>
    </td>
    <td style="padding: 0.5rem; border-bottom: 1px solid #eee; color: #666;">{{ node.slug }}</td>
    <td style="padding: 0.5rem; border-bottom: 1px solid #eee;">{{ node.sort_order }}</td>
    <td style="padding: 0.5rem; border-bottom: 1px solid #eee; text-align: right;">
      <NuxtLink :to="`/categories/${node.id}/edit`">Edit</NuxtLink>
      &nbsp;
      <button type="button" style="cursor: pointer;" @click="onDelete(node.id)">Delete</button>
    </td>
  </tr>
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
