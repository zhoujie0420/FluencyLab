# Requirements Document

## Introduction

本项目是一个基于新概念英语（New Concept English）教材的语言学习平台。平台采用前后端分离架构，支持微信小程序、手机 Web 端和电脑 Web 端三端适配。核心功能包括课文浏览与学习体验，以及 AI 驱动的语音对话与发音纠正能力，帮助用户在阅读、听力和口语方面全面提升英语水平。

## Glossary

- **Platform**: 语言学习平台系统整体，包含前端应用和后端服务
- **Backend_API**: 后端 RESTful API 服务，负责业务逻辑处理、数据存储和接口提供
- **Frontend_App**: 前端应用层，包含小程序端、手机 Web 端和电脑 Web 端
- **User**: 使用平台进行学习的注册用户
- **Lesson**: 新概念英语中的一篇课文，包含课文文本、音频和词汇
- **Course**: 新概念英语的一册教材（共四册），包含多个 Lesson
- **Auth_Service**: 用户认证服务，负责登录和身份验证
- **Responsive_Layout**: 响应式布局引擎，负责三端界面适配
- **AI_Voice_Service**: AI 语音服务，负责语音识别（ASR）、语音合成（TTS）和语音对话管理
- **Pronunciation_Evaluator**: 发音评估引擎，负责对用户语音进行音素级别的发音质量评分和错误检测
- **Pronunciation_Feedback**: 发音纠正反馈结果，包含发音评分、错误音素标注和改进建议
- **Grammar_Checker**: 语法检查服务，负责检测用户口语或文本输入中的语法错误并提供纠正建议
- **Voice_Conversation**: AI 语音对话会话，用户与 AI 之间基于课文场景的口语练习对话

## Requirements

### Requirement 1: 用户认证

**User Story:** As a User, I want to log in to the platform, so that my learning state can be synced across devices.

#### Acceptance Criteria

1. WHEN a User submits valid login credentials (email and password), THE Auth_Service SHALL authenticate the User and return a JWT access token and a refresh token
2. WHEN a User accesses the platform via WeChat Mini Program, THE Auth_Service SHALL support WeChat OAuth login and bind the WeChat identity to the user account
3. IF a User submits invalid login credentials, THEN THE Auth_Service SHALL return an authentication error with a descriptive message
4. WHEN a JWT access token expires, THE Auth_Service SHALL allow the User to obtain a new access token using a valid refresh token without re-entering credentials

### Requirement 2: 课程与课文浏览

**User Story:** As a User, I want to browse New Concept English courses and lessons, so that I can choose what to study.

#### Acceptance Criteria

1. THE Backend_API SHALL provide a list of all four New Concept English Course volumes with title, description, difficulty level, and total Lesson count
2. WHEN a User selects a Course, THE Backend_API SHALL return a paginated list of Lesson entries with lesson number, title, and completion status for the current User
3. WHEN a User selects a Lesson, THE Backend_API SHALL return the full Lesson content including text, audio URL, and vocabulary list
4. THE Frontend_App SHALL display Course and Lesson information in a responsive layout that adapts to mini program, mobile web, and desktop web viewports
5. WHILE a User is browsing lessons, THE Frontend_App SHALL indicate which lessons have been completed, which are in progress, and which are not started

### Requirement 3: 课文学习

**User Story:** As a User, I want to study lesson texts with audio playback and translation, so that I can improve my English reading and listening skills.

#### Acceptance Criteria

1. WHEN a User opens a Lesson, THE Frontend_App SHALL display the English text with paragraph numbering and sentence highlighting
2. WHEN a User taps or clicks on a sentence, THE Frontend_App SHALL display the Chinese translation of that sentence
3. WHEN a User plays the Lesson audio, THE Frontend_App SHALL synchronize the audio playback with sentence-level text highlighting
4. THE Frontend_App SHALL provide audio playback controls including play, pause, speed adjustment (0.5x, 0.75x, 1.0x, 1.25x, 1.5x), and progress seeking
5. WHEN a User completes reading a Lesson for the first time, THE Backend_API SHALL record the completion event with a timestamp in the User's learning record
6. THE Frontend_App SHALL support both single-sentence repeat mode and full-text continuous playback mode

### Requirement 4: 多端适配与响应式设计

