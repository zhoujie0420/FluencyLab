<template>
  <view class="page-container">
    <view class="page-title">课文详情</view>
    <view class="page-content">
      <text>课文内容、音频播放和词汇将在此展示</text>
    </view>
  </view>
</template>

<script setup>
import { ref } from 'vue'

const lesson = ref(null)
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
