# Implementation Plan: Language Learning Platform

## Overview

基于新概念英语教材的语言学习平台实现计划。后端使用 Go (Gin) + GORM + MySQL 构建 RESTful API 和 WebSocket 服务，前端使用 uni-app (Vue 3) 实现微信小程序、手机 Web 和桌面 Web 三端统一。集成 Azure Speech Service 实现语音识别与发音评估，集成 OpenAI GPT-4o 实现智能对话与语法检查。

任务按增量方式组织，每个任务在前一个任务基础上构建，确保无孤立代码。

## Tasks

- [x] 1. 初始化项目结构与基础配置
  - [x] 1.1 初始化后端 Go 项目结构
    - 创建 Go module，安装核心依赖（gin, gorm, mysql driver, jwt-go, bcrypt, gorilla/websocket）
    - 创建目录结构：`cmd/server/`, `internal/handler/`, `internal/service/`, `internal/repository/`, `internal/model/`, `internal/middleware/`, `internal/config/`, `pkg/`
    - 创建 `internal/config/config.go` 配置加载（数据库、JWT 密钥、Azure/OpenAI API key、服务端口等）
    - 创建 `cmd/server/main.go` 入口文件，初始化 Gin 引擎和路由组 `/api/v1/`
    - _Requirements: 5.1_

  - [x] 1.2 初始化前端 uni-app 项目结构
    - 使用 HBuilderX 或 CLI 创建 uni-app Vue 3 项目
    - 创建目录结构：`pages/`, `components/`, `services/`, `store/`, `static/`, `utils/`
    - 配置 `manifest.json` 支持微信小程序、H5 编译
    - 配置 `pages.json` 定义页面路由和 tabBar
    - _Requirements: 4.2_

  - [x] 1.3 定义后端数据模型与数据库迁移
    - 在 `internal/model/` 中定义所有 GORM 模型：User, WechatBinding, RefreshToken, Course, Lesson, LessonSentence, LessonVocabulary, LearningRecord, VoiceSession, ConversationTurn, PronunciationResult, GrammarCorrection
    - 实现唯一约束（如 course_id + lesson_number, user_id + lesson_id）
    - 创建数据库初始化函数，使用 GORM AutoMigrate 执行自动迁移
    - _Requirements: 2.1, 2.2, 2.3, 6.9_

  - [ ]* 1.4 编写数据模型单元测试
    - 测试模型字段验证逻辑
    - 测试唯一约束是否正确定义
    - _Requirements: 2.1, 2.2_

- [ ] 2. 实现统一中间件与 API 基础设施
  - [ ] 2.1 实现统一 JSON 响应格式
    - 创建 `pkg/response/response.go`，定义统一响应结构体（StatusCode, Message, Data, Pagination）
    - 实现 Success、Error、PaginatedSuccess 等辅助函数
    - 实现统一错误响应格式（含 errors 数组、requestId、timestamp）
    - _Requirements: 5.3_

  - [ ]* 2.2 编写属性测试：API 响应格式一致性
    - **Property 9: API response format consistency**
    - 使用 rapid 生成随机 API 响应数据，验证 JSON 结构始终包含 statusCode, message, data 字段
    - 对列表端点验证分页元数据 totalPages = ceil(totalCount / pageSize)
    - **Validates: Requirements 5.3**

  - [ ] 2.3 实现请求日志中间件
    - 创建 `internal/middleware/logger.go`，记录 requestId, timestamp, endpoint, response status, response time
    - 使用 UUID 生成唯一 requestId 并注入请求上下文
    - _Requirements: 5.5_

  - [ ] 2.4 实现输入净化中间件
    - 创建 `internal/middleware/sanitizer.go`，对所有用户输入进行 SQL 注入和 XSS 过滤
    - 使用参数化查询（GORM 默认支持）防止 SQL 注入
    - 对字符串输入进行 HTML 转义，过滤 `<script>` 等危险标签
    - _Requirements: 5.6_

  - [ ]* 2.5 编写属性测试：输入净化
    - **Property 11: Input sanitization**
    - 使用 rapid 生成包含 SQL 注入模式和 XSS 模式的随机字符串
    - 验证净化后的输出不包含可执行 SQL 片段或 HTML script 标签
    - **Validates: Requirements 5.6**

  - [ ] 2.6 实现速率限制中间件
    - 创建 `internal/middleware/ratelimit.go`，实现基于用户的滑动窗口速率限制（100 请求/分钟）
    - 超限时返回 429 状态码和 Retry-After header
    - _Requirements: 5.2_

  - [ ]* 2.7 编写属性测试：速率限制
    - **Property 8: Rate limiting enforcement**
    - 使用 rapid 生成随机请求序列，验证窗口内超过 100 次请求后被拒绝，下一窗口恢复
    - **Validates: Requirements 5.2**

