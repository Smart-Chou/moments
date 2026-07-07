<template>
  <div class="page-view min-h-screen bg-white dark:bg-neutral-900">
    <Header
      v-if="userProfile"
      :user="userProfile"
      hide-user-info
      :center-title="pageData?.title || '页面'"
      :center-description="pageData?.description"
      :center-actions="showProfile || showRss"
    />

    <main class="max-w-3xl mx-auto p-4 space-y-16">
      <section>
        <div v-if="pageData?.content" class="markdown-content" v-html="renderedContent"></div>
        <div v-else class="text-center py-16 text-gray-400 dark:text-gray-500 text-sm">
          正在精心准备页面内容，敬请期待~
        </div>
      </section>
    </main>
  </div>
</template>

<script setup lang="ts">
import type { PageVO, SysConfigVO, UserVO } from '~/types'
import { md } from '~/utils'

const props = withDefaults(defineProps<{
  slug?: string
  showProfile?: boolean
  showRss?: boolean
}>(), {
  showProfile: false,
  showRss: false,
})

const emit = defineEmits(['loaded'])

const route = useRoute()

const sysConfig = useState<SysConfigVO>('sysConfig')

const pageData = ref<PageVO | null>(null)
const userProfile = ref<UserVO | null>(null)

const renderedContent = computed(() => {
  if (!pageData.value?.content) return ''
  return md.render(pageData.value.content)
})

const loadPage = async () => {
  try {
    const slug = props.slug || (route.params.slug as string)
    if (!slug) return
    const res = await useMyFetch<PageVO>('/page/get?slug=' + encodeURIComponent(slug))
    if (res) {
      pageData.value = res
      emit('loaded', res)
    } else {
      navigateTo('/404')
    }
  } catch (e) {
    navigateTo('/404')
  }
}

const loadUserProfile = async () => {
  try {
    const res = await useMyFetch<UserVO>('/user/profile')
    if (res) {
      userProfile.value = res
    }
  } catch (e) {}
}

useHead(() => ({
  title: `${pageData.value?.title || '页面'} - ${sysConfig.value?.title || 'Moments'}`,
  meta: pageData.value?.description ? [
    { name: 'description', content: pageData.value.description }
  ] : []
}))

onMounted(() => {
  loadPage()
  loadUserProfile()
})

watch(() => props.slug, () => {
  loadPage()
  loadUserProfile()
})
</script>
