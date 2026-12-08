# ユースケース図

ユーザ要求に対するシステムの振る舞い。sudo モデリングの U。画面遷移の参考は `doc/model/old/statedisplaytransition.md`（正本ではない）。

```mermaid
graph LR

user((ログインユーザ))

mentee((メンティ))
mentor((メンター))
pair_mgr((ペア管理権限\nsystem_admin または\nauthority boss|owner))
sys_admin((システム管理者\nsystem_role=system_admin))
analyst((分析者\nsystem_role=analyst))
owner((管理者\nauthority=owner))

subgraph growlink["1on1ミーティングシステム Growlink"]
    subgraph ldap["LDAP認証"]
        ldap_login[ログイン]
    end

    subgraph basic["Basic認証"]
        basic_login[ログイン]
    end

    subgraph auth_common["認証共通"]
        logout[ログアウト]
    end

    subgraph workspace_uc["ワークスペース"]
        read_workspace[面談サマリ・関与一覧]
        read_shared[共有面談一覧]
    end

    subgraph planning["プランニング"]
        read_planning_dir[ディレクトリ参照]
        plan_meetings[面談一覧・作成・一括操作]
        plan_templates[テンプレート CRUD・コピー・ロック]
        plan_pairs[ペア CRUD・共有・一括登録]
    end

    subgraph meeting_uc["面談実施"]
        read_meeting[面談閲覧]
        draft[下書き保存]
        submit[提出]
        cancel_submit[提出取消]
        answer_comment[トピックコメント]
        meeting_comment[面談コメント]
        update_implement_date[実施日設定・クリア]
        update_sharers[面談共有先更新]
        mentor_complete[メンター完了操作]
    end

    subgraph setting["個人設定"]
        update_profile[プロフィール・LINE WORKS ID]
        update_notify[通知種別ON/OFF]
        upload_icon[アイコンアップロード]
        delete_icon[アイコン削除]
    end

    subgraph notify_uc["LINE WORKS通知"]
        send_notify[イベント連動送信]
        send_remind_cron[定期リマインド送信]
    end

    subgraph mng_admin["管理"]
        manage_users[ユーザ CRUD・停止・権限]
        manage_org[部署・チーム・役職]
        edit_remind_setting[定期実施・通知スケジュール]
        edit_lineworks_template[通知文編集・プレビュー]
    end

    subgraph log_uc["ログ"]
        download_audit_log[監査ログダウンロード]
    end

    subgraph progress_uc["進捗"]
        read_progress[進捗閲覧・集計]
    end
end

subgraph LDAPServer["LDAPサーバー"]
    search[ユーザー検索]
    ad_login[ADアカウント認証]
end

subgraph LineWorks["LINE WORKS"]
    lw_send[メッセージ送信API]
end

mentee ~~~ mentor
mentor ~~~ pair_mgr
pair_mgr ~~~ sys_admin
sys_admin ~~~ analyst
analyst ~~~ owner

%% 全ユーザ共通
user --> logout
user --> read_workspace
user --> read_shared
user --> read_planning_dir
user --> plan_meetings
user --> plan_templates
user --> read_meeting
user --> update_profile
user --> update_notify
user --> upload_icon
user --> delete_icon
user --> ldap_login

%% メンティ
mentee --> draft
mentee --> submit
mentee --> cancel_submit
mentee --> answer_comment
mentee --> meeting_comment
mentee --> update_implement_date

%% メンター（pairings.mentor_id）
mentor -->|pairings| read_meeting
mentor -->|pairings| answer_comment
mentor -->|pairings| meeting_comment
mentor --> mentor_complete
mentor --> update_sharers

%% ペア管理（プランニング /pairs）
pair_mgr --> plan_pairs

%% システム管理者
sys_admin --> mng_admin
sys_admin --> log_uc
sys_admin --> read_progress
sys_admin --> edit_remind_setting
sys_admin --> edit_lineworks_template
sys_admin --> plan_templates

%% 分析者
analyst --> read_progress

%% Owner（Basic）
owner --> basic_login
owner --> read_meeting
owner --> plan_meetings
owner --> plan_pairs
owner -.-> ldap_login

%% 認証・外部
ldap_login --> search
ldap_login --> ad_login
send_notify --> lw_send
send_remind_cron --> lw_send

growlink -.->|提出・面談作成等| send_notify
growlink -.->|cron| send_remind_cron

%% --- ユースケース詳細（テキスト補足） ---

%% UC-01 ログイン（LDAP）
%% アクター: 一般ユーザ（mentee / mentor / pair_mgr / sys_admin / analyst）
%% 主成功: POST /api/v1/login（ldap）→ LDAP Search + Authenticate → JWT → SPA

%% UC-02 ログイン（Basic）
%% アクター: owner（password を持つユーザ）
%% 主成功: POST /api/v1/login（basic）→ users.password 照合 → JWT

%% UC-03 ワークスペース
%% GET / → 関与面談。GET /api/v1/meetings/involved, /shared
%% GET /api/v1/planning/directory でユーザツリー

%% UC-04 プランニング
%% 面談: /planning/meetings（作成・一括テンプレート/共有/実施日/削除）
%% テンプレート: /planning/templates（default 更新は system_admin のみ）
%% ペア: /planning/pairs（HasPairManagementAccess: system_admin または authority boss|owner）

%% UC-05 面談回答・提出
%% 下書き: POST /api/v1/meetings/:uuid/draft
%% 提出: POST /api/v1/meetings/:uuid/submit（draft → done）
%% 提出取消: POST /api/v1/meetings/:uuid/draft/cancel

%% UC-06 コメント・共有
%% answer-comment / meeting-comment API
%% PUT /api/v1/meetings/:uuid/sharers、pairings/:uuid/sharers
%% 閲覧: メンティ、pairings メンター、department_members is_head/is_manager、team_members.is_reader、sharers、owner

%% UC-07 個人設定
%% GET/PUT /api/v1/setting/profile, PUT /api/v1/setting（通知フラグ・line_works_id）
%% POST/DELETE /api/v1/setting/icon

%% UC-08 LINE WORKS 通知
%% イベント連動: 提出・提出取消・面談作成・実施日設定/クリア等（lineworks_usecase）
%% 受信可否: users の種類別 notify_* フラグ
%% 文面: line_works_message_settings（管理画面 PUT .../line-works-messages）
%% 定期: cron が未提出・未実施を送信（system_settings の通知スケジュール）

%% UC-09 管理（system_admin のみ）
%% /management: ユーザ・組織・役職、リマインド/定期面談設定、LINE WORKS 通知文
%% API プレフィックス: /api/v1/management/*

%% UC-10 ログ（system_admin）
%% /log → POST /api/v1/log/download、GET .../download/:key

%% UC-11 進捗（system_admin / analyst。ナビ表示は frontend navigation.ts）
%% /progress → /api/v1/progress/*

%% UC-12 定期ミーティング自動作成
%% cron + system_settings.meeting_week / meeting_weekday → meetings 生成

%% Out of scope（本図の詳細外）
%% - histories / read_commentables テーブル
%% - user_relationships / user_reference_*（廃止済み）
```