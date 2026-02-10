# Requirements Document

## Introduction

本文档定义了印刷ERP系统中纸质管理模块的需求。纸质（PaperType）是物料类别和物料之间的中间层，用于统一管理同一纸质不同规格的基本属性。通过纸质层，可以实现纸质属性的集中管理，并在物料关联时自动继承属性。

> 注意：纸质报价功能已移至采购模块的供应商报价管理中，因为同一纸质在不同供应商、不同时间的报价不同，应按"供应商+物料/纸质+日期"维度管理。

数据层级关系：
```
物料类别(MaterialCategory)：原纸 > 白卡纸
    ↓
纸质(PaperType)：300g地龙白卡纸
    ↓
物料(Material)：300g地龙白卡纸-787×1092mm
```

## Glossary

- **Paper_Type_Service**: 纸质管理服务，负责纸质的增删改查
- **Paper_Type**: 纸质实体，包含纸质基本信息
- **Material_Service**: 物料服务，管理物料信息并关联纸质
- **Paper_Type_Code_Generator**: 纸质编码生成器，自动生成纸质编码

## Requirements

### Requirement 1: 纸质基本信息管理

**User Story:** 作为仓库管理员，我希望能够管理纸质的基本信息，以便统一维护同一纸质的属性。

#### Acceptance Criteria

1. WHEN 创建纸质时 THEN THE Paper_Type_Code_Generator SHALL 自动生成编码，格式为年月日+3位流水号（如：20250115001）
2. WHEN 创建纸质时 THEN THE Paper_Type_Service SHALL 要求填写纸质名称、所属类别和克重
3. WHEN 创建纸质时 THEN THE Paper_Type_Service SHALL 允许选填品牌、产地和备注
4. THE Paper_Type SHALL 包含状态字段，支持启用和禁用两种状态
5. WHEN 纸质被禁用时 THEN THE Paper_Type_Service SHALL 阻止该纸质被新物料关联
6. WHEN 更新纸质时 THEN THE Paper_Type_Service SHALL 禁止修改纸质编码

### Requirement 2: 物料关联

**User Story:** 作为仓库管理员，我希望纸类物料能够关联纸质，以便继承纸质的属性。

#### Acceptance Criteria

1. WHEN 物料类型为纸张时 THEN THE Material_Service SHALL 允许关联纸质
2. WHEN 物料关联纸质时 THEN THE Material_Service SHALL 从纸质继承克重和品牌信息
3. WHEN 纸质的克重或品牌更新时 THEN THE Material_Service SHALL 不自动更新已关联物料的信息
4. WHEN 删除纸质时 THEN THE Paper_Type_Service SHALL 检查是否有关联物料，如有则阻止删除

### Requirement 3: 纸质列表查询

**User Story:** 作为仓库管理员，我希望能够查询和筛选纸质列表，以便快速找到需要的纸质。

#### Acceptance Criteria

1. WHEN 查询纸质列表时 THEN THE Paper_Type_Service SHALL 支持按名称模糊搜索
2. WHEN 查询纸质列表时 THEN THE Paper_Type_Service SHALL 支持按所属类别筛选
3. WHEN 查询纸质列表时 THEN THE Paper_Type_Service SHALL 支持按状态筛选
4. WHEN 查询纸质列表时 THEN THE Paper_Type_Service SHALL 支持按品牌筛选
5. THE Paper_Type_Service SHALL 返回分页结果，包含总数、当前页和每页条数

### Requirement 4: 纸质表单界面

**User Story:** 作为仓库管理员，我希望有友好的表单界面来新增和编辑纸质，以便高效地维护纸质信息。

#### Acceptance Criteria

1. WHEN 打开新增表单时 THEN THE 界面 SHALL 显示所有必填和选填字段
2. WHEN 提交表单时 THEN THE 界面 SHALL 验证必填字段是否已填写
3. WHEN 编辑纸质时 THEN THE 界面 SHALL 禁用编码字段的编辑
4. WHEN 选择所属类别时 THEN THE 界面 SHALL 显示类别树形选择器
5. WHEN 保存成功时 THEN THE 界面 SHALL 关闭表单并刷新列表

### Requirement 5: 物料表单纸质选择

**User Story:** 作为仓库管理员，我希望在物料表单中能够选择纸质，以便建立物料与纸质的关联。

#### Acceptance Criteria

1. WHEN 物料类型为纸张时 THEN THE 物料表单 SHALL 显示纸质选择器
2. WHEN 选择纸质时 THEN THE 物料表单 SHALL 自动填充克重和品牌字段
3. WHEN 纸质选择器打开时 THEN THE 界面 SHALL 只显示启用状态的纸质
