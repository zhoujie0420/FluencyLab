<template>
  <view class="page-container">
    <view class="page-title">个人中心</view>
    <view class="page-content">
      <text>用户信息、学习统计和对话历史将在此展示</text>
    </view>
  </view>
</template>

<script setup>
import { ref } from 'vue'

const userInfo = ref(null)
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
