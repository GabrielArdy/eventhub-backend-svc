//! Cloud sync models: user accounts, sync state, and conflict resolution.

use chrono::{DateTime, Utc};
use serde::{Deserialize, Serialize};
use uuid::Uuid;

/// A user account for cloud sync.
#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct UserAccount {
    pub id: Uuid,
    pub email: String,
    pub display_name: String,
    pub avatar_url: Option<String>,
    pub created_at: DateTime<Utc>,
    pub last_sync: Option<DateTime<Utc>>,
    pub subscription: SubscriptionTier,
}

impl UserAccount {
    pub fn new(email: &str, display_name: &str) -> Self {
        Self {
            id: Uuid::new_v4(),
            email: email.to_string(),
            display_name: display_name.to_string(),
            avatar_url: None,
            created_at: Utc::now(),
            last_sync: None,
            subscription: SubscriptionTier::Free,
        }
    }

    pub fn is_pro(&self) -> bool {
        matches!(
            self.subscription,
            SubscriptionTier::Pro | SubscriptionTier::Team
        )
    }
}

/// Subscription tier for cloud features.
#[derive(Debug, Clone, Copy, PartialEq, Eq, Serialize, Deserialize, Default)]
pub enum SubscriptionTier {
    #[default]
    Free,
    Pro,
    Team,
}

/// What kind of data is being synced.
#[derive(Debug, Clone, Copy, PartialEq, Eq, Hash, Serialize, Deserialize)]
pub enum SyncItemType {
    Song,
    Theme,
    Template,
    ServicePlan,
    BibleHighlight,
    Setting,
}

impl std::fmt::Display for SyncItemType {
    fn fmt(&self, f: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
        match self {
            Self::Song => write!(f, "Song"),
            Self::Theme => write!(f, "Theme"),
            Self::Template => write!(f, "Template"),
            Self::ServicePlan => write!(f, "Service Plan"),
            Self::BibleHighlight => write!(f, "Bible Highlight"),
            Self::Setting => write!(f, "Setting"),
        }
    }
}

/// A record tracking sync state for a single item.
#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct SyncRecord {
    pub item_id: Uuid,
    pub item_type: SyncItemType,
    pub local_version: u64,
    pub remote_version: u64,
    pub last_synced_at: Option<DateTime<Utc>>,
    pub local_modified_at: DateTime<Utc>,
    pub status: SyncStatus,
    pub checksum: String,
}

impl SyncRecord {
    pub fn new(item_id: Uuid, item_type: SyncItemType) -> Self {
        Self {
            item_id,
            item_type,
            local_version: 1,
            remote_version: 0,
            last_synced_at: None,
            local_modified_at: Utc::now(),
            status: SyncStatus::PendingUpload,
            checksum: String::new(),
        }
    }

    pub fn needs_sync(&self) -> bool {
        matches!(
            self.status,
            SyncStatus::PendingUpload | SyncStatus::PendingDownload | SyncStatus::Conflict
        )
    }

    pub fn mark_synced(&mut self) {
        self.remote_version = self.local_version;
        self.last_synced_at = Some(Utc::now());
        self.status = SyncStatus::Synced;
    }

    pub fn mark_modified(&mut self) {
        self.local_version += 1;
        self.local_modified_at = Utc::now();
        self.status = SyncStatus::PendingUpload;
    }
}

/// Current sync status of an item.
#[derive(Debug, Clone, Copy, PartialEq, Eq, Serialize, Deserialize)]
pub enum SyncStatus {
    Synced,
    PendingUpload,
    PendingDownload,
    Conflict,
    Error,
}

/// A conflict between local and remote versions.
#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct SyncConflict {
    pub item_id: Uuid,
    pub item_type: SyncItemType,
    pub local_version: u64,
    pub remote_version: u64,
    pub local_modified_at: DateTime<Utc>,
    pub remote_modified_at: DateTime<Utc>,
    pub local_modified_by: String,
    pub remote_modified_by: String,
}

impl SyncConflict {
    pub fn more_recent_is_remote(&self) -> bool {
        self.remote_modified_at > self.local_modified_at
    }
}

/// How to resolve a sync conflict.
#[derive(Debug, Clone, Copy, PartialEq, Eq, Serialize, Deserialize)]
pub enum ConflictResolution {
    KeepLocal,
    KeepRemote,
    KeepBoth,
    Manual,
}

/// Overall sync session state.
#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct SyncSession {
    pub id: Uuid,
    pub user_id: Uuid,
    pub started_at: DateTime<Utc>,
    pub completed_at: Option<DateTime<Utc>>,
    pub items_uploaded: u32,
    pub items_downloaded: u32,
    pub conflicts: Vec<SyncConflict>,
    pub errors: Vec<String>,
    pub status: SyncSessionStatus,
}

impl SyncSession {
    pub fn new(user_id: Uuid) -> Self {
        Self {
            id: Uuid::new_v4(),
            user_id,
            started_at: Utc::now(),
            completed_at: None,
            items_uploaded: 0,
            items_downloaded: 0,
            conflicts: Vec::new(),
            errors: Vec::new(),
            status: SyncSessionStatus::InProgress,
        }
    }

    pub fn complete(&mut self) {
        self.completed_at = Some(Utc::now());
        self.status = if self.errors.is_empty() && self.conflicts.is_empty() {
            SyncSessionStatus::Completed
        } else if !self.conflicts.is_empty() {
            SyncSessionStatus::CompletedWithConflicts
        } else {
            SyncSessionStatus::CompletedWithErrors
        };
    }

    pub fn total_items(&self) -> u32 {
        self.items_uploaded + self.items_downloaded
    }

