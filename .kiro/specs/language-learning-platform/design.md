# Design Document: Language Learning Platform

## Overview

本设计文档描述一个基于新概念英语教材的语言学习平台的技术架构与实现方案。平台采用前后端分离架构，前端使用 uni-app 跨端框架实现微信小程序、手机 Web 和桌面 Web 三端统一，后端使用 Go 语言构建 RESTful API 服务。核心亮点是集成 AI 语音对话与发音纠正能力，通过 Azure Speech Service 实现音素级发音评估，通过 OpenAI GPT 模型实现智能对话。

### 关键设计决策

| 决策 | 选择 | 理由 |
|------|------|------|
| 前端框架 | uni-app (Vue 3) | 一套代码编译到微信小程序、H5、Web，生态成熟，社区活跃 |
| 后端框架 | Gin (Go) | 高性能 HTTP 框架，中间件生态丰富，适合构建 RESTful API |
| 数据库 | MySQL | 成熟稳定的关系型数据库，社区生态丰富，运维成本低 |
| ORM | GORM | Go 生态最成熟的 ORM，支持自动迁移、关联关系、钩子函数，社区活跃 |
| 语音识别 (ASR) | Azure Speech Service | 支持音素级发音评估，IPA 音标输出，延迟低 |
| 语音合成 (TTS) | Azure Speech Service | 与 ASR 同一平台，统一管理，支持多种英语口音 |
| AI 对话 | OpenAI GPT-4o | 上下文理解能力强，支持多轮对话，可控制难度 |
| 语法检查 | OpenAI GPT-4o | 复用对话模型，通过 prompt 工程实现语法检查和中文解释 |
| 实时通信 | WebSocket (gorilla/websocket) | 语音流式传输和实时对话需要双向低延迟通信，gorilla/websocket 是 Go 生态标准选择 |
| 对象存储 | 云对象存储 (OSS/S3) | 存储课文音频、参考发音音频等静态资源 |

## Architecture

### 系统架构图

```mermaid
graph TB
    subgraph Clients["客户端"]
        MP[微信小程序]
        MW[手机 Web]
        DW[桌面 Web]
    end

    subgraph Frontend["前端 - uni-app (Vue 3)"]
        UC[统一代码库]
        CC[条件编译层]
        UC --> CC
        CC --> MP
        CC --> MW
        CC --> DW
    end

    subgraph Backend["后端 - Go (Gin)"]
        GW[API Gateway / 中间件层]
        AM[Auth Handler]
        CM[Course Handler]
        LM[Learning Handler]
        VM[Voice Handler]
        GW --> AM
        GW --> CM
        GW --> LM
        GW --> VM
    end

    subgraph ExternalServices["外部服务"]
        AZ[Azure Speech Service]
        OA[OpenAI GPT-4o]
        WX[微信 OAuth]
    end

    subgraph DataLayer["数据层"]
        MY[(MySQL)]
        OS[(对象存储 OSS)]
    end

    Clients -->|HTTP/HTTPS| GW
    Clients -->|WebSocket| VM
    AM --> WX
    VM --> AZ
    VM --> OA
    CM --> MY
    LM --> MY
    AM --> MY
    VM --> MY
    CM --> OS
    VM --> OS
```

### 架构分层

1. **客户端层**: 三端应用通过 uni-app 条件编译生成，共享核心业务逻辑
2. **API 网关层**: 统一处理认证、限流、日志、输入校验
3. **业务模块层**: 按领域划分为认证、课程、学习记录、语音对话四个核心 handler，每个 handler 内部分为 handler → service → repository 三层
4. **外部服务层**: Azure Speech（ASR/TTS/发音评估）、OpenAI（对话/语法检查）、微信 OAuth
5. **数据层**: MySQL 持久化存储、OSS 静态资源存储

## Components and Interfaces

### 前端组件架构

