# ER図

正本。テーブル定義は `internal/domain/entity` と一致させる。

```mermaid
erDiagram

%% 各テーブルは bigint id PKを所持
%% 各テーブルは created_at, updated_at, deleted_atを所持
%% 各テーブルは uuid uuid UK(Unique Key)を所持
%% tables { bigint id PK, datetime created_at, datetime updated_at, deleted_at } が存在する前提とする。
%% pending|draft|done / general|boss|owner / boss|subordinate / none|system_admin|analyst / none|department|team|subordinate は Domain Value Object（列挙体）。マスタテーブルは持たない。
%% VO列は smallint で保持する。
%% histories / read_commentables テーブルは持たない。
%% users.image_uri はプロフィール画像の保存先（nullable）。バイナリ列は持たない。ImageBase64 は永続化しない。
%% ユーザの部署所属・役職は department_members（user_id, department_id, role_id）で管理する。

%% ユーザ系
users {
    text name "not null"
    text email "not null"
    text password "nullable。Basic認証用。Owner は Basic ログインに制限する運用"
    text image_uri "nullable。イメージ画像の保存先"
    smallint authority "not null, general|boss|owner"
    smallint system_role "not null, default 1(none)。none|system_admin|analyst"
    smallint operation_target "not null, default 1(none)。none|department|team|subordinate"
    boolean suspended "not null, default false。停止中"
    text line_works_id "not null, default 空文字。LINE WORKS ID"
    boolean notify_remind_enabled "not null, default false。未提出・未実施のリマインド"
    boolean notify_submit_enabled "not null, default false。提出通知"
    boolean notify_cancel_submitted_enabled "not null, default false。提出取消通知"
    boolean notify_create_meeting_enabled "not null, default false。面談作成通知"
    boolean notify_set_implement_date_enabled "not null, default false。面談日設定通知"
    boolean notify_clear_implement_date_enabled "not null, default false。面談日初期化通知"
}

team_members {
    boolean is_reader "not null, default false。チームリーダーフラグ"

    bigint team_id FK
    bigint member_id FK
}
teams ||--o{ team_members: "チームID"
users ||--o{ team_members: "メンバーID"

department_members {
    boolean is_head "not null, default false。部長。is_manager も true"
    boolean is_manager "not null, default false。部内と子孫部署の面談を参照"

    bigint role_id FK "not null"
    bigint department_id FK "UK(department_id, user_id)"
    bigint user_id FK "UK(department_id, user_id)"
}
departments ||--o{ department_members: "部署メンバー"
users ||--o{ department_members: "ユーザ"
roles ||--|| department_members: "役職"

departments {
    text name "not null"
    number order_no "表示順。この数値が低いものが上に表示される。"

    bigint head_user_id FK "not null, default 0。部署長"
}

roles {
    text name "not null"
}

teams {
    text name "not null"
    number order_no

    bigint department_id FK
}
departments ||--|{ teams: "部署＞チーム（SM以下のチームを想定）"

pairings {
    boolean is_temporary "not null, default false。一時ペア"
    
    bigint mentor_id FK "メンター"
    bigint mentee_id FK "メンティ"
    bigint created_by_user_id FK "not null, default 0。作成者"
}
%% pairings: 1on1 の mentor–mentee（1行1ペア）。ミーティング作成・メンター閲覧の基準
users ||--o{ pairings: "Mentor"
users ||--o{ pairings: "Mentee"

pairing_sharers {
    bigint pairing_id FK
    bigint user_id FK
}
pairings ||--o{ pairing_sharers: ""
users ||--o{ pairing_sharers: ""

%% ミーティング系
%% status が done 以外では他ユーザから見られないようにする
meetings {
    datetime scheduled_at "ミーティング実施予定日, YYYY/MM/01 00:00:00は年月のみが必ず入るものとする"
    datetime implemented_at "nullable。ミーティング実施日"
    smallint status "not null, pending|draft|done"

    bigint template_id FK
    bigint pairing_id FK
    bigint created_by_user_id FK "not null, default 0。作成者"
}
templates ||--o{ meetings: "ミーティングにはテンプレートの指定が必須"
pairings ||--o{ meetings: "参加ペア"

meeting_sharers {
    bigint meeting_id FK
    bigint user_id FK
}
meetings ||--o{ meeting_sharers: ""
users ||--o{ meeting_sharers: "共有先ユーザ"

templates {
    text title
    text description "not null, default 空文字"
    boolean is_sample "not null, default false。サンプルテンプレート"
    boolean is_lock "not null, default false"
    boolean is_default "not null, default false。ミーティング作成時の初期テンプレート（同時にtrueは1件）"

    bigint creator_id FK "作成者のユーザID（列名 creator_id）"
}
users ||--o{ templates: "テンプレートには作成者が存在"

topics {
    number display_no "表示順序 1~N"
    text question "not null"
    text description "not null, default 空文字"
    bool is_require "not null"

    bigint template_id FK
}
templates ||--|{ topics: "テンプレートに対して、１以上のトピックが存在する"

answers {
    text content "not null"

    bigint meeting_id FK
    bigint topic_id FK
    bigint user_id FK "回答者ユーザID（メンティ）"
}
meetings ||--o{ answers: ""
topics ||--o{ answers: ""
users ||--o{ answers: "メンティの回答"

meeting_comments {
    text content "not null"
    boolean is_limited "not null, default false。限定公開"

    bigint meeting_id FK
    bigint user_id FK
}
meetings ||--o{ meeting_comments: ""
users ||--o{ meeting_comments: ""

answer_comments {
    text content "nullable"

    bigint answer_id FK
    bigint user_id FK
}
answers ||--o| answer_comments: ""
users ||--o{ answer_comments: "メンターID"

system_settings {
    number NotifyStartWeek "not null; default 5"
    text NotifyTime "not null; default 10:00"
    boolean NotifyAtMonday "not null; default true"
    boolean NotifyAtTuesday "not null; default true"
    boolean NotifyAtWednesday "not null; default true"
    boolean NotifyAtThursday "not null; default true"
    boolean NotifyAtFriday "not null; default true"
}
templates ||--o| system_settings: "default_template_id"

periodicary_create_meeting_ignore_settings {
    text description "not null"
    datetime ignored_at_from "UK(ignored_at_from, ignored_at_to)"
    datetime ignored_at_to "UK(ignored_at_from, ignored_at_to)"
    bigint user_id FK "作成者ID"
}
users ||--o{ periodicary_create_meeting_ignore_settings: "作成者"

department_hierarchies {
    bigint parent_department_id FK
    bigint child_department_id FK
}
departments ||--o{ department_hierarchies: "parent_department_id"
departments ||--o{ department_hierarchies: "child_department_id"

department_roles {
    text name "ロール名。表示上利用するのみのため自由入力"

    bigint user_id FK
    bigint department_id FK
}
users ||--o{ department_roles: "役職名"
departments ||--o{ department_roles: "部署ID"
```


%% authority 閲覧範囲（列コメント補足）
%% - general: 自分がメンティのミーティング
%% - メンター閲覧: pairings.mentor_id
%% - department_members.is_head または is_manager: その部署と子孫部署のメンバー、および所属チームのメンティー面談
%% - team_members.is_reader: そのチームのメンティー面談
%% - boss: user_relationships で部下のミーティング
%% - owner: 全件
%% 役職名（department_roles.name や SM 表示）は参照判定に使わない
%% system_role: none / system_admin（システム管理者）/ analyst（分析者）