- [ ] 3. 实现用户认证模块
  - [ ] 3.1 实现邮箱密码注册与登录
    - 创建 `internal/handler/auth.go`、`internal/service/auth.go`、`internal/repository/user.go`
    - 实现 POST `/api/v1/auth/register`：邮箱密码注册，密码使用 bcrypt 哈希
    - 实现 POST `/api/v1/auth/login`：验证凭据，成功返回 JWT access token + refresh token，失败返回描述性错误
    - _Requirements: 1.1, 1.3_

  - [ ]* 3.2 编写属性测试：认证结果一致性
    - **Property 1: Authentication result consistency**
    - 使用 rapid 生成随机 email/password 对，验证认证结果互斥性（成功返回 token 或失败返回错误）
    - **Validates: Requirements 1.1, 1.3**

  - [ ] 3.3 实现 JWT 认证中间件与 Token 刷新
    - 创建 `internal/middleware/auth.go`，验证 JWT access token，无效/过期返回 401
    - 实现 POST `/api/v1/auth/token/refresh`：使用 refresh token 获取新 access token
    - 实现 refresh token 存储与过期管理
    - _Requirements: 1.4, 5.4_

  - [ ]* 3.4 编写属性测试：Token 刷新 round-trip
    - **Property 2: Token refresh round-trip**
    - 使用 rapid 生成随机用户 ID 和 token 参数，验证刷新后的 token 保持相同用户身份
    - **Validates: Requirements 1.4**

  - [ ]* 3.5 编写属性测试：无效 Token 拒绝
    - **Property 10: Invalid token rejection**
    - 使用 rapid 生成各种无效 token 变体（格式错误、过期、签名错误），验证均返回 401
    - **Validates: Requirements 5.4**

  - [ ] 3.6 实现微信 OAuth 登录
    - 创建微信 OAuth 服务，实现 POST `/api/v1/auth/login/wechat`
    - 通过微信 code 换取 openid/unionid，绑定或创建用户账号
    - 实现 WechatBinding 数据操作
    - _Requirements: 1.2_

  - [ ] 3.7 实现获取用户信息接口
    - 实现 GET `/api/v1/auth/profile`，返回当前登录用户信息
    - _Requirements: 1.1_

- [ ] 4. Checkpoint - 认证模块验证
  - Ensure all tests pass, ask the user if questions arise.

- [ ] 5. 实现课程与课文浏览模块
  - [ ] 5.1 实现课程列表与课文列表接口
    - 创建 `internal/handler/course.go`、`internal/service/course.go`、`internal/repository/course.go`
    - 实现 GET `/api/v1/courses`：返回四册课程列表（title, description, difficulty_level, total_lessons）
    - 实现 GET `/api/v1/courses/:courseId/lessons`：返回分页课文列表（lesson_number, title, 当前用户 completion status），支持 page/pageSize 参数
    - _Requirements: 2.1, 2.2_

  - [ ]* 5.2 编写属性测试：分页一致性
    - **Property 3: Pagination consistency**
    - 使用 rapid 生成随机 page/pageSize 和课文数据集，验证分页无重复、无遗漏、元数据一致、按 lesson_number 排序
    - **Validates: Requirements 2.2**

  - [ ] 5.3 实现课文详情接口
    - 实现 GET `/api/v1/courses/:courseId/lessons/:lessonId`：返回课文全部内容（text, audio_url, sentences with translations, vocabulary list）
    - _Requirements: 2.3_

  - [ ]* 5.4 编写课程与课文接口单元测试
    - 测试课程列表返回四册数据
    - 测试分页参数边界值
    - 测试课文详情包含完整数据
    - _Requirements: 2.1, 2.2, 2.3_