```mermaid
graph TB
    subgraph Pages["页面"]
        HP[首页 / 课程列表]
        LP[课文详情页]
        VP[语音对话页]
        PP[个人中心页]
    end

    subgraph Components["核心组件"]
        AP[AudioPlayer - 音频播放器]
        TH[TextHighlighter - 句子高亮]
        VR[VoiceRecorder - 录音组件]
        WV[WaveformVisualizer - 波形可视化]
        PF[PronunciationFeedback - 发音反馈]
        CH[ChatHistory - 对话历史]
        RL[ResponsiveLayout - 响应式布局]
    end

    subgraph Services["前端服务层"]
        AS[AuthService]
        CS[CourseService]
        LS[LearningService]
        VS[VoiceService]
        WS[WebSocketService]
        ST[StorageService - 离线缓存]
    end

    HP --> CS
    LP --> AP
    LP --> TH
    LP --> CS
    LP --> LS
    VP --> VR
    VP --> WV
    VP --> PF
    VP --> CH
    VP --> VS
    VP --> WS
    PP --> LS
    PP --> AS
```

### 后端模块架构

后端采用 Go 标准项目布局，按领域划分为 handler（路由处理）、service（业务逻辑）、repository（数据访问）三层架构。

#### 1. Auth Handler (`/api/v1/auth`)

| 接口 | 方法 | 描述 |
|------|------|------|
| `/register` | POST | 邮箱密码注册 |
| `/login` | POST | 邮箱密码登录，返回 JWT |
| `/login/wechat` | POST | 微信 OAuth 登录 |
| `/token/refresh` | POST | 刷新 access token |
| `/profile` | GET | 获取当前用户信息 |

#### 2. Course Handler (`/api/v1/courses`)

| 接口 | 方法 | 描述 |
|------|------|------|
| `/courses` | GET | 获取全部课程（四册）列表 |
| `/courses/:courseId/lessons` | GET | 获取某册课文列表（分页） |
| `/courses/:courseId/lessons/:lessonId` | GET | 获取课文详情（文本、音频、词汇） |

#### 3. Learning Handler (`/api/v1/learning`)

| 接口 | 方法 | 描述 |
|------|------|------|
| `/learning/progress` | GET | 获取用户学习进度概览 |
| `/learning/lessons/:lessonId/complete` | POST | 标记课文完成 |
| `/learning/lessons/:lessonId/status` | GET | 获取某课文学习状态 |
| `/learning/voice-sessions` | GET | 获取语音对话历史列表 |
| `/learning/voice-sessions/:sessionId` | GET | 获取某次语音对话详情 |

#### 4. Voice Handler (`/api/v1/voice`)

| 接口 | 方法 | 描述 |
|------|------|------|
| `/voice/sessions` | POST | 创建语音对话会话 |
| `/voice/sessions/:sessionId/end` | POST | 结束语音对话会话 |
| `/voice/pronunciation/reference/:word` | GET | 获取单词参考发音音频 |
| WebSocket `/ws/voice` | WS | 实时语音流传输与对话 |

### WebSocket 语音对话协议

```mermaid
sequenceDiagram
    participant C as 客户端
    participant S as 后端 Voice Handler
    participant AZ as Azure Speech
    participant AI as OpenAI GPT

    C->>S: ws connect (sessionId, token)
    S->>C: session.ready

    loop 对话循环
        C->>S: audio.chunk (binary PCM data)
        S->>AZ: 流式音频传输
        AZ->>S: recognition.partial (实时转写)
        S->>C: transcription.partial (实时显示)
        
        AZ->>S: recognition.final + pronunciation.result
        S->>C: transcription.final (完整转写)
        S->>C: pronunciation.feedback (发音评分)
        
        S->>AI: 用户文本 + 课文上下文 + 对话历史
        AI->>S: AI 回复文本
        S->>AZ: TTS 合成请求
        AZ->>S: 合成音频流
        S->>C: ai.response.text (AI 文本)
        S->>C: ai.response.audio (AI 语音)
        S->>C: grammar.feedback (语法纠正)
    end

    C->>S: session.end
    S->>C: session.summary (会话总结)
```

### WebSocket 消息格式

**客户端 → 服务端:**
```json
{
  "type": "audio.chunk",
  "data": "<base64 encoded PCM audio>",
  "timestamp": 1700000000000
}
```