    pub fn has_issues(&self) -> bool {
        !self.errors.is_empty() || !self.conflicts.is_empty()
    }
}

/// Status of a sync session.
#[derive(Debug, Clone, Copy, PartialEq, Eq, Serialize, Deserialize)]
pub enum SyncSessionStatus {
    InProgress,
    Completed,
    CompletedWithConflicts,
    CompletedWithErrors,
    Failed,
}

/// Configuration for cloud sync behavior.
#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct SyncConfig {
    pub enabled: bool,
    pub auto_sync: bool,
    pub auto_sync_interval_minutes: u32,
    pub sync_songs: bool,
    pub sync_themes: bool,
    pub sync_templates: bool,
    pub sync_service_plans: bool,
    pub conflict_resolution: ConflictResolution,
    pub server_url: String,
}

impl Default for SyncConfig {
    fn default() -> Self {
        Self {
            enabled: false,
            auto_sync: true,
            auto_sync_interval_minutes: 15,
            sync_songs: true,
            sync_themes: true,
            sync_templates: true,
            sync_service_plans: true,
            conflict_resolution: ConflictResolution::Manual,
            server_url: "https://sync.worshiprs.app".to_string(),
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn test_user_account_creation() {
        let user = UserAccount::new("test@church.org", "John");
        assert_eq!(user.email, "test@church.org");
        assert_eq!(user.display_name, "John");
        assert!(!user.is_pro());
        assert!(user.last_sync.is_none());
    }

    #[test]
    fn test_subscription_tiers() {
        let mut user = UserAccount::new("a@b.com", "A");
        assert!(!user.is_pro());

        user.subscription = SubscriptionTier::Pro;
        assert!(user.is_pro());

        user.subscription = SubscriptionTier::Team;
        assert!(user.is_pro());
    }

    #[test]
    fn test_sync_record_lifecycle() {
        let mut record = SyncRecord::new(Uuid::new_v4(), SyncItemType::Song);
        assert!(record.needs_sync());
        assert_eq!(record.local_version, 1);

        record.mark_synced();
        assert!(!record.needs_sync());
        assert_eq!(record.status, SyncStatus::Synced);
        assert!(record.last_synced_at.is_some());

        record.mark_modified();
        assert!(record.needs_sync());
        assert_eq!(record.local_version, 2);
    }

    #[test]
    fn test_sync_conflict() {
        let now = Utc::now();
        let earlier = now - chrono::Duration::hours(1);
        let conflict = SyncConflict {
            item_id: Uuid::new_v4(),
            item_type: SyncItemType::Song,
            local_version: 3,
            remote_version: 4,
            local_modified_at: earlier,
            remote_modified_at: now,
            local_modified_by: "Device A".to_string(),
            remote_modified_by: "Device B".to_string(),
        };
        assert!(conflict.more_recent_is_remote());
    }

    #[test]
    fn test_sync_session() {
        let mut session = SyncSession::new(Uuid::new_v4());
        assert_eq!(session.status, SyncSessionStatus::InProgress);
        assert_eq!(session.total_items(), 0);

        session.items_uploaded = 5;
        session.items_downloaded = 3;
        assert_eq!(session.total_items(), 8);

        session.complete();
        assert_eq!(session.status, SyncSessionStatus::Completed);
        assert!(session.completed_at.is_some());
        assert!(!session.has_issues());
    }

    #[test]
    fn test_sync_session_with_conflicts() {
        let mut session = SyncSession::new(Uuid::new_v4());
        session.conflicts.push(SyncConflict {
            item_id: Uuid::new_v4(),
            item_type: SyncItemType::Theme,
            local_version: 2,
            remote_version: 3,
            local_modified_at: Utc::now(),
            remote_modified_at: Utc::now(),
            local_modified_by: "A".to_string(),
            remote_modified_by: "B".to_string(),
        });
        session.complete();
        assert_eq!(session.status, SyncSessionStatus::CompletedWithConflicts);
        assert!(session.has_issues());
    }

    #[test]
    fn test_sync_session_with_errors() {
        let mut session = SyncSession::new(Uuid::new_v4());
        session.errors.push("Network timeout".to_string());
        session.complete();
        assert_eq!(session.status, SyncSessionStatus::CompletedWithErrors);
        assert!(session.has_issues());
    }

    #[test]
    fn test_sync_config_default() {
        let config = SyncConfig::default();
        assert!(!config.enabled);
        assert!(config.auto_sync);
        assert_eq!(config.auto_sync_interval_minutes, 15);
        assert!(config.sync_songs);
        assert_eq!(config.conflict_resolution, ConflictResolution::Manual);
    }

    #[test]
    fn test_sync_item_type_display() {
        assert_eq!(SyncItemType::Song.to_string(), "Song");
        assert_eq!(SyncItemType::ServicePlan.to_string(), "Service Plan");
        assert_eq!(SyncItemType::BibleHighlight.to_string(), "Bible Highlight");
    }

    #[test]
    fn test_sync_record_serialize() {
        let record = SyncRecord::new(Uuid::new_v4(), SyncItemType::Theme);
        let json = serde_json::to_string(&record).unwrap();
        let de: SyncRecord = serde_json::from_str(&json).unwrap();
        assert_eq!(de.item_type, SyncItemType::Theme);
        assert_eq!(de.local_version, 1);
    }

    #[test]
    fn test_user_account_serialize() {
        let user = UserAccount::new("test@test.com", "Test User");
        let json = serde_json::to_string(&user).unwrap();
        let de: UserAccount = serde_json::from_str(&json).unwrap();
        assert_eq!(de.email, "test@test.com");
        assert_eq!(de.subscription, SubscriptionTier::Free);
    }
}
