-- ERP基础数据模块迁移
-- 创建供应商、物料分类、计量单位、物料、工序、设备等表

-- 供应商表
CREATE TABLE IF NOT EXISTS suppliers (
    id BIGINT UNSIGNED PRIMARY KEY AUTO_INCREMENT,
    code VARCHAR(50) NOT NULL COMMENT '供应商编码',
    name VARCHAR(200) NOT NULL COMMENT '供应商名称',
    short_name VARCHAR(100) COMMENT '简称',
    type ENUM('paper', 'ink', 'auxiliary', 'comprehensive') NOT NULL COMMENT '类型:纸张/油墨/辅料/综合',
    contact_person VARCHAR(100) COMMENT '联系人',
    phone VARCHAR(50) COMMENT '电话',
    email VARCHAR(100) COMMENT '邮箱',
    address VARCHAR(500) COMMENT '地址',
    bank_name VARCHAR(200) COMMENT '开户行',
    bank_account VARCHAR(100) COMMENT '银行账号',
    tax_number VARCHAR(50) COMMENT '税号',
    grade ENUM('A', 'B', 'C', 'D') DEFAULT 'C' COMMENT '等级',
    status ENUM('qualified', 'pending', 'blacklist') DEFAULT 'pending' COMMENT '状态:合格/待审核/黑名单',
    qualification TEXT COMMENT '资质信息(JSON)',
    remark TEXT COMMENT '备注',
    created_by BIGINT UNSIGNED COMMENT '创建人',
    updated_by BIGINT UNSIGNED COMMENT '更新人',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP NULL,
    UNIQUE KEY uk_code_deleted (code, deleted_at),
    INDEX idx_type (type),
    INDEX idx_status (status),
    INDEX idx_grade (grade)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='供应商表';

-- 物料分类表
CREATE TABLE IF NOT EXISTS material_categories (
    id BIGINT UNSIGNED PRIMARY KEY AUTO_INCREMENT,
    code VARCHAR(50) NOT NULL COMMENT '分类编码',
    name VARCHAR(100) NOT NULL COMMENT '分类名称',
    parent_id BIGINT UNSIGNED COMMENT '父分类ID',
    sort_order INT DEFAULT 0 COMMENT '排序',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP NULL,
    UNIQUE KEY uk_code_deleted (code, deleted_at),
    INDEX idx_parent (parent_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='物料分类表';


-- 计量单位表
CREATE TABLE IF NOT EXISTS units (
    id BIGINT UNSIGNED PRIMARY KEY AUTO_INCREMENT,
    code VARCHAR(20) NOT NULL COMMENT '单位编码',
    name VARCHAR(50) NOT NULL COMMENT '单位名称',
    symbol VARCHAR(10) COMMENT '符号',
    precision_digits INT DEFAULT 2 COMMENT '精度(小数位数)',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP NULL,
    UNIQUE KEY uk_code_deleted (code, deleted_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='计量单位表';

-- 单位换算表
CREATE TABLE IF NOT EXISTS unit_conversions (
    id BIGINT UNSIGNED PRIMARY KEY AUTO_INCREMENT,
    from_unit_id BIGINT UNSIGNED NOT NULL COMMENT '源单位ID',
    to_unit_id BIGINT UNSIGNED NOT NULL COMMENT '目标单位ID',
    conversion_rate DECIMAL(18,6) NOT NULL COMMENT '换算率',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    UNIQUE KEY uk_conversion (from_unit_id, to_unit_id),
    CONSTRAINT fk_uc_from_unit FOREIGN KEY (from_unit_id) REFERENCES units(id),
    CONSTRAINT fk_uc_to_unit FOREIGN KEY (to_unit_id) REFERENCES units(id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='单位换算表';

-- 物料表
CREATE TABLE IF NOT EXISTS materials (
    id BIGINT UNSIGNED PRIMARY KEY AUTO_INCREMENT,
    code VARCHAR(50) NOT NULL COMMENT '物料编码',
    name VARCHAR(200) NOT NULL COMMENT '物料名称',
    spec VARCHAR(200) COMMENT '规格',
    category_id BIGINT UNSIGNED COMMENT '分类ID',
    base_unit_id BIGINT UNSIGNED NOT NULL COMMENT '基本单位ID',
    material_type ENUM('paper', 'ink', 'auxiliary', 'packaging') NOT NULL COMMENT '物料类型:纸张/油墨/辅料/包装材料',
    default_supplier_id BIGINT UNSIGNED COMMENT '默认供应商ID',
    lead_time INT DEFAULT 0 COMMENT '采购提前期(天)',
    safety_stock_min DECIMAL(18,4) DEFAULT 0 COMMENT '安全库存下限',
    safety_stock_max DECIMAL(18,4) DEFAULT 0 COMMENT '安全库存上限',
    -- 纸张特有属性
    paper_grammage DECIMAL(10,2) COMMENT '克重(g/m²)',
    paper_length DECIMAL(10,2) COMMENT '长度(mm)',
    paper_width DECIMAL(10,2) COMMENT '宽度(mm)',
    paper_type VARCHAR(50) COMMENT '纸张类型',
    paper_brand VARCHAR(100) COMMENT '纸张品牌',
    paper_origin VARCHAR(100) COMMENT '纸张产地',
    -- 油墨特有属性
    ink_color_type ENUM('CMYK', 'spot') COMMENT '颜色类型',
    ink_color_code VARCHAR(50) COMMENT '色号',
    ink_brand VARCHAR(100) COMMENT '油墨品牌',
    ink_series VARCHAR(100) COMMENT '油墨系列',
    ink_pantone VARCHAR(50) COMMENT '潘通色号',
    ink_formula TEXT COMMENT '专色配方(JSON)',
    -- 覆膜材料特有属性
    film_type VARCHAR(50) COMMENT '膜类型(亮膜/哑膜/触感膜)',
    film_thickness DECIMAL(10,4) COMMENT '厚度(mm)',
    film_width DECIMAL(10,2) COMMENT '宽度(mm)',
    -- 辅料特有属性
    auxiliary_type VARCHAR(50) COMMENT '辅料类型',
    remark TEXT COMMENT '备注',
    created_by BIGINT UNSIGNED,
    updated_by BIGINT UNSIGNED,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP NULL,
    UNIQUE KEY uk_code_deleted (code, deleted_at),
    INDEX idx_category (category_id),
    INDEX idx_type (material_type),
    INDEX idx_supplier (default_supplier_id),
    CONSTRAINT fk_mat_category FOREIGN KEY (category_id) REFERENCES material_categories(id),
    CONSTRAINT fk_mat_unit FOREIGN KEY (base_unit_id) REFERENCES units(id),
    CONSTRAINT fk_mat_supplier FOREIGN KEY (default_supplier_id) REFERENCES suppliers(id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='物料表';


-- 工序表
CREATE TABLE IF NOT EXISTS processes (
    id BIGINT UNSIGNED PRIMARY KEY AUTO_INCREMENT,
    code VARCHAR(50) NOT NULL COMMENT '工序编码',
    name VARCHAR(100) NOT NULL COMMENT '工序名称',
    process_type VARCHAR(50) COMMENT '工序类型',
    standard_time DECIMAL(10,2) COMMENT '标准工时(分钟/千件)',
    standard_loss_rate DECIMAL(5,2) DEFAULT 0 COMMENT '标准损耗率(%)',
    pricing_method ENUM('piece', 'area', 'color') DEFAULT 'piece' COMMENT '计价方式:按件/按面积/按色数',
    unit_price DECIMAL(18,4) DEFAULT 0 COMMENT '单价',
    equipment_type VARCHAR(50) COMMENT '所需设备类型',
    can_outsource TINYINT(1) DEFAULT 0 COMMENT '是否可外协',
    remark TEXT COMMENT '备注',
    created_by BIGINT UNSIGNED,
    updated_by BIGINT UNSIGNED,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP NULL,
    UNIQUE KEY uk_code_deleted (code, deleted_at),
    INDEX idx_type (process_type)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='工序表';

-- 设备表
CREATE TABLE IF NOT EXISTS equipments (
    id BIGINT UNSIGNED PRIMARY KEY AUTO_INCREMENT,
    code VARCHAR(50) NOT NULL COMMENT '设备编码',
    name VARCHAR(200) NOT NULL COMMENT '设备名称',
    equipment_type VARCHAR(50) NOT NULL COMMENT '设备类型',
    model VARCHAR(100) COMMENT '规格型号',
    daily_capacity DECIMAL(18,2) COMMENT '日产能',
    max_width DECIMAL(10,2) COMMENT '最大幅面宽度(mm)',
    max_length DECIMAL(10,2) COMMENT '最大幅面长度(mm)',
    max_colors INT COMMENT '最大色数(印刷机)',
    status ENUM('normal', 'maintenance', 'disabled') DEFAULT 'normal' COMMENT '状态:正常/维修中/停用',
    location VARCHAR(200) COMMENT '位置(车间/工位)',
    purchase_date DATE COMMENT '购置日期',
    purchase_price DECIMAL(18,2) COMMENT '购置价格',
    depreciation_years INT COMMENT '折旧年限',
    remark TEXT COMMENT '备注',
    created_by BIGINT UNSIGNED,
    updated_by BIGINT UNSIGNED,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP NULL,
    UNIQUE KEY uk_code_deleted (code, deleted_at),
    INDEX idx_type (equipment_type),
    INDEX idx_status (status)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='设备表';

-- 设备维护记录表
CREATE TABLE IF NOT EXISTS equipment_maintenance_records (
    id BIGINT UNSIGNED PRIMARY KEY AUTO_INCREMENT,
    equipment_id BIGINT UNSIGNED NOT NULL COMMENT '设备ID',
    maintenance_type ENUM('routine', 'repair', 'overhaul') NOT NULL COMMENT '维护类型:日常/维修/大修',
    maintenance_date DATE NOT NULL COMMENT '维护日期',
    description TEXT COMMENT '维护内容',
    cost DECIMAL(18,2) DEFAULT 0 COMMENT '维护费用',
    performed_by VARCHAR(100) COMMENT '执行人',
    next_maintenance_date DATE COMMENT '下次维护日期',
    remark TEXT COMMENT '备注',
    created_by BIGINT UNSIGNED,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    INDEX idx_equipment (equipment_id),
    INDEX idx_date (maintenance_date),
    CONSTRAINT fk_emr_equipment FOREIGN KEY (equipment_id) REFERENCES equipments(id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='设备维护记录表';

-- 预设物料分类数据
INSERT INTO material_categories (code, name, parent_id, sort_order) VALUES
('PAPER', '纸张类', NULL, 1),
('INK', '油墨类', NULL, 2),
('AUX', '辅料类', NULL, 3),
('PKG', '包装材料类', NULL, 4);

-- 预设计量单位数据
INSERT INTO units (code, name, symbol, precision_digits) VALUES
('PCS', '张', '张', 0),
('REAM', '令', '令', 2),
('TON', '吨', 't', 4),
('KG', '公斤', 'kg', 3),
('L', '升', 'L', 3),
('EA', '个', '个', 0),
('SET', '套', '套', 0),
('M', '米', 'm', 2),
('SQM', '平方米', 'm²', 4);

-- 预设单位换算关系
INSERT INTO unit_conversions (from_unit_id, to_unit_id, conversion_rate) VALUES
((SELECT id FROM units WHERE code = 'REAM'), (SELECT id FROM units WHERE code = 'PCS'), 500),
((SELECT id FROM units WHERE code = 'TON'), (SELECT id FROM units WHERE code = 'KG'), 1000);

-- 预设工序数据
INSERT INTO processes (code, name, process_type, standard_loss_rate, pricing_method, can_outsource) VALUES
('PRINT', '印刷', 'printing', 3.00, 'color', 1),
('LAMINATE', '覆膜', 'finishing', 1.00, 'area', 1),
('DIE_CUT', '模切', 'finishing', 2.00, 'piece', 1),
('GLUE', '糊盒', 'finishing', 1.50, 'piece', 1),
('PACK', '打包', 'packing', 0.50, 'piece', 0),
('FOIL', '烫金', 'finishing', 2.00, 'area', 1),
('UV', 'UV', 'finishing', 1.00, 'area', 1),
('EMBOSS', '压纹', 'finishing', 1.50, 'area', 1);