**服务端 → 客户端:**
```json
{
  "type": "pronunciation.feedback",
  "data": {
    "overallScore": 85,
    "words": [
      {
        "word": "through",
        "score": 92,
        "phonemes": [
          { "phoneme": "θ", "score": 78, "detected": "s" },
          { "phoneme": "r", "score": 95, "detected": "r" },
          { "phoneme": "uː", "score": 98, "detected": "uː" }
        ]
      }
    ]
  }
}
```

### AI 语音对话流程

```mermaid
flowchart TD
    A[用户开始录音] --> B[前端采集 PCM 音频流]
    B --> C[WebSocket 发送音频块]
    C --> D[Azure ASR 实时转写]
    D --> E{转写完成?}
    E -->|否| F[返回部分转写结果]
    F --> C
    E -->|是| G[Azure 发音评估]
    G --> H[生成发音反馈]
    H --> I[发送发音反馈到前端]
    G --> J[将转写文本发送给 GPT]
    J --> K[GPT 生成回复 + 语法检查]
    K --> L[Azure TTS 合成语音]
    L --> M[发送 AI 回复文本和语音到前端]
    K --> N[发送语法纠正到前端]
    M --> O[前端播放 AI 语音]
    I --> P[前端显示发音标注]
    N --> Q[前端显示语法纠正]
```


## Data Models

### ER 关系图

```mermaid
erDiagram
    User ||--o{ LearningRecord : has
    User ||--o{ VoiceSession : has
    User ||--o{ RefreshToken : has
    User ||--o| WechatBinding : has
    Course ||--|{ Lesson : contains
    Lesson ||--o{ LessonVocabulary : has
    Lesson ||--o{ LessonSentence : has
    Lesson ||--o{ LearningRecord : tracks
    Lesson ||--o{ VoiceSession : references
    VoiceSession ||--|{ ConversationTurn : contains
    ConversationTurn ||--o| PronunciationResult : has
    ConversationTurn ||--o{ GrammarCorrection : has
```

### 核心数据模型

#### User（用户）

| 字段 | 类型 | 约束 | 描述 |
|------|------|------|------|
| id | BIGINT | PK, AUTO_INCREMENT | 用户唯一标识 |
| email | VARCHAR(255) | UNIQUE, NOT NULL | 邮箱 |
| password_hash | VARCHAR(255) | NOT NULL | 密码哈希 (bcrypt) |
| nickname | VARCHAR(100) | | 昵称 |
| avatar_url | VARCHAR(500) | | 头像 URL |
| created_at | DATETIME | NOT NULL, DEFAULT CURRENT_TIMESTAMP | 创建时间 |
| updated_at | DATETIME | NOT NULL, DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP | 更新时间 |

#### WechatBinding（微信绑定）

| 字段 | 类型 | 约束 | 描述 |
|------|------|------|------|
| id | BIGINT | PK, AUTO_INCREMENT | 绑定记录 ID |
| user_id | BIGINT | FK → User, UNIQUE | 关联用户 |
| open_id | VARCHAR(100) | UNIQUE, NOT NULL | 微信 OpenID |
| union_id | VARCHAR(100) | UNIQUE | 微信 UnionID |
| created_at | DATETIME | NOT NULL, DEFAULT CURRENT_TIMESTAMP | 绑定时间 |

#### RefreshToken（刷新令牌）

| 字段 | 类型 | 约束 | 描述 |
|------|------|------|------|
| id | BIGINT | PK, AUTO_INCREMENT | 令牌 ID |
| user_id | BIGINT | FK → User | 关联用户 |
| token | VARCHAR(500) | UNIQUE, NOT NULL | 刷新令牌值 |
| expires_at | DATETIME | NOT NULL | 过期时间 |
| created_at | DATETIME | NOT NULL, DEFAULT CURRENT_TIMESTAMP | 创建时间 |

#### Course（课程/册）

