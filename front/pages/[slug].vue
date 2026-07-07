<template>
  <PageView :slug="slug" />
</template>

<script setup lang="ts">
import PageView from '~/components/PageView.vue'

const route = useRoute()
const slug = computed(() => route.params.slug as string)
</script>
