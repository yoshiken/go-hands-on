# データベース設計書

## 概要
社内リンク共有APIのためのデータベース設計。
MySQLを使用し、ユーザー管理とリンク管理機能を提供する。

## ER図概要
```
[users] 1 ─── 1 [user_info]
   │
   1
   │
   *
[links] * ─── * [link_tags] * ─── 1 [tags]
```

## テーブル設計

### 1. usersテーブル
ユーザーの基本識別情報を管理するテーブル

| カラム名 | データ型 | 制約 | 説明 |
|----------|----------|------|------|
| id | INT | PRIMARY KEY, AUTO_INCREMENT | ユーザーID |
| created_at | TIMESTAMP | NOT NULL, DEFAULT CURRENT_TIMESTAMP | 作成日時 |
| updated_at | TIMESTAMP | NOT NULL, DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP | 更新日時 |

#### インデックス
- PRIMARY KEY (id)

#### サンプルデータ
```sql
INSERT INTO users () VALUES (), ();
```

---

### 2. user_infoテーブル
ユーザーの詳細情報を管理するテーブル

| カラム名 | データ型 | 制約 | 説明 |
|----------|----------|------|------|
| user_id | INT | PRIMARY KEY, FOREIGN KEY → users(id) | ユーザーID |
| email | VARCHAR(255) | UNIQUE, NOT NULL | メールアドレス（ログイン用） |
| password_hash | VARCHAR(255) | NOT NULL | パスワードハッシュ |
| name | VARCHAR(100) | NOT NULL | ユーザー名 |
| created_at | TIMESTAMP | NOT NULL, DEFAULT CURRENT_TIMESTAMP | 作成日時 |
| updated_at | TIMESTAMP | NOT NULL, DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP | 更新日時 |

#### インデックス
- PRIMARY KEY (user_id)
- FOREIGN KEY fk_user_info_user_id (user_id) REFERENCES users(id) ON DELETE CASCADE
- UNIQUE KEY unique_email (email)

#### サンプルデータ
```sql
INSERT INTO user_info (user_id, email, password_hash, name) VALUES
(1, 'yamada@company.com', '$2a$10$...', '山田太郎'),
(2, 'sato@company.com', '$2a$10$...', '佐藤花子');
```

---

### 3. linksテーブル
共有リンク情報を管理するテーブル

| カラム名 | データ型 | 制約 | 説明 |
|----------|----------|------|------|
| id | INT | PRIMARY KEY, AUTO_INCREMENT | リンクID |
| user_id | INT | NOT NULL, FOREIGN KEY → users(id) | 投稿者のユーザーID |
| url | TEXT | NOT NULL | リンクURL |
| title | VARCHAR(200) | NOT NULL | リンクタイトル |
| description | TEXT | NULL | リンクの説明 |
| category | VARCHAR(50) | NULL | カテゴリ |
| created_at | TIMESTAMP | NOT NULL, DEFAULT CURRENT_TIMESTAMP | 作成日時 |
| updated_at | TIMESTAMP | NOT NULL, DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP | 更新日時 |

#### インデックス
- PRIMARY KEY (id)
- FOREIGN KEY fk_links_user_id (user_id) REFERENCES users(id)
- INDEX idx_category (category)
- INDEX idx_created_at (created_at)
- INDEX idx_user_id (user_id)

#### サンプルデータ
```sql
INSERT INTO links (user_id, url, title, description, category) VALUES
(1, 'https://golang.org', 'Go公式サイト', 'Goプログラミング言語の公式サイト', 'プログラミング'),
(1, 'https://gin-gonic.com', 'Gin Web Framework', 'Go用の高性能Webフレームワーク', 'フレームワーク'),
(2, 'https://docs.docker.com', 'Docker Documentation', 'Dockerの公式ドキュメント', 'インフラ');
```

---

### 4. tagsテーブル
タグマスタ情報を管理するテーブル

| カラム名 | データ型 | 制約 | 説明 |
|----------|----------|------|------|
| id | INT | PRIMARY KEY, AUTO_INCREMENT | タグID |
| name | VARCHAR(50) | UNIQUE, NOT NULL | タグ名 |
| created_at | TIMESTAMP | NOT NULL, DEFAULT CURRENT_TIMESTAMP | 作成日時 |

#### インデックス
- PRIMARY KEY (id)
- UNIQUE KEY unique_name (name)
- INDEX idx_name (name)

#### サンプルデータ
```sql
INSERT INTO tags (name) VALUES
('Go'), ('Gin'), ('Web'), ('言語'), ('公式'),
('フレームワーク'), ('Docker'), ('コンテナ'), ('ドキュメント'), ('インフラ');
```

---

### 5. link_tagsテーブル
リンクとタグの関連を管理する中間テーブル