| 字段 | 类型 | 约束 | 描述 |
|------|------|------|------|
| id | BIGINT | PK, AUTO_INCREMENT | 课程 ID |
| volume | INT | UNIQUE, NOT NULL | 册数 (1-4) |
| title | VARCHAR(200) | NOT NULL | 课程标题 |
| description | TEXT | | 课程描述 |
| difficulty_level | VARCHAR(50) | NOT NULL | 难度等级 |
| total_lessons | INT | NOT NULL | 课文总数 |

#### Lesson（课文）

| 字段 | 类型 | 约束 | 描述 |
|------|------|------|------|
| id | BIGINT | PK, AUTO_INCREMENT | 课文 ID |
| course_id | BIGINT | FK → Course, NOT NULL | 所属课程 |
| lesson_number | INT | NOT NULL | 课文编号 |
| title | VARCHAR(200) | NOT NULL | 课文标题 |
| text_content | TEXT | NOT NULL | 课文英文全文 |
| audio_url | VARCHAR(500) | NOT NULL | 课文音频 URL |
| created_at | DATETIME | NOT NULL, DEFAULT CURRENT_TIMESTAMP | 创建时间 |

**唯一约束**: (course_id, lesson_number)

#### LessonSentence（课文句子）

| 字段 | 类型 | 约束 | 描述 |
|------|------|------|------|
| id | BIGINT | PK, AUTO_INCREMENT | 句子 ID |
| lesson_id | BIGINT | FK → Lesson, NOT NULL | 所属课文 |
| paragraph_index | INT | NOT NULL | 段落序号 |
| sentence_index | INT | NOT NULL | 句子序号 |
| english_text | TEXT | NOT NULL | 英文原文 |
| chinese_translation | TEXT | NOT NULL | 中文翻译 |
| audio_start_ms | INT | NOT NULL | 音频起始时间 (毫秒) |
| audio_end_ms | INT | NOT NULL | 音频结束时间 (毫秒) |

#### LessonVocabulary（课文词汇）

| 字段 | 类型 | 约束 | 描述 |
|------|------|------|------|
| id | BIGINT | PK, AUTO_INCREMENT | 词汇 ID |
| lesson_id | BIGINT | FK → Lesson, NOT NULL | 所属课文 |
| word | VARCHAR(100) | NOT NULL | 单词 |
| phonetic | VARCHAR(100) | | 音标 (IPA) |
| part_of_speech | VARCHAR(50) | | 词性 |
| definition | TEXT | NOT NULL | 中文释义 |
| example_sentence | TEXT | | 例句 |
| audio_url | VARCHAR(500) | | 单词发音 URL |

#### LearningRecord（学习记录）

| 字段 | 类型 | 约束 | 描述 |
|------|------|------|------|
| id | BIGINT | PK, AUTO_INCREMENT | 记录 ID |
| user_id | BIGINT | FK → User, NOT NULL | 用户 |
| lesson_id | BIGINT | FK → Lesson, NOT NULL | 课文 |
| status | ENUM('not_started','in_progress','completed') | NOT NULL | 状态 |
| completed_at | DATETIME | | 完成时间 |
| created_at | DATETIME | NOT NULL, DEFAULT CURRENT_TIMESTAMP | 创建时间 |
| updated_at | DATETIME | NOT NULL, DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP | 更新时间 |

**唯一约束**: (user_id, lesson_id)

#### VoiceSession（语音对话会话）

| 字段 | 类型 | 约束 | 描述 |
|------|------|------|------|
| id | BIGINT | PK, AUTO_INCREMENT | 会话 ID |
| user_id | BIGINT | FK → User, NOT NULL | 用户 |
| lesson_id | BIGINT | FK → Lesson, NOT NULL | 关联课文 |
| difficulty_level | ENUM('beginner','intermediate','advanced') | NOT NULL | 难度 |
| overall_pronunciation_score | FLOAT | | 整体发音评分 |
| total_grammar_errors | INT | DEFAULT 0 | 语法错误总数 |
| started_at | DATETIME | NOT NULL | 开始时间 |
| ended_at | DATETIME | | 结束时间 |

#### ConversationTurn（对话轮次）