- [ ] 6. 实现学习记录模块
  - [ ] 6.1 实现学习进度与课文完成接口
    - 创建 `internal/handler/learning.go`、`internal/service/learning.go`、`internal/repository/learning.go`
    - 实现 GET `/api/v1/learning/progress`：返回用户学习进度概览
    - 实现 POST `/api/v1/learning/lessons/:lessonId/complete`：标记课文完成，记录时间戳，防止重复记录
    - 实现 GET `/api/v1/learning/lessons/:lessonId/status`：返回课文学习状态
    - _Requirements: 2.5, 3.5_

  - [ ]* 6.2 编写属性测试：学习状态 round-trip
    - **Property 4: Learning status round-trip**
    - 使用 rapid 生成随机 user-lesson 对，验证完成记录后状态为 completed，重复完成不产生重复记录
    - **Validates: Requirements 2.5, 3.5**

  - [ ] 6.3 实现语音对话历史查询接口
    - 实现 GET `/api/v1/learning/voice-sessions`：返回用户语音对话历史列表
    - 实现 GET `/api/v1/learning/voice-sessions/:sessionId`：返回对话详情（transcript, pronunciation scores, grammar corrections）
    - _Requirements: 6.8, 6.9_

- [ ] 7. Checkpoint - 后端核心 API 验证
  - Ensure all tests pass, ask the user if questions arise.

- [ ] 8. 实现前端认证与基础页面
  - [ ] 8.1 实现前端认证服务与登录页
    - 创建 `services/auth.js`，封装登录、注册、token 刷新、微信登录 API 调用
    - 实现 token 自动刷新拦截器（请求拦截器检测 401 自动刷新）
    - 创建登录页面 `pages/login/login.vue`，支持邮箱密码登录和微信登录（条件编译）
    - _Requirements: 1.1, 1.2, 1.3, 1.4_

  - [ ] 8.2 实现响应式布局组件
    - 创建 `components/ResponsiveLayout.vue`，实现三端布局适配
    - 实现视口分类逻辑：width ≤ 420px → 小程序, 420 < width ≤ 768px → 手机 Web, width > 768px → 桌面 Web
    - 小程序/手机端使用底部 tabBar，桌面端使用侧边导航栏
    - _Requirements: 4.1, 4.3_

  - [ ]* 8.3 编写属性测试：视口分类
    - **Property 6: Viewport classification**
    - 使用 Vitest + fast-check 生成随机正整数宽度值，验证分类结果唯一且确定性
    - **Validates: Requirements 4.1**

  - [ ] 8.4 实现课程列表页与课文列表页
    - 创建 `pages/index/index.vue`（首页/课程列表），展示四册课程卡片
    - 创建 `pages/lessons/lessons.vue`（课文列表），展示分页课文列表，标注完成/进行中/未开始状态
    - 创建 `services/course.js`，封装课程和课文 API 调用
    - _Requirements: 2.1, 2.2, 2.4, 2.5_

- [ ] 9. 实现课文学习页面
  - [ ] 9.1 实现课文详情页与文本展示
    - 创建 `pages/lesson-detail/lesson-detail.vue`
    - 实现英文课文展示：段落编号、句子分行显示
    - 实现点击句子显示中文翻译功能
    - 创建 `services/learning.js`，封装学习记录 API 调用
    - _Requirements: 3.1, 3.2_

  - [ ] 9.2 实现音频播放器组件
    - 创建 `components/AudioPlayer.vue`，实现播放、暂停、进度拖拽
    - 实现播放速度调节（0.5x, 0.75x, 1.0x, 1.25x, 1.5x）
    - 实现单句循环模式和全文连续播放模式切换
    - _Requirements: 3.4, 3.6_

  - [ ] 9.3 实现音频-句子同步高亮
    - 创建 `components/TextHighlighter.vue`，根据音频播放进度高亮当前句子
    - 使用 LessonSentence 的 audio_start_ms / audio_end_ms 实现时间戳到句子的映射
    - 实现句子点击跳转到对应音频位置
    - _Requirements: 3.3_

  - [ ]* 9.4 编写属性测试：音频-句子时间戳映射
    - **Property 5: Audio-sentence timestamp mapping**
    - 使用 Vitest + fast-check 生成随机时间戳序列，验证任意时间点恰好对应一个句子，时间范围不重叠且覆盖完整音频
    - **Validates: Requirements 3.3**

  - [ ] 9.5 实现课文完成标记与进度同步
    - 首次完成阅读时调用后端标记完成接口
    - 登录后自动同步学习进度
    - _Requirements: 3.5, 4.4_

