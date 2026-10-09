<template>
  <div>
    <span v-if="props.comment.author == props.memoUserId" class="text-[#576b95] text-nowrap">
      {{ props.comment.username }}
    </span>
    <span v-else class="text-[#576b95] text-nowrap">
      <a v-if="props.comment.author" :href="`/user/${props.comment.author}`" target="_blank">
        {{ props.comment.username }}
      </a>
      <a v-else-if="props.comment.website" :href="formatWebsite(props.comment.website)" target="_blank">
        {{ props.comment.username }}
      </a>
      <span v-else>{{ props.comment.username }}</span>
    </span>
    <template v-if="props.comment.replyTo">
      <span>回复</span>
      <span class="text-[#576b95] text-nowrap">{{props.comment.replyTo}}</span>
    </template>
    <span class="mr-1">:</span>
    <span class="inline break-all" :class="{ 'cursor-pointer': !isSelfComment }" @click="toggle" v-html="renderedContent"></span>
    <span class="text-xs text-gray-400 ml-2 inline-flex" v-if="canDelete && props.isDetailPage">
      <UIcon name="i-carbon-trash-can" class="cursor-pointer text-red-400" @click="showConfirm = true" />
    </span>

    <Confirm
      v-if="canDelete && props.isDetailPage"
      v-model="showConfirm"
      title="删除评论"
      message="确定要删除这条评论吗？"
      @confirm="removeComment"
    />
  </div>
  <CommentBox
      :memo-id="props.memoId"
      :page-id="props.pageId"
      :reply-to="props.comment.username"
      :comment-id="props.comment.id"
      :reply-email="props.comment.email"
      :memo-user-id="props.memoUserId"
      @commented="onNestedCommented"
    />
</template>

<script setup lang="ts">
import type {CommentVO} from "~/types";
import CommentBox from "~/components/CommentBox.vue";
import {toast} from "vue-sonner";
import {memoChangedEvent, messageChangedEvent} from "~/event";
import {useGlobalState} from "~/store";
import { md } from "~/utils";

const global = useGlobalState()
const currentCommentBox = useState('currentCommentBox')
const props = defineProps<{
  comment: CommentVO
  memoId?: number
  pageId?: number
  memoUserId?: number
  isDetailPage?: boolean
}>()

const emit = defineEmits<{
  (e: 'commented'): void
}>()

const targetId = computed(() => props.pageId || props.memoId || 0)
const isSelfComment = computed(() => global.value.userinfo.id && global.value.userinfo.id === Number(props.comment.author))
const toggle = () => {
  if (isSelfComment.value) return
  const value = targetId.value + '#' + props.comment.id
  if (currentCommentBox.value === value) {
    currentCommentBox.value = ''
    return
  }
  currentCommentBox.value = value
}

// 渲染评论内容，支持表情包
const renderedContent = md.renderInline(props.comment.content || '')

const canDelete = computed(() => {
  if (props.pageId) {
    return global.value.userinfo.id === 1
  }
  return global.value.userinfo.id === props.memoUserId || global.value.userinfo.id === 1
})

const onNestedCommented = () => {
  if (props.pageId) {
    emit('commented')
  } else if (props.memoId) {
    memoChangedEvent.emit(props.memoId)
  }
}

const showConfirm = ref(false)

const removeComment = async () => {
  await useMyFetch('/comment/remove?id=' + props.comment.id)
  toast.success("删除成功!")
  if (props.pageId) {
    emit('commented')
  } else if (props.memoId) {
    memoChangedEvent.emit(props.memoId)
    if (global.value.userinfo.id !== props.comment.author) {
      messageChangedEvent.emit(-1)
    }
  }
}
</script>

<style scoped>

</style>