| カラム名 | データ型 | 制約 | 説明 |
|----------|----------|------|------|
| id | INT | PRIMARY KEY, AUTO_INCREMENT | ID |
| link_id | INT | NOT NULL, FOREIGN KEY → links(id) | リンクID |
| tag_id | INT | NOT NULL, FOREIGN KEY → tags(id) | タグID |
| created_at | TIMESTAMP | NOT NULL, DEFAULT CURRENT_TIMESTAMP | 作成日時 |

#### インデックス
- PRIMARY KEY (id)
- FOREIGN KEY fk_link_tags_link_id (link_id) REFERENCES links(id) ON DELETE CASCADE
- FOREIGN KEY fk_link_tags_tag_id (tag_id) REFERENCES tags(id) ON DELETE CASCADE
- UNIQUE KEY unique_link_tag (link_id, tag_id)
- INDEX idx_link_id (link_id)
- INDEX idx_tag_id (tag_id)

#### サンプルデータ
```sql
-- リンク1: Go公式サイト → [Go, 言語, 公式]
INSERT INTO link_tags (link_id, tag_id) VALUES
(1, 1), (1, 4), (1, 5);

-- リンク2: Gin Web Framework → [Go, Gin, Web, フレームワーク]
INSERT INTO link_tags (link_id, tag_id) VALUES
(2, 1), (2, 2), (2, 3), (2, 6);

-- リンク3: Docker Documentation → [Docker, コンテナ, ドキュメント, インフラ]
INSERT INTO link_tags (link_id, tag_id) VALUES
(3, 7), (3, 8), (3, 9), (3, 10);
```

---

## データベース作成用SQL

```sql
-- データベース作成
CREATE DATABASE go_hands_on CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
USE go_hands_on;

-- usersテーブル作成
CREATE TABLE users (
    id INT PRIMARY KEY AUTO_INCREMENT,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
);

-- user_infoテーブル作成
CREATE TABLE user_info (
    user_id INT PRIMARY KEY,
    email VARCHAR(255) UNIQUE NOT NULL,
    password_hash VARCHAR(255) NOT NULL,
    name VARCHAR(100) NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,

    FOREIGN KEY fk_user_info_user_id (user_id) REFERENCES users(id) ON DELETE CASCADE
);

-- linksテーブル作成
CREATE TABLE links (
    id INT PRIMARY KEY AUTO_INCREMENT,
    user_id INT NOT NULL,
    url TEXT NOT NULL,
    title VARCHAR(200) NOT NULL,
    description TEXT NULL,
    category VARCHAR(50) NULL,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,

    FOREIGN KEY fk_links_user_id (user_id) REFERENCES users(id),
    INDEX idx_category (category),
    INDEX idx_created_at (created_at),
    INDEX idx_user_id (user_id)
);

-- tagsテーブル作成
CREATE TABLE tags (
    id INT PRIMARY KEY AUTO_INCREMENT,
    name VARCHAR(50) UNIQUE NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,

    INDEX idx_name (name)
);

-- link_tagsテーブル作成
CREATE TABLE link_tags (
    id INT PRIMARY KEY AUTO_INCREMENT,
    link_id INT NOT NULL,
    tag_id INT NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,

    FOREIGN KEY fk_link_tags_link_id (link_id) REFERENCES links(id) ON DELETE CASCADE,
    FOREIGN KEY fk_link_tags_tag_id (tag_id) REFERENCES tags(id) ON DELETE CASCADE,
    UNIQUE KEY unique_link_tag (link_id, tag_id),
    INDEX idx_link_id (link_id),
    INDEX idx_tag_id (tag_id)
);
```

## 仕様詳細

### バリデーション制約
#### usersテーブル
- **id**: 自動生成される一意な識別子

#### user_infoテーブル
- **email**: 有効なメールアドレス形式
- **password**: 最低8文字以上（ハッシュ化前）
- **name**: 1-100文字

#### linksテーブル
- **url**: 有効なURL形式
- **title**: 1-200文字
- **description**: 最大1000文字
- **category**: 最大50文字

#### tagsテーブル
- **name**: 1-50文字、ユニーク制約

#### link_tagsテーブル
- **link_id + tag_id**: 複合ユニーク制約
- 1つのリンクに最大10個のタグ（アプリケーション側で制御）

### セキュリティ考慮事項
- パスワードはbcryptでハッシュ化
- 外部キー制約でデータ整合性保証
- タイムスタンプ自動更新

### パフォーマンス考慮事項
- categoryとcreated_atにインデックス設定
- 検索性能向上のためのuser_idインデックス
- タグ検索用のlink_id、tag_idインデックス
- ON DELETE CASCADEでデータ整合性保証
