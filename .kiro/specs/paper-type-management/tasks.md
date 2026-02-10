# Implementation Plan: 纸质管理模块

## Overview

本实现计划将纸质管理模块分解为可执行的编码任务，按照后端模型→仓储层→服务层→处理层→前端的顺序实现。每个任务都引用具体的需求条款，确保完整覆盖所有功能需求。

> 注意：报价相关任务（价格计算器、报价字段）已移除，报价功能将在采购模块的供应商报价管理中实现。

## Tasks

- [x] 1. 创建纸质数据模型和数据库迁移
  - [x] 1.1 创建 PaperType 模型 (`backend/internal/model/paper_type.go`)
    - 定义 PaperTypeStatus 枚举（enabled/disabled）
    - 定义 PaperType 结构体，包含所有字段
    - 实现 TableName() 方法
    - _Requirements: 1.1, 1.4_
  
  - [x] 1.2 创建数据库迁移脚本
    - 创建 paper_types 表
    - 修改 materials 表添加 paper_type_id 外键
    - _Requirements: 2.1_

- [x] 2. 实现纸质仓储层
  - [x] 2.1 创建 PaperTypeRepository (`backend/internal/repository/paper_type_repository.go`)
    - 实现 Create、Update、Delete、FindByID 方法
    - 实现 FindAll 分页查询方法（支持筛选）
    - 实现 GetMaxCodeByDatePrefix 方法（用于编码生成）
    - 实现 HasMaterials 方法（检查关联物料）
    - 实现 FindEnabledOptions 方法
    - _Requirements: 1.1, 2.4, 3.1, 3.2, 3.3, 3.4, 3.5, 5.3_

- [x] 3. 实现纸质服务层
  - [x] 3.1 创建 PaperTypeService (`backend/internal/service/paper_type_service.go`)
    - 实现 generateCode 方法（自动生成编码）
    - 实现 CreatePaperType 方法
    - 实现 UpdatePaperType 方法（编码不可修改）
    - 实现 DeletePaperType 方法（检查关联物料）
    - 实现 GetPaperType 方法
    - 实现 ListPaperTypes 方法（支持筛选和分页）
    - 实现 GetOptions 方法（只返回启用状态）
    - _Requirements: 1.1, 1.2, 1.3, 1.5, 1.6, 2.4, 3.1, 3.2, 3.3, 3.4, 3.5, 5.3_
  
  - [x] 3.2 编写纸质服务属性测试
    - **Property 1: 编码生成格式正确性**
    - **Property 2: 创建请求字段验证**
    - **Property 3: 编码不可变性**
    - **Property 8: 列表查询筛选功能**
    - **Property 9: 分页结果正确性**
    - **Property 10: 选项只返回启用状态**
    - **Validates: Requirements 1.1, 1.2, 1.3, 1.6, 3.1-3.5, 5.3**
  
  - [x] 3.3 编写纸质服务单元测试
    - 测试创建成功和失败场景
    - 测试更新成功和失败场景
    - 测试删除保护逻辑
    - _Requirements: 1.2, 1.3, 1.6, 2.4_

- [x] 4. Checkpoint - 确保服务层测试通过
  - 运行所有测试，确保通过
  - 如有问题请询问用户

- [x] 5. 实现纸质 HTTP 处理层
  - [x] 5.1 创建 PaperTypeHandler (`backend/internal/handler/paper_type_handler.go`)
    - 实现 CreatePaperType 处理函数
    - 实现 UpdatePaperType 处理函数
    - 实现 DeletePaperType 处理函数
    - 实现 GetPaperType 处理函数
    - 实现 ListPaperTypes 处理函数
    - 实现 GetOptions 处理函数
    - _Requirements: 1.1-1.6, 3.1-3.5, 5.3_
  
  - [x] 5.2 注册路由
    - 在路由配置中添加纸质相关路由
    - _Requirements: 所有后端需求_

- [x] 6. Checkpoint - 确保后端 API 测试通过
  - 运行所有测试，确保通过
  - 如有问题请询问用户

- [x] 7. 修改物料模型和服务以支持纸质关联
  - [x] 7.1 修改 Material 模型
    - 添加 PaperTypeID 字段
    - 添加 PaperType 关联关系
    - _Requirements: 2.1_
  
  - [x] 7.2 修改 MaterialService
    - 在创建/更新物料时处理纸质关联
    - 实现从纸质继承克重和品牌的逻辑
    - 验证纸质状态（禁用不可关联）
    - _Requirements: 2.1, 2.2, 2.3, 1.5_
  
  - [x] 7.3 编写物料关联属性测试
    - **Property 4: 禁用纸质不可关联**
    - **Property 5: 物料关联属性继承**
    - **Property 6: 纸质更新不影响已关联物料**
    - **Property 7: 有关联物料时删除保护**
    - **Validates: Requirements 1.5, 2.2, 2.3, 2.4**

- [x] 8. Checkpoint - 确保物料关联测试通过
  - 运行所有测试，确保通过
  - 如有问题请询问用户

- [x] 9. 实现前端 API 接口
  - [x] 9.1 创建纸质 API 模块 (`frontend-pc/src/api/paperType.ts`)
    - 定义 TypeScript 类型接口
    - 实现所有 API 调用函数
    - _Requirements: 所有前端需求_

- [x] 10. 实现前端纸质列表页面
  - [x] 10.1 创建纸质列表页面 (`frontend-pc/src/views/basic/paper-type/index.vue`)
    - 实现表格展示
    - 实现搜索和筛选功能
    - 实现分页功能
    - 实现新增、编辑、删除操作
    - _Requirements: 3.1, 3.2, 3.3, 3.4, 3.5, 4.5_

- [x] 11. 实现前端纸质表单组件
  - [x] 11.1 创建纸质表单组件 (`frontend-pc/src/views/basic/paper-type/components/PaperTypeForm.vue`)
    - 实现表单字段和验证
    - 实现新增/编辑模式切换
    - 实现类别选择器集成
    - _Requirements: 4.1, 4.2, 4.3, 4.4_

- [x] 12. 实现前端纸质选择器组件
  - [x] 12.1 创建纸质选择器组件 (`frontend-pc/src/components/PaperTypeSelector.vue`)
    - 实现下拉选择功能
    - 显示纸质名称、克重、品牌
    - 实现选中事件
    - _Requirements: 5.1, 5.3_

- [x] 13. 修改物料表单集成纸质选择
  - [x] 13.1 修改物料表单组件
    - 添加纸质选择器（仅纸张类型显示）
    - 实现选择纸质后自动填充克重和品牌
    - _Requirements: 5.1, 5.2, 5.3_

- [x] 14. 添加路由配置
  - [x] 14.1 配置前端路由
    - 添加纸质管理页面路由
    - _Requirements: 所有前端需求_

- [x] 15. Final Checkpoint - 确保所有测试通过
  - 运行所有后端测试
  - 验证前端页面功能
  - 如有问题请询问用户

## Notes

- 每个任务都引用了具体的需求条款以确保可追溯性
- Checkpoint 任务用于增量验证
- 属性测试验证通用正确性属性
- 单元测试验证具体示例和边界情况
- 所有测试任务都是必需的，确保全面的测试覆盖
- 报价功能已移至采购模块（printing-erp-system spec 的供应商报价管理）