- [ ] 10. 实现离线缓存功能
  - [ ] 10.1 实现离线缓存服务
    - 创建 `services/storage.js`，封装 uni.setStorage / uni.getStorage 操作
    - 实现课文内容（文本、音频引用、词汇）的本地缓存与读取
    - 实现缓存过期策略和存储空间管理
    - _Requirements: 4.5_

  - [ ]* 10.2 编写属性测试：离线缓存 round-trip
    - **Property 7: Offline cache round-trip**
    - 使用 Vitest + fast-check 生成随机课文内容对象，验证缓存后读取结果与原始数据一致
    - **Validates: Requirements 4.5**

- [ ] 11. Checkpoint - 前端课文学习功能验证
  - Ensure all tests pass, ask the user if questions arise.

- [ ] 12. 实现 AI 语音对话后端服务
  - [ ] 12.1 实现语音会话管理
    - 创建 `internal/handler/voice.go`、`internal/service/voice.go`、`internal/repository/voice.go`
    - 实现 POST `/api/v1/voice/sessions`：创建语音对话会话，加载课文上下文和词汇
    - 实现 POST `/api/v1/voice/sessions/:sessionId/end`：结束会话，计算整体评分，保存会话记录
    - 实现 GET `/api/v1/voice/pronunciation/reference/:word`：返回单词参考发音音频 URL
    - _Requirements: 6.1, 6.6, 6.9_

  - [ ]* 12.2 编写属性测试：语音会话上下文加载
    - **Property 12: Voice session context loading**
    - 使用 rapid 生成随机课文数据，验证创建会话后包含课文主题关键词和词汇列表，难度级别匹配请求
    - **Validates: Requirements 6.1**

  - [ ]* 12.3 编写属性测试：难度级别参数
    - **Property 15: Difficulty level parameter bounds**
    - 验证三个难度级别的词汇复杂度单调递增、语速递增、参数值在有效范围内
    - **Validates: Requirements 6.10**

  - [ ] 12.4 实现 WebSocket 语音通信
    - 创建 WebSocket handler `/ws/voice`，处理连接认证和会话绑定
    - 实现 WebSocket 消息协议：audio.chunk（接收音频）、session.end（结束会话）
    - 实现 5 秒静默检测，超时发送提示句子
    - _Requirements: 6.2, 6.11_

  - [ ] 12.5 集成 Azure Speech Service
    - 创建 `internal/service/azure_speech.go`，封装 Azure Speech SDK 调用
    - 实现流式 ASR（语音转文字），返回实时部分转写和最终转写结果
    - 实现发音评估（Pronunciation Assessment），获取音素级评分和 IPA 音标
    - 实现 TTS（文字转语音），生成 AI 回复语音
    - _Requirements: 6.2, 6.4_

  - [ ] 12.6 实现发音反馈转换
    - 创建 `internal/service/pronunciation.go`，将 Azure 发音评估原始结果转换为 PronunciationFeedback 格式
    - 计算整体评分（0-100）、逐词评分、音素级 IPA 标注
    - 标记低于阈值的错误发音单词
    - _Requirements: 6.4, 6.5_

  - [ ]* 12.7 编写属性测试：发音反馈转换
    - **Property 13: Pronunciation feedback transformation and annotation**
    - 使用 rapid 生成随机 Azure 评估响应，验证转换后评分范围 0-100、IPA 标注完整、低分词被标记
    - **Validates: Requirements 6.4, 6.5**

  - [ ] 12.8 集成 OpenAI GPT-4o 对话与语法检查
    - 创建 `internal/service/openai_chat.go`，封装 OpenAI Chat API 调用
    - 实现上下文感知对话：将课文主题、词汇、对话历史作为 prompt 上下文
    - 实现语法检查：通过 prompt 工程检测语法错误并返回中文解释
    - 实现难度级别控制：根据 beginner/intermediate/advanced 调整词汇复杂度和语速
    - _Requirements: 6.1, 6.3, 6.7, 6.10_

  - [ ] 12.9 实现语音对话会话记录持久化
    - 保存对话轮次（ConversationTurn）、发音结果（PronunciationResult）、语法纠正（GrammarCorrection）
    - 会话结束时计算并保存整体发音评分和语法错误总数
    - _Requirements: 6.9_

  - [ ]* 12.10 编写属性测试：会话记录 round-trip
    - **Property 14: Voice session record round-trip**
    - 使用 rapid 生成随机对话会话数据，验证保存后检索结果包含完整有序 transcript、发音评分和语法纠正计数
    - **Validates: Requirements 6.8, 6.9**

