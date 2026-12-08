# オブジェクト図

ドメインモデルの具体例。sudo モデリングの O。

シナリオ: 4月の 1on1 でメンティ田中が下書き保存後に提出する。メンター佐藤がトピックにコメントし、提出通知が LINE WORKS で佐藤へ届く。部署長の鈴木（is_head）と分析者山田が進捗を参照する。

```mermaid
classDiagram
    direction TB

    class 田中 {
        <<User>>
        uuid = u-tanaka
        name = 田中 太郎
        email = tanaka@example.com
        authority = general
        systemRole = none
        notifyRemindEnabled = true
    }

    class 佐藤 {
        <<User>>
        uuid = u-sato
        name = 佐藤 花子
        email = sato@example.com
        authority = general
        notifySubmitEnabled = true
        lineWorksID = lw-sato
    }

    class 鈴木 {
        <<User>>
        uuid = u-suzuki
        name = 鈴木 部長
        email = suzuki@example.com
        authority = general
        systemRole = none
    }

    class DM鈴木 {
        <<DepartmentMember>>
        isHead = true
        isManager = true
        department = 営業部
    }

    class 山田 {
        <<User>>
        uuid = u-yamada
        name = 山田 分析
        email = analyst@example.com
        authority = general
        systemRole = analyst
    }

    class P1 {
        <<Pairing>>
        mentorID = 佐藤
        menteeID = 田中
        isTemporary = false
    }

    class T1 {
        <<Template>>
        title = 月次1on1標準
        userID = 山田
        isDefault = true
    }

    class Topic1 {
        <<Topic>>
        displayNo = 1
        question = 今月の成果は？
        isRequire = true
    }

    class M1 {
        <<Meeting>>
        uuid = mt-2026-04
        implementedAt = 2026-04-10
        status = done
        templateID = T1
        pairingID = P1
    }

    class A1 {
        <<Answer>>
        content = KPIを達成しました
        userID = 田中
    }

    class AC1 {
        <<AnswerComment>>
        content = 具体的な数字も共有してほしい
        userID = 佐藤
    }

    class LW提出 {
        <<LineWorksMessageKind>>
        kind = 提出
    }

    class SS {
        <<SystemSettings>>
        meetingWeek = 2
        meetingWeekday = 4
        defaultTemplateID = T1
        notifyStartWeek = 1
        notifyTime = 09:00
    }

    鈴木 --> DM鈴木
    佐藤 --> P1 : mentor
    田中 --> P1 : mentee
    山田 --> T1 : 作成
    T1 --> Topic1
    P1 --> M1
    T1 --> M1
    M1 --> A1
    Topic1 --> A1
    田中 --> A1 : 回答者
    A1 --> AC1
    佐藤 --> AC1 : コメント
    SS --> T1 : デフォルト
    田中 ..> LW提出 : 提出イベント
    LW提出 ..> 佐藤 : LINE WORKS（notifySubmitEnabled）
    鈴木 ..> M1 : is_head で営業部の done を参照可
    山田 ..> M1 : analyst で進捗集計に含む
```

%% この時点の状態
%% 1. system_settings により第2週木曜が次回実施日としてワークスペースに表示（cron で meetings 生成は別タイミング）
%% 2. 田中が draft 保存後 API で status=done に提出
%% 3. 佐藤は pairings 経由で閲覧し answer_comments を投稿
%% 4. 佐藤の notify_submit_enabled が true のとき提出通知が LINE WORKS へ（文面は line_works_message_settings）
%% 5. 鈴木は department_members.is_head により田中の done ミーティングを閲覧可
%% 6. 山田は system_role=analyst で /progress の集計を参照。system_admin も同様に進捗可