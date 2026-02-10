# Implementation Plan: Data Dictionary Management

## Overview

本实现计划将数据字典管理模块的设计转换为可执行的编码任务。采用增量开发方式，从数据模型开始，逐步实现后端API和前端界面。

## Tasks

- [x] 1. Create database models and migration
  - [x] 1.1 Create dictionary type model (`backend/internal/model/dictionary_type.go`)
    - Define DictionaryType struct with BaseModel embedding
    - Define TableName method
    - _Requirements: 1.1, 1.2, 1.3_
  
  - [x] 1.2 Create dictionary item model (`backend/internal/model/dictionary_item.go`)
    - Define DictionaryItem struct with BaseModel embedding
    - Define DictItemStatus type and constants
    - Define TableName method
    - _Requirements: 2.1, 2.2, 2.3_
  
  - [x] 1.3 Create database migration file (`backend/migrations/xxx_create_dictionary_tables.sql`)
    - Create dictionary_types table
    - Create dictionary_items table with indexes
    - Insert preset dictionary types and items
    - _Requirements: 5.1, 5.2_

- [x] 2. Implement dictionary repository layer
  - [x] 2.1 Create dictionary type repository (`backend/internal/repository/dictionary_type_repository.go`)
    - Implement List, FindByID, FindByCode, Create, Update, Delete methods
    - Implement ExistsByCode, GetItemCount methods
    - _Requirements: 1.1, 1.2, 1.3, 1.4, 1.5, 1.6_
  
  - [x] 2.2 Create dictionary item repository (`backend/internal/repository/dictionary_item_repository.go`)
    - Implement ListByTypeCode, ListEnabledByTypeCode methods
    - Implement FindByID, Create, Update, Delete methods
    - Implement ExistsByCode, GetMaxSortOrder methods
    - _Requirements: 2.1, 2.2, 2.3, 2.4, 2.5, 2.6, 3.1, 3.2, 3.3_

- [x] 3. Implement dictionary service layer
  - [x] 3.1 Create dictionary service (`backend/internal/service/dictionary_service.go`)
    - Implement type CRUD operations with validation
    - Implement item CRUD operations with validation
    - Implement GetOptions method for dropdown API
    - Implement type code format validation (regex)
    - _Requirements: 1.1-1.6, 2.1-2.6, 3.1-3.3, 4.1-4.4, 6.1-6.5_
  
  - [x] 3.2 Write property tests for dictionary service (`backend/internal/service/dictionary_service_property_test.go`)
    - **Property 1: Type Code Uniqueness**
    - **Property 2: Item Code Uniqueness Within Type**
    - **Property 3: Type Deletion Constraint**
    - **Property 4: Items Filtered By Type**
    - **Property 5: Items Sorted By Sort Order**
    - **Property 6: Options Return Only Enabled Items**
    - **Property 7: Options Format Correctness**
    - **Property 8: Auto-Assign Sort Order**
    - **Property 9: Status Toggle Preserves Item**
    - **Property 10: Type Code Validation**
    - **Property 11: Item Field Validation**
    - **Validates: Requirements 1.2, 1.4, 1.5, 2.1, 2.2, 2.5, 2.6, 3.1, 3.3, 4.1, 4.2, 4.3, 6.1-6.4**

- [x] 4. Checkpoint - Backend core implementation
  - Ensure all tests pass, ask the user if questions arise.

- [x] 5. Implement dictionary handler layer
  - [x] 5.1 Create dictionary handler (`backend/internal/handler/dictionary_handler.go`)
    - Implement ListTypes, CreateType, UpdateType, DeleteType handlers
    - Implement ListItems, CreateItem, UpdateItem, DeleteItem handlers
    - Implement GetOptions handler
    - _Requirements: 1.1-1.6, 2.1-2.6, 4.1-4.4_
  
  - [x] 5.2 Register dictionary routes (`backend/api/routes.go`)
    - Add dictionary type routes under /api/dictionaries/types
    - Add dictionary item routes under /api/dictionaries/items
    - Add options route under /api/dictionaries/options/:typeCode
    - _Requirements: 4.1-4.4_
  
  - [x] 5.3 Add error codes (`backend/internal/pkg/errors/errors.go`)
    - Add dictionary-related error codes
    - _Requirements: 6.5_

- [x] 6. Implement frontend API module
  - [x] 6.1 Create dictionary API module (`frontend-pc/src/api/dictionary.ts`)
    - Define TypeScript interfaces for dictionary types and items
    - Implement API functions for type CRUD
    - Implement API functions for item CRUD
    - Implement getOptions function for dropdowns
    - _Requirements: 4.1-4.4_

- [x] 7. Implement frontend dictionary management page
  - [x] 7.1 Create dictionary management page (`frontend-pc/src/views/system/dictionary/index.vue`)
    - Implement split-panel layout (types left, items right)
    - Implement type list with search, create, edit, delete
    - Implement item list with create, edit, delete, status toggle
    - Implement sort order editing
    - _Requirements: 7.1-7.5_
  
  - [x] 7.2 Add dictionary route to router (`frontend-pc/src/router/index.ts`)
    - Add dictionary route under /system/dictionary
    - Configure route meta (title, icon, permission)
    - _Requirements: 7.1_

- [x] 8. Checkpoint - Full feature implementation
  - Ensure all tests pass, ask the user if questions arise.

- [x] 9. Create reusable dictionary select component
  - [x] 9.1 Create DictSelect component (`frontend-pc/src/components/DictSelect.vue`)
    - Accept typeCode prop to specify dictionary type
    - Fetch options from API and render as el-select
    - Support v-model binding
    - Cache options to reduce API calls
    - _Requirements: 4.1-4.4_

- [x] 10. Final checkpoint
  - Ensure all tests pass, ask the user if questions arise.

## Notes

- Each task references specific requirements for traceability
- Checkpoints ensure incremental validation
- Property tests validate universal correctness properties
- The DictSelect component enables easy integration with other modules