| 字段 | 类型 | 约束 | 描述 |
|------|------|------|------|
| id | BIGINT | PK, AUTO_INCREMENT | 轮次 ID |
| session_id | BIGINT | FK → VoiceSession, NOT NULL | 所属会话 |
| turn_index | INT | NOT NULL | 轮次序号 |
| role | ENUM('user','ai') | NOT NULL | 角色 |
| text_content | TEXT | NOT NULL | 文本内容 |
| audio_url | VARCHAR(500) | | 音频 URL |
| created_at | DATETIME | NOT NULL, DEFAULT CURRENT_TIMESTAMP | 创建时间 |

#### PronunciationResult（发音评估结果）

| 字段 | 类型 | 约束 | 描述 |
|------|------|------|------|
| id | BIGINT | PK, AUTO_INCREMENT | 结果 ID |
| turn_id | BIGINT | FK → ConversationTurn, UNIQUE | 关联对话轮次 |
| overall_score | FLOAT | NOT NULL | 整体评分 (0-100) |
| accuracy_score | FLOAT | NOT NULL | 准确度评分 |
| fluency_score | FLOAT | NOT NULL | 流利度评分 |
| completeness_score | FLOAT | NOT NULL | 完整度评分 |
| word_scores | JSON | NOT NULL | 逐词评分详情 |

**wordScores JSON 结构:**
```json
[
  {
    "word": "through",
    "score": 85,
    "phonemes": [
      { "phoneme": "θ", "score": 72, "detected": "s" },
      { "phoneme": "r", "score": 95, "detected": "r" },
      { "phoneme": "uː", "score": 98, "detected": "uː" }
    ]
  }
]
```

#### GrammarCorrection（语法纠正）

| 字段 | 类型 | 约束 | 描述 |
|------|------|------|------|
| id | BIGINT | PK, AUTO_INCREMENT | 纠正 ID |
| turn_id | BIGINT | FK → ConversationTurn | 关联对话轮次 |
| original_text | TEXT | NOT NULL | 原始文本 |
| corrected_text | TEXT | NOT NULL | 纠正后文本 |
| explanation | TEXT | NOT NULL | 中文解释 |
| error_type | VARCHAR(50) | NOT NULL | 错误类型 (grammar, tense, agreement 等) |


## Correctness Properties

*A property is a characteristic or behavior that should hold true across all valid executions of a system — essentially, a formal statement about what the system should do. Properties serve as the bridge between human-readable specifications and machine-verifiable correctness guarantees.*

### Property 1: Authentication result consistency

*For any* email/password credential pair, the authentication service should either return a valid JWT access token and refresh token (when credentials are valid) or return a descriptive error (when credentials are invalid), and the two outcomes should be mutually exclusive.

**Validates: Requirements 1.1, 1.3**

### Property 2: Token refresh round-trip

*For any* valid refresh token issued by the auth service, using it to request a new access token should produce a valid JWT access token that grants the same user identity as the original token.

**Validates: Requirements 1.4**

### Property 3: Pagination consistency

*For any* course and any valid page/pageSize parameters, the paginated lesson list should satisfy: (a) no lesson appears on more than one page, (b) the union of all pages equals the full lesson set, (c) pagination metadata (totalCount, totalPages) is consistent with actual data, and (d) lessons are ordered by lesson number.

**Validates: Requirements 2.2**

### Property 4: Learning status round-trip

*For any* user and lesson, recording a completion event should result in the learning record having status "completed" with a valid timestamp, and subsequent queries for that lesson's status should return "completed". Completing an already-completed lesson should not create duplicate records.

**Validates: Requirements 2.5, 3.5**

### Property 5: Audio-sentence timestamp mapping

*For any* lesson with sentence-level audio timestamps, and for any timestamp T within the lesson audio duration, there should be exactly one sentence whose audioStartMs ≤ T < audioEndMs. Additionally, sentence time ranges within a lesson should not overlap and should cover the full audio duration.

**Validates: Requirements 3.3**

### Property 6: Viewport classification

*For any* positive screen width value, the viewport classifier should return exactly one of the three categories (mini-program, mobile-web, desktop-web), and the classification should be deterministic: width ≤ 420 → mini-program, 420 < width ≤ 768 → mobile-web, width > 768 → desktop-web.

