//! Service plan domain types.

use chrono::{DateTime, Utc};
use serde::{Deserialize, Serialize};
use uuid::Uuid;

/// A service plan (playlist for a worship service).
#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct ServicePlan {
    pub id: Uuid,
    pub name: String,
    pub description: String,
    pub service_date: Option<String>,
    pub items: Vec<ServiceItem>,
    pub created_at: DateTime<Utc>,
    pub updated_at: DateTime<Utc>,
}

/// Summary for listing service plans.
#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct ServicePlanSummary {
    pub id: Uuid,
    pub name: String,
    pub service_date: Option<String>,
    pub item_count: usize,
    pub updated_at: DateTime<Utc>,
}

/// An item in a service plan.
#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct ServiceItem {
    pub id: Uuid,
    pub plan_id: Uuid,
    pub item_type: ServiceItemType,
    pub item_id: Option<String>,
    pub title: String,
    pub notes: String,
    pub sort_order: i32,
}

/// The type of a service item.
#[derive(Debug, Clone, PartialEq, Eq, Serialize, Deserialize)]
#[serde(rename_all = "snake_case")]
pub enum ServiceItemType {
    Song,
    Scripture,
    Presentation,
    Media,
    Header,
    Timer,
}

impl std::fmt::Display for ServiceItemType {
    fn fmt(&self, f: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
        match self {
            Self::Song => f.write_str("song"),
            Self::Scripture => f.write_str("scripture"),
            Self::Presentation => f.write_str("presentation"),
            Self::Media => f.write_str("media"),
            Self::Header => f.write_str("header"),
            Self::Timer => f.write_str("timer"),
        }
    }
}

impl std::str::FromStr for ServiceItemType {
    type Err = String;

    fn from_str(s: &str) -> Result<Self, Self::Err> {
        match s.to_lowercase().as_str() {
            "song" => Ok(Self::Song),
            "scripture" => Ok(Self::Scripture),
            "presentation" => Ok(Self::Presentation),
            "media" => Ok(Self::Media),
            "header" => Ok(Self::Header),
            "timer" => Ok(Self::Timer),
            _ => Err(format!("Unknown service item type: {s}")),
        }
    }
}

/// Input for creating a new service plan.
#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct CreateServicePlan {
    pub name: String,
    pub description: String,
    pub service_date: Option<String>,
}

/// Input for adding an item to a service plan.
#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct CreateServiceItem {
    pub item_type: ServiceItemType,
    pub item_id: Option<String>,
    pub title: String,
    pub notes: String,
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn test_item_type_display() {
        assert_eq!(ServiceItemType::Song.to_string(), "song");
        assert_eq!(ServiceItemType::Scripture.to_string(), "scripture");
        assert_eq!(ServiceItemType::Header.to_string(), "header");
    }

    #[test]
    fn test_item_type_from_str() {
        assert_eq!(
            "song".parse::<ServiceItemType>().unwrap(),
            ServiceItemType::Song
        );
        assert_eq!(
            "SCRIPTURE".parse::<ServiceItemType>().unwrap(),
            ServiceItemType::Scripture
        );
        assert!("unknown".parse::<ServiceItemType>().is_err());
    }

    #[test]
    fn test_item_type_serde() {
        let item_type = ServiceItemType::Song;
        let json = serde_json::to_string(&item_type).unwrap();
        assert_eq!(json, "\"song\"");
        let deserialized: ServiceItemType = serde_json::from_str(&json).unwrap();
        assert_eq!(deserialized, ServiceItemType::Song);
    }
}
