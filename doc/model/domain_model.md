# ドメインモデル図

簡易クラス図。属性は代表のみ、メソッドは書かない。sudo モデリングの D。

和英対訳はクラス名・属性の英語が実装名（`internal/domain/entity`, `valueobject`）。

```mermaid
classDiagram
    direction TB

    class User {
        <<集約ルート User>>
        UUID uuid
        氏名 name
        メール email
        パスワード password
        アイコンURI imageURI
        権限 authority
        システムロール systemRole
        停止中 suspended
        LINE WORKS ID lineWorksID
        通知設定 notifyFlags
    }

    class Authority {
        <<値オブジェクト Authority>>
        general
        boss
        owner
    }

    class SystemRole {
        <<値オブジェクト SystemRole>>
        none
        system_admin
        analyst
    }

    class Role {
        名称 name
    }

    class Department {
        名称 name
        表示順 orderNo
        部署長ID headUserID
    }

    class LDAPUser {
        <<外部読取モデル LDAPUser>>
        氏名 name
        メール mail
    }

    class Team {
        名称 name
        表示順 orderNo
        部署ID departmentID
    }

    class TeamMember {
        リーダーか isReader
    }

    class DepartmentMember {
        部長か isHead
        管理者か isManager
        役職ID roleID
    }

    class DepartmentHierarchy {
        親部署ID parentDepartmentID
        子部署ID childDepartmentID
    }

    class Pairing {
        <<集約ルート Pairing>>
        メンターID mentorID
        メンティID menteeID
        一時ペア isTemporary
        作成者ID createdByUserID
    }

    class PairingSharer {
        ユーザID userID
    }

    class Template {
        <<集約ルート Template>>
        タイトル title
        説明 description
        作成者ID userID
        サンプル isSample
        ロック isLock
        デフォルト isDefault
    }

    class Topic {
        表示順 displayNo
        質問 question
        説明 description
        必須か isRequire
    }

    class Meeting {
        <<集約ルート Meeting>>
        実施日 implementedAt
        ステータス status
        テンプレートID templateID
        ペアID pairingID
        作成者ID createdByUserID
    }

    class MeetingSharer {
        ユーザID userID
    }

    class MeetingStatus {
        <<値オブジェクト MeetingStatus>>
        pending
        draft
        done
    }

    class Answer {
        本文 content
        回答者ID userID
    }

    class AnswerComment {
        本文 content
    }

    class MeetingComment {
        本文 content
        限定公開 isLimited
    }

    class SystemSettings {
        <<集約ルート SystemSettings>>
        定期実施週 meetingWeek
        定期実施曜日 meetingWeekday
        デフォルトテンプレートID defaultTemplateID
        ログ出力先 logOutputPath
        ログPrefix logFilePrefix
        通知開始週 notifyStartWeek
        通知間隔日数 notifyIntervalDays
        通知時刻 notifyTime
    }

    class LineWorksMessageSetting {
        種別 kind
        タイトル title
        本文 content
    }

    class LineWorksMessageKind {
        <<値オブジェクト LineWorksMessageKind>>
        未提出
        提出
        未実施
        提出取消
        面談作成
        面談日設定
        面談日初期化
    }

    User "1" --> "1" Authority : 持つ
    User "1" --> "1" SystemRole : 持つ
    LDAPUser ..> User : ログイン時同期
    Department "1" --> "*" Team : 含む
    Team "1" --> "*" TeamMember : 含む
    User "1" --> "*" TeamMember : メンバー
    Department "1" --> "*" DepartmentMember : 含む
    User "1" --> "*" DepartmentMember : メンバー
    Role "1" --> "*" DepartmentMember : 役職
    Department "1" --> "*" DepartmentHierarchy : 親子

    User "1" --> "*" Pairing : mentor
    User "1" --> "*" Pairing : mentee
    Pairing "1" --> "*" PairingSharer : 共有
    User "1" --> "*" PairingSharer : 共有先

    User "1" --> "*" Template : 作成
    Template "1" --> "1..*" Topic : 含む
    SystemSettings "0..1" --> "0..1" Template : default

    Pairing "1" --> "*" Meeting : 実施
    Template "1" --> "*" Meeting : 形式
    Meeting "1" --> "1" MeetingStatus : 持つ
    Meeting "1" --> "*" MeetingSharer : 共有
    User "1" --> "*" MeetingSharer : 共有先
    Meeting "1" --> "*" Answer : 含む
    Topic "1" --> "*" Answer : 対応
    User "1" --> "*" Answer : メンティ回答
    Answer "1" --> "0..1" AnswerComment : コメント
    Meeting "1" --> "*" MeetingComment : コメント
    User "1" --> "*" AnswerComment : 投稿
    User "1" --> "*" MeetingComment : 投稿

    LineWorksMessageSetting "1" --> "1" LineWorksMessageKind : 種別
    User ..> LineWorksMessageKind : 通知ON時に送信
```

%% --- ルール / 制約（ドメイン知識） ---
%%
%% User
%% - authority=owner は Basic ログインに制限する運用。password は nullable（LDAP ユーザは NULL 可）
%% - system_role: none / system_admin（管理・ログ）/ analyst（進捗）。authority と独立
%% - 部署所属・役職は User 直下ではなく department_members（role_id 含む）
%% - notifyFlags: 種類別 LINE WORKS 通知の受信可否（未提出・未実施リマインド、提出、提出取消、面談作成、面談日設定・初期化）
%% - ImageBase64 は永続化しない
%%
%% 閲覧スコープ（meetings.status=done 以外は権限者以外非表示）
%% - メンティ: 自分が mentee のミーティング
%% - メンター: pairings.mentor_id
%% - department_members.is_head または is_manager: 自部署と子孫部署のメンバー、および所属チームのメンティ面談
%% - team_members.is_reader: そのチームのメンティ面談
%% - pairing_sharers / meeting_sharers: 共有先ユーザ
%% - authority=owner: 全件
%% - 進捗画面: system_role が analyst または system_admin
%%
%% Pairing
%% - mentor–mentee（1on1）。is_temporary は一時ペア。sharers で閲覧共有
%%
%% Meeting 集約
%% - status: pending → draft → done。提出時は submitted を経由せず done
%% - Answer.user_id はメンティ（pairings.mentee_id）
%%
%% Template 集約
%% - topics は 1 件以上必須。is_default は同時に true は 1 件
%%
%% SystemSettings / LineWorksMessageSetting
%% - SystemSettings は単一行想定。定期ミーティング自動作成（cron）と通知スケジュール
%% - LineWorksMessageSetting は種別ごとの通知文テンプレート（管理画面で編集）
%%
%% 永続化しない / 設計外
%% - histories, read_commentables, user_relationships, user_reference_* は持たない
%% - セッションはインフラ層
%%
%% 集約と Repository（実装の目安）
%% - User: UserRepository
%% - Department / Team / DepartmentHierarchy / DepartmentMember / Role: 各 Repository
%% - Pairing + PairingSharer: PairingRepository
%% - Template + Topic: TemplateRepository, TopicRepository
%% - Meeting + Answer + AnswerComment + MeetingComment + MeetingSharer: 各 Repository
%% - SystemSettings: SystemSettingsRepository
%% - LineWorksMessageSetting: LineWorksMessageSettingRepository