**Validates: Requirements 4.1**

### Property 7: Offline cache round-trip

*For any* lesson content object, caching it to local storage and then reading it back should produce an object identical to the original, including text content, audio references, and vocabulary data.

**Validates: Requirements 4.5**

### Property 8: Rate limiting enforcement

*For any* user, when the number of requests within a one-minute sliding window exceeds 100, all subsequent requests within that window should be rejected with a rate-limit error, and requests in the next window should be accepted again.

**Validates: Requirements 5.2**

### Property 9: API response format consistency

*For any* Backend_API endpoint response, the JSON body should contain statusCode, message, and data fields. For list endpoints, the response should additionally contain pagination metadata with totalCount, page, pageSize, and totalPages fields where totalPages = ceil(totalCount / pageSize).

**Validates: Requirements 5.3**

### Property 10: Invalid token rejection

*For any* malformed, expired, or incorrectly-signed JWT token, the Backend_API authentication middleware should return a 401 status code with an error description, regardless of the specific type of token invalidity.

**Validates: Requirements 5.4**

### Property 11: Input sanitization

*For any* user-provided string containing SQL injection patterns (e.g., `'; DROP TABLE`) or XSS patterns (e.g., `<script>alert()</script>`), the sanitization function should neutralize the dangerous content while preserving the safe portions of the input, and the sanitized output should never contain executable SQL fragments or HTML script tags.

**Validates: Requirements 5.6**

### Property 12: Voice session context loading

*For any* valid lesson, creating a voice conversation session should produce a session object that contains the lesson's topic keywords and vocabulary list, and the session's difficulty level should match the requested level.

**Validates: Requirements 6.1**

### Property 13: Pronunciation feedback transformation and annotation

*For any* Azure Speech pronunciation assessment response, the transformation to our PronunciationFeedback format should produce: (a) an overall score in the 0–100 range, (b) per-word scores each in 0–100, (c) phoneme-level details with IPA notation for each word, and (d) words with scores below the mispronunciation threshold should be marked for highlighting.

**Validates: Requirements 6.4, 6.5**

### Property 14: Voice session record round-trip

*For any* completed voice conversation session, saving the session record and then retrieving it should produce a record containing: the full ordered conversation transcript (all turns in sequence), pronunciation scores for user turns, and grammar correction counts, all matching the original session data.

**Validates: Requirements 6.8, 6.9**

### Property 15: Difficulty level parameter bounds

*For any* conversation difficulty level (beginner, intermediate, advanced), the generated conversation parameters should satisfy: vocabulary complexity increases monotonically with difficulty, speaking speed (words per minute) increases with difficulty, and all parameter values fall within their defined valid ranges.

**Validates: Requirements 6.10**

## Error Handling

### 错误处理策略

#### 全局错误分类

| 错误类别 | HTTP 状态码 | 处理方式 |
|----------|------------|----------|
| 认证失败 | 401 | 返回错误描述，前端跳转登录页 |
| 权限不足 | 403 | 返回错误描述 |
| 资源不存在 | 404 | 返回友好提示 |
| 参数校验失败 | 400 | 返回字段级错误详情 |
| 速率限制 | 429 | 返回重试时间 (Retry-After header) |
| 服务器内部错误 | 500 | 记录日志，返回通用错误消息 |

#### 统一错误响应格式

```json
{
  "statusCode": 400,
  "message": "Validation failed",
  "errors": [
    {
      "field": "email",
      "message": "Invalid email format"
    }
  ],
  "requestId": "req_abc123",
  "timestamp": "2024-01-01T00:00:00Z"
}
```

#### 语音服务错误处理

| 场景 | 处理方式 |
|------|----------|
| Azure ASR 超时/失败 | 通过 WebSocket 发送 error 事件，前端提示用户重试 |
| Azure TTS 失败 | 降级为纯文本回复，前端显示文本而非播放语音 |
| OpenAI API 超时 | 返回预设的兜底回复，提示用户稍后重试 |
| WebSocket 连接断开 | 前端自动重连（最多 3 次），重连后恢复会话上下文 |
| 5 秒静默无语音输入 | 发送提示句子建议用户继续对话 (Requirement 6.11) |
| 音频格式不支持 | 返回支持的格式列表，提示用户检查设备设置 |

#### 前端错误处理

- **网络错误**: 显示离线提示，自动切换到离线缓存模式
- **Token 过期**: 自动使用 refresh token 刷新，刷新失败则跳转登录
- **音频权限拒绝**: 显示权限引导，说明麦克风权限用途
- **存储空间不足**: 提示清理缓存，优先保留最近学习的课文

## Testing Strategy

### 测试分层

```mermaid
graph TB
    subgraph E2E["端到端测试"]
        E1[完整学习流程]
        E2[语音对话流程]
    end

    subgraph Integration["集成测试"]
        I1[API 端点测试]
        I2[Azure Speech 集成]
        I3[OpenAI 集成]
        I4[微信 OAuth 集成]
        I5[数据库操作]
    end

    subgraph Property["属性测试 (PBT)"]
        P1[认证逻辑属性]
        P2[分页一致性属性]
        P3[数据转换属性]
        P4[输入净化属性]
        P5[发音反馈转换属性]
    end

    subgraph Unit["单元测试"]
        U1[视口分类器]
        U2[音频时间戳映射]
        U3[响应格式化]
        U4[缓存管理]
        U5[速率限制器]
    end
```

### 属性测试 (Property-Based Testing)

**框架选择**: [rapid](https://github.com/flyingmutant/rapid) (Go)

**配置要求**:
- 每个属性测试最少运行 100 次迭代
- 每个测试必须引用设计文档中的属性编号
- 标签格式: `Feature: language-learning-platform, Property {number}: {property_text}`

**属性测试覆盖范围**:

| 属性 | 测试目标 | 生成器 |
|------|----------|--------|
| Property 1 | 认证结果一致性 | 随机 email/password 对 |
| Property 2 | Token 刷新 round-trip | 随机用户 ID + token 参数 |
| Property 3 | 分页一致性 | 随机 page/pageSize + 课文数据集 |
| Property 4 | 学习状态 round-trip | 随机 user-lesson 对 |
| Property 5 | 音频-句子时间戳映射 | 随机时间戳序列 |
| Property 6 | 视口分类 | 随机正整数宽度值 |
| Property 7 | 离线缓存 round-trip | 随机课文内容对象 |
| Property 8 | 速率限制 | 随机请求序列 |
| Property 9 | API 响应格式 | 随机 API 响应数据 |
| Property 10 | 无效 token 拒绝 | 随机无效 token 变体 |
| Property 11 | 输入净化 | 随机字符串 + 注入模式 |
| Property 12 | 语音会话上下文 | 随机课文数据 |
| Property 13 | 发音反馈转换 | 随机 Azure 评估响应 |
| Property 14 | 会话记录 round-trip | 随机对话会话数据 |
| Property 15 | 难度级别参数 | 三个难度级别枚举 |

### 单元测试

**框架**: Vitest (前端) + Go testing + testify (后端)

**重点覆盖**:
- 视口分类器的边界值 (420px, 768px)
- 音频时间戳到句子的映射边界
- JWT token 生成与验证
- 密码哈希与比对
- 课文数据序列化/反序列化
- WebSocket 消息解析

### 集成测试

**重点覆盖**:
- Azure Speech ASR/TTS/发音评估 API 调用（使用录制的 fixture）
- OpenAI GPT API 对话生成（mock 响应）
- 微信 OAuth 登录流程（mock 微信服务）
- 数据库 CRUD 操作（使用测试数据库）
- API 端点请求/响应验证
- WebSocket 连接生命周期

### 端到端测试

**框架**: Playwright (Web) + 微信小程序自动化测试工具

**关键流程**:
1. 用户注册 → 登录 → 浏览课程 → 学习课文 → 完成标记
2. 用户登录 → 选择课文 → 开始语音对话 → 接收发音反馈 → 结束会话
3. 多设备同步：设备 A 完成课文 → 设备 B 登录查看进度同步
