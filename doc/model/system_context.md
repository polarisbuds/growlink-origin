# システム関連図（System Context）

開発するシステムと、関わりのあるアクター・外部システムとの関連。sudo モデリングの S。

```mermaid
graph TB
    user((ユーザ\nLDAP 一般ログイン))
    owner((管理者\nauthority=owner\nBasic ログイン))
    sys_admin((システム管理者\nsystem_role=system_admin))
    analyst((分析者\nsystem_role=analyst))

    subgraph growlink["1on1ミーティングシステム Growlink"]
        spa[SvelteKit SPA]
        api[JSON API / JWT Cookie]
        files[ユーザアイコンファイル]
        cron_meeting[定期面談作成ジョブ]
        cron_remind[未提出・未実施\nリマインドジョブ]
        lw_worker[LINE WORKS 送信処理]
    end

    ldap[LDAPサーバー]
    pg[(PostgreSQL)]
    logfiles[監査ログファイル\nsystem_settings.log_output_path]
    lineworks[LINE WORKS\nメッセージAPI]

    user --> spa
    owner --> spa
    sys_admin --> spa
    analyst --> spa
    spa --> api

    user -.->|ログイン| ldap
    owner -.->|Basic: users.password| api
    owner -.->|LDAP も可| ldap

    api --> pg
    api --> files
    api --> logfiles
    api --> lw_worker
    cron_meeting --> pg
    cron_remind --> pg
    cron_remind --> lw_worker
    lw_worker --> lineworks
    cron_meeting -.->|meeting_week / meeting_weekday / default_template_id| pg
    cron_remind -.->|notifyStartWeek / notifyIntervalDays / notifyTime| pg
```

%% 境界メモ
%% - 認証: 一般ユーザは LDAP。owner は Basic（password 照合）。JWT で API 認証
%% - system_role: none / system_admin（/management, /log）/ analyst（/progress と併用可）
%% - authority: general / boss / owner。ペア管理は system_admin または boss|owner（プランニング /pairs）
%% - pairings = mentor–mentee（1on1）。pairing_sharers / meeting_sharers で閲覧共有
%% - department_members（is_head / is_manager）と team_members（is_reader）で組織スコープ閲覧
%% - meetings.status が done 以外のミーティングは、権限者以外から見えない
%% - LINE WORKS: ユーザ別 notify_* と line_works_message_settings の文面。cron とイベントの両方から lw_worker 経由で送信
%% - user_relationships / user_reference_* は廃止（DB から DROP）
%% - 画面遷移の詳細は doc/model/old/statedisplaytransition.md を参考（SUDO 正本ではない）