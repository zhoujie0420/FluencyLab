<template>
  <view class="page-container">
    <view class="page-title">语音对话</view>
    <view class="page-content">
      <text>AI 语音对话与发音纠正将在此实现</text>
    </view>
  </view>
</template>

<script setup>
import { ref } from 'vue'

const isRecording = ref(false)
const conversationHistory = ref([])
</script>

<style scoped>
.page-container {
  padding: 20rpx;
}

.page-title {
  font-size: 36rpx;
  font-weight: bold;
  margin-bottom: 20rpx;
}

.page-content {
  font-size: 28rpx;
  color: #666;
}
</style>
