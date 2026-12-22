<template>
  <template v-for="node in nodes" :key="node.id">
    <option :value="node.id">
      {{ '\u00A0\u00A0'.repeat(depth) }}{{ node.name }}
    </option>
    <CategorySelectOptions
      v-if="node.children && node.children.length"
      :nodes="node.children"
      :depth="depth + 1"
    />
  </template>
</template>

<script setup lang="ts">
import type { TreeNode } from '~/composables/useCategories'

defineProps<{
  nodes: TreeNode[]
  depth: number
}>()
</script>