**User Story:** As a User, I want to access the platform from WeChat Mini Program, mobile browser, and desktop browser with a consistent experience, so that I can study on any device.

#### Acceptance Criteria

1. THE Responsive_Layout SHALL adapt the interface layout for three viewport categories: mini program (width ≤ 420px), mobile web (width ≤ 768px), and desktop web (width > 768px)
2. THE Frontend_App SHALL use a unified codebase with conditional compilation or runtime adaptation to generate builds for WeChat Mini Program, mobile web, and desktop web
3. THE Frontend_App SHALL maintain consistent navigation patterns across all three platforms with a bottom tab bar on mobile and mini program, and a side navigation bar on desktop
4. WHEN a User switches between devices, THE Platform SHALL synchronize learning progress and state within 5 seconds of the User logging in on the new device
5. THE Frontend_App SHALL support offline caching of previously accessed Lesson content on all three platforms to allow study without network connectivity
6. THE Frontend_App SHALL ensure touch interactions on mobile and mini program, and mouse/keyboard interactions on desktop are equally functional

### Requirement 5: 后端 API 架构

**User Story:** As a developer, I want a well-structured RESTful API backend, so that the frontend applications can reliably consume data and services.

#### Acceptance Criteria

1. THE Backend_API SHALL expose RESTful endpoints following OpenAPI 3.0 specification with versioned URL paths (e.g., /api/v1/)
2. THE Backend_API SHALL implement request rate limiting of 100 requests per minute per User to prevent abuse
3. THE Backend_API SHALL return standardized JSON response format with status code, message, data payload, and pagination metadata for list endpoints
4. IF the Backend_API receives a request with an invalid or expired authentication token, THEN THE Backend_API SHALL return a 401 Unauthorized response with an error description
5. THE Backend_API SHALL log all API requests with request ID, timestamp, endpoint, response status, and response time for monitoring and debugging
6. THE Backend_API SHALL sanitize all user input to prevent SQL injection and cross-site scripting (XSS) attacks

### Requirement 6: AI 语音对话与发音纠正

**User Story:** As a User, I want to practice spoken English through AI voice conversations and receive pronunciation correction feedback, so that I can improve my oral English skills effectively.

#### Acceptance Criteria

1. WHEN a User initiates a Voice_Conversation for a selected Lesson, THE AI_Voice_Service SHALL start a context-aware dialogue session based on the Lesson topic and vocabulary
2. WHEN a User speaks during a Voice_Conversation, THE AI_Voice_Service SHALL transcribe the User's speech into text using automatic speech recognition within 2 seconds
3. WHEN the AI_Voice_Service receives a User's spoken input, THE AI_Voice_Service SHALL generate a contextually appropriate English response and deliver it as synthesized speech
4. WHEN a User completes a spoken sentence, THE Pronunciation_Evaluator SHALL evaluate the pronunciation at the phoneme level and produce a Pronunciation_Feedback with an overall accuracy score (0–100) and per-word scores
5. WHEN the Pronunciation_Evaluator detects mispronounced phonemes, THE Frontend_App SHALL highlight the mispronounced words in the transcript and display the correct phonetic notation (IPA) alongside the User's detected pronunciation
6. WHEN a User taps a mispronounced word in the Pronunciation_Feedback, THE AI_Voice_Service SHALL play a reference audio clip demonstrating the correct pronunciation of that word
7. WHEN a User's spoken input contains grammar errors, THE Grammar_Checker SHALL identify the errors and return corrections with explanations in Chinese
8. THE Frontend_App SHALL display a conversation history panel showing the full Voice_Conversation transcript with the User's messages, AI responses, Pronunciation_Feedback annotations, and Grammar_Checker corrections
9. WHEN a Voice_Conversation session ends, THE Backend_API SHALL save the session record including conversation transcript, pronunciation scores, and grammar error counts to the User's learning record
10. THE AI_Voice_Service SHALL support adjustable conversation difficulty levels (beginner, intermediate, advanced) that control vocabulary complexity and speaking speed
11. IF the AI_Voice_Service fails to recognize the User's speech input after 5 seconds of silence, THEN THE AI_Voice_Service SHALL prompt the User with a suggested sentence to continue the conversation
12. THE Frontend_App SHALL provide a real-time waveform visualization during voice recording to indicate that the microphone is active and capturing audio
