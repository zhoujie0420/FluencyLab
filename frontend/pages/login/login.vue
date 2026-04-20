<template>
  <view class="page-container">
    <view class="page-title">登录</view>
    <view class="page-content">
      <text>邮箱密码登录和微信登录将在此实现</text>
    </view>
  </view>
</template>

<script setup>
import { ref } from 'vue'

const email = ref('')
const password = ref('')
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