- [ ] 13. Checkpoint - 语音对话后端验证
  - Ensure all tests pass, ask the user if questions arise.

- [ ] 14. 实现前端语音对话页面
  - [ ] 14.1 实现 WebSocket 服务与录音组件
    - 创建 `services/websocket.js`，封装 WebSocket 连接管理（连接、断线重连最多 3 次、消息收发）
    - 创建 `services/voice.js`，封装语音会话 API 调用
    - 创建 `components/VoiceRecorder.vue`，实现麦克风录音、PCM 音频采集和 base64 编码发送
    - _Requirements: 6.2, 6.12_

  - [ ] 14.2 实现波形可视化组件
    - 创建 `components/WaveformVisualizer.vue`，实时显示录音波形
    - 指示麦克风活跃状态和音频采集中
    - _Requirements: 6.12_

  - [ ] 14.3 实现发音反馈展示组件
    - 创建 `components/PronunciationFeedback.vue`
    - 高亮显示错误发音单词，展示正确 IPA 音标和用户检测到的发音
    - 点击错误单词播放参考发音音频
    - _Requirements: 6.5, 6.6_

  - [ ] 14.4 实现对话历史面板与语音对话页
    - 创建 `components/ChatHistory.vue`，展示完整对话记录（用户消息、AI 回复、发音标注、语法纠正）
    - 创建 `pages/voice-chat/voice-chat.vue`，整合录音、波形、发音反馈、对话历史组件
    - 实现难度级别选择（beginner, intermediate, advanced）
    - 实现语法纠正展示（错误文本、纠正文本、中文解释）
    - _Requirements: 6.3, 6.7, 6.8, 6.10_

  - [ ] 14.5 实现个人中心页
    - 创建 `pages/profile/profile.vue`，展示用户信息、学习统计、语音对话历史
    - _Requirements: 6.8_

- [ ] 15. 实现多端适配与交互优化
  - [ ] 15.1 完善三端响应式适配
    - 确保所有页面在三个视口类别下布局正确
    - 小程序/手机端触摸交互优化，桌面端鼠标/键盘交互优化
    - 使用 uni-app 条件编译处理平台差异（如微信登录按钮仅在小程序端显示）
    - _Requirements: 4.1, 4.2, 4.3, 4.6_

  - [ ] 15.2 实现跨设备学习进度同步
    - 登录时自动拉取最新学习进度
    - 确保 5 秒内完成进度同步
    - _Requirements: 4.4_

- [ ] 16. Final checkpoint - 全功能验证
  - Ensure all tests pass, ask the user if questions arise.

## Notes

- 标记 `*` 的任务为可选任务，可跳过以加速 MVP 开发
- 每个任务引用了具体的需求编号，确保需求可追溯
- Checkpoint 任务用于阶段性验证，确保增量开发质量
- 属性测试验证设计文档中定义的 Correctness Properties，使用 rapid (Go) 和 fast-check (前端)
- 单元测试验证具体示例和边界条件
- 后端测试使用 Go testing + testify + rapid，前端测试使用 Vitest
