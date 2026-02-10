# Implementation Plan: Material Category Management

## Overview

本实现计划将物料类别管理模块分解为后端和前端两个主要部分，采用增量开发方式，确保每个步骤都能验证核心功能。

技术栈：
- 后端：Go + Gin + GORM + MySQL
- 前端：Vue 3 + Element Plus + TypeScript

## Tasks

- [x] 1. 后端数据模型和数据库迁移
  - [x] 1.1 创建 MaterialCategory 模型 (`backend/internal/model/material_category.go`)
    - 定义 CategoryStatus、PricingMethod 枚举
    - 定义 CategoryConfig 结构体
    - 定义 MaterialCategory 结构体，包含所有字段
    - _Requirements: 1.1, 1.4, 1.5, 2.1-2.4_
  
  - [x] 1.2 创建数据库迁移脚本
    - 创建 material_categories 表
    - 添加索引（parent_id, path, status）
    - _Requirements: 1.1, 1.4_

- [x] 2. 后端 Repository 层实现
  - [x] 2.1 创建 MaterialCategoryRepository (`backend/internal/repository/material_category_repository.go`)
    - 实现 CRUD 基础方法
    - 实现 FindByCode、ExistsByCode 方法
    - 实现 FindChildren、FindDescendants 方法
    - 实现 HasChildren、HasMaterials 方法
    - 实现 UpdateDescendantPaths、DisableDescendants 方法
    - _Requirements: 3.1-3.5, 4.2, 5.1-5.3, 6.2_

- [x] 3. 后端 Service 层实现
  - [x] 3.1 创建 MaterialCategoryService (`backend/internal/service/material_category_service.go`)
    - 实现 CreateCategory 方法（含 level/path 自动计算）
    - 实现 UpdateCategory 方法（含编码不可修改校验）
    - 实现 DeleteCategory 方法（含子类别/物料检查）
    - _Requirements: 1.2, 1.3, 1.6, 3.1-3.6_
  
  - [x] 3.2 实现树形结构和移动功能
    - 实现 GetTree 方法（构建树形结构）
    - 实现 GetChildren 方法
    - 实现 MoveCategory 方法（含循环引用检查）
    - _Requirements: 5.1-5.5, 6.1-6.4_
  
  - [x] 3.3 实现状态管理和选项功能
    - 实现 ToggleStatus 方法（含级联禁用）
    - 实现 GetOptions 方法（含启用过滤）
    - _Requirements: 4.1-4.4, 8.3, 8.4_
  
  - [x] 3.4 编写属性测试：Level 和 Path 自动计算
    - **Property 1: Level and Path Auto-Calculation**
    - **Validates: Requirements 1.2, 1.3**
  
  - [x] 3.5 编写属性测试：编码唯一性和不可修改
    - **Property 2: Code Uniqueness**
    - **Property 3: Code Immutability**
    - **Validates: Requirements 1.4, 1.6, 3.1, 3.3**
  
  - [x] 3.6 编写属性测试：配置存储往返一致性
    - **Property 4: Config Persistence Round-Trip**
    - **Validates: Requirements 2.1-2.4**
  
  - [x] 3.7 编写属性测试：删除约束
    - **Property 5: Deletion Constraints**
    - **Validates: Requirements 3.4, 3.5**
  
  - [x] 3.8 编写属性测试：级联禁用和启用验证
    - **Property 6: Cascade Disable**
    - **Property 7: Enable Validation**
    - **Validates: Requirements 4.2, 4.4**
  
  - [x] 3.9 编写属性测试：移动操作和循环引用防护
    - **Property 11: Move Operation Correctness**
    - **Property 12: Circular Reference Prevention**
    - **Validates: Requirements 6.2-6.4**

- [x] 4. Checkpoint - 后端核心功能验证
  - Ensure all tests pass, ask the user if questions arise.

- [x] 5. 后端 Handler 层和路由
  - [x] 5.1 创建 MaterialCategoryHandler (`backend/internal/handler/material_category_handler.go`)
    - 实现 GetTree、GetChildren、GetCategory 处理器
    - 实现 CreateCategory、UpdateCategory、DeleteCategory 处理器
    - 实现 MoveCategory、GetOptions 处理器
    - _Requirements: 9.1-9.7_
  
  - [x] 5.2 注册路由
    - 在路由配置中添加物料类别相关路由
    - _Requirements: 9.1-9.7_

- [x] 6. 前端 API 层
  - [x] 6.1 创建 API 模块 (`frontend-pc/src/api/materialCategory.ts`)
    - 定义 TypeScript 接口（CategoryTreeNode, CategoryConfig, etc.）
    - 实现所有 API 调用函数
    - _Requirements: 9.1-9.7_

- [x] 7. 前端视图组件
  - [x] 7.1 创建物料类别管理页面 (`frontend-pc/src/views/basic/material-category/index.vue`)
    - 实现左侧树形结构展示
    - 实现右侧详情表单
    - 实现搜索过滤功能
    - 实现展开/折叠功能
    - _Requirements: 7.1-7.5_
  
  - [x] 7.2 实现类别编辑对话框
    - 创建/编辑类别表单
    - 类别配置编辑（编码前缀、计价方式、库存预警）
    - _Requirements: 2.1-2.4, 3.1-3.3_
  
  - [x] 7.3 实现拖拽排序功能
    - 集成 Element Plus Tree 的拖拽功能
    - 调用移动 API
    - _Requirements: 6.1-6.4_

- [x] 8. 前端选择器组件
  - [x] 8.1 创建可复用的类别选择器组件 (`frontend-pc/src/components/MaterialCategorySelector.vue`)
    - 实现树形选择器
    - 支持单选模式
    - 支持仅显示启用类别
    - _Requirements: 8.1-8.4_

- [x] 9. Checkpoint - 前端功能验证
  - Ensure all tests pass, ask the user if questions arise.

- [x] 10. 集成和完善
  - [x] 10.1 添加菜单配置
    - 在系统菜单中添加"物料类别"入口
    - _Requirements: 7.1_
  
  - [x] 10.2 更新物料模块
    - 在物料表单中集成类别选择器组件
    - _Requirements: 8.1_
  
  - [x] 10.3 编写集成测试
    - API 端点可用性测试
    - 前后端数据格式一致性测试
    - _Requirements: 9.1-9.7_

- [x] 11. Final Checkpoint - 完整功能验证
  - Ensure all tests pass, ask the user if questions arise.

## Notes

- All tasks are required for comprehensive implementation
- Each task references specific requirements for traceability
- Checkpoints ensure incremental validation
- Property tests validate universal correctness properties
- Unit tests validate specific examples and edge cases
