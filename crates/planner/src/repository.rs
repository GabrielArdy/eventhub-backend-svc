//! Service plan database repository.

use crate::model::{
    CreateServiceItem, CreateServicePlan, ServiceItem, ServiceItemType, ServicePlan,
    ServicePlanSummary,
};
use chrono::Utc;
use rusqlite::{params, Connection};
use uuid::Uuid;
use worship_db::error::{DbError, DbResult};

/// Repository for service plan operations.
pub struct PlannerRepository<'a> {
    conn: &'a Connection,
}

impl<'a> PlannerRepository<'a> {
    pub fn new(conn: &'a Connection) -> Self {
        Self { conn }
    }

    /// Create a new service plan.
    pub fn create_plan(&self, create: &CreateServicePlan) -> DbResult<Uuid> {
        let id = Uuid::new_v4();
        let now = Utc::now().to_rfc3339();
        self.conn
            .execute(
                "INSERT INTO service_plans (id, name, description, service_date, created_at, updated_at) VALUES (?1, ?2, ?3, ?4, ?5, ?5)",
                params![id.to_string(), create.name, create.description, create.service_date, now],
            )
            .map_err(DbError::Sqlite)?;
        Ok(id)
    }

    /// Get a service plan with all its items.
    pub fn get_plan(&self, id: &Uuid) -> DbResult<ServicePlan> {
        let row = self
            .conn
            .query_row(
                "SELECT id, name, description, service_date, created_at, updated_at FROM service_plans WHERE id = ?1",
                params![id.to_string()],
                |row| {
                    Ok(PlanRow {
                        id: row.get(0)?,
                        name: row.get(1)?,
                        description: row.get(2)?,
                        service_date: row.get(3)?,
                        created_at: row.get(4)?,
                        updated_at: row.get(5)?,
                    })
                },
            )
            .map_err(|e| match e {
                rusqlite::Error::QueryReturnedNoRows => {
                    DbError::NotFound("Service plan not found".to_string())
                }
                other => DbError::Sqlite(other),
            })?;

        let plan_id = Uuid::parse_str(&row.id).map_err(|e| DbError::Migration(e.to_string()))?;
        let items = self.get_items(&plan_id)?;

        Ok(ServicePlan {
            id: plan_id,
            name: row.name,
            description: row.description,
            service_date: row.service_date,
            items,
            created_at: row.created_at.parse().unwrap_or_else(|_| Utc::now()),
            updated_at: row.updated_at.parse().unwrap_or_else(|_| Utc::now()),
        })
    }

    /// Update a service plan's metadata.
    pub fn update_plan(
        &self,
        id: &Uuid,
        name: &str,
        description: &str,
        service_date: Option<&str>,
    ) -> DbResult<()> {
        let now = Utc::now().to_rfc3339();
        let affected = self
            .conn
            .execute(
                "UPDATE service_plans SET name = ?1, description = ?2, service_date = ?3, updated_at = ?4 WHERE id = ?5",
                params![name, description, service_date, now, id.to_string()],
            )
            .map_err(DbError::Sqlite)?;
        if affected == 0 {
            return Err(DbError::NotFound("Service plan not found".to_string()));
        }
        Ok(())
    }

    /// Delete a service plan and all its items (cascade).
    pub fn delete_plan(&self, id: &Uuid) -> DbResult<()> {
        let affected = self
            .conn
            .execute(
                "DELETE FROM service_plans WHERE id = ?1",
                params![id.to_string()],
            )
            .map_err(DbError::Sqlite)?;
        if affected == 0 {
            return Err(DbError::NotFound("Service plan not found".to_string()));
        }
        Ok(())
    }

    /// List all service plans.
    pub fn list_plans(&self) -> DbResult<Vec<ServicePlanSummary>> {
        let mut stmt = self
            .conn
            .prepare(
                "SELECT p.id, p.name, p.service_date, p.updated_at, (SELECT COUNT(*) FROM service_items WHERE plan_id = p.id) AS item_count FROM service_plans p ORDER BY p.updated_at DESC",
            )
            .map_err(DbError::Sqlite)?;
        let rows = stmt
            .query_map([], |row| {
                Ok(PlanSummaryRow {
                    id: row.get(0)?,
                    name: row.get(1)?,
                    service_date: row.get(2)?,
                    updated_at: row.get(3)?,
                    item_count: row.get::<_, i64>(4)? as usize,
                })
            })
            .map_err(DbError::Sqlite)?;
        let mut results = Vec::new();
        for r in rows {
            let r = r.map_err(DbError::Sqlite)?;
            results.push(ServicePlanSummary {
                id: Uuid::parse_str(&r.id).map_err(|e| DbError::Migration(e.to_string()))?,
                name: r.name,
                service_date: r.service_date,
                item_count: r.item_count,
                updated_at: r.updated_at.parse().unwrap_or_else(|_| Utc::now()),
            });
        }
        Ok(results)
    }

    /// Add an item to a service plan at the end.
    pub fn add_item(&self, plan_id: &Uuid, create: &CreateServiceItem) -> DbResult<Uuid> {
        let max_order: i32 = self
            .conn
            .query_row(
                "SELECT COALESCE(MAX(sort_order), -1) FROM service_items WHERE plan_id = ?1",
                params![plan_id.to_string()],
                |row| row.get(0),
            )
            .map_err(DbError::Sqlite)?;

        let id = Uuid::new_v4();
        let now = Utc::now().to_rfc3339();
        self.conn
            .execute(
                "INSERT INTO service_items (id, plan_id, item_type, item_id, title, notes, sort_order, created_at) VALUES (?1, ?2, ?3, ?4, ?5, ?6, ?7, ?8)",
                params![
                    id.to_string(),
                    plan_id.to_string(),
                    create.item_type.to_string(),
                    create.item_id,
                    create.title,
                    create.notes,
                    max_order + 1,
                    now,
                ],
            )
            .map_err(DbError::Sqlite)?;

        self.touch_plan(plan_id)?;
        Ok(id)
    }

    /// Remove an item from a service plan.
    pub fn remove_item(&self, item_id: &Uuid) -> DbResult<()> {
        let plan_id_str: String = self
            .conn
            .query_row(
                "SELECT plan_id FROM service_items WHERE id = ?1",
                params![item_id.to_string()],
                |row| row.get(0),
            )
            .map_err(|e| match e {
                rusqlite::Error::QueryReturnedNoRows => {
                    DbError::NotFound("Service item not found".to_string())
                }
                other => DbError::Sqlite(other),
            })?;

        self.conn
            .execute(
                "DELETE FROM service_items WHERE id = ?1",
                params![item_id.to_string()],
            )
            .map_err(DbError::Sqlite)?;

        let plan_id =
            Uuid::parse_str(&plan_id_str).map_err(|e| DbError::Migration(e.to_string()))?;
        self.touch_plan(&plan_id)?;
        Ok(())
    }

    /// Move an item to a new sort position.
    pub fn move_item(&self, item_id: &Uuid, new_position: i32) -> DbResult<()> {
        let (plan_id_str, old_position): (String, i32) = self
            .conn
            .query_row(
                "SELECT plan_id, sort_order FROM service_items WHERE id = ?1",
                params![item_id.to_string()],
                |row| Ok((row.get(0)?, row.get(1)?)),
            )
            .map_err(|e| match e {
                rusqlite::Error::QueryReturnedNoRows => {
                    DbError::NotFound("Service item not found".to_string())
                }
                other => DbError::Sqlite(other),
            })?;

        if old_position == new_position {
            return Ok(());
        }

        if new_position < old_position {
            self.conn
                .execute(
                    "UPDATE service_items SET sort_order = sort_order + 1 WHERE plan_id = ?1 AND sort_order >= ?2 AND sort_order < ?3",
                    params![plan_id_str, new_position, old_position],
                )
                .map_err(DbError::Sqlite)?;
        } else {
            self.conn
                .execute(
                    "UPDATE service_items SET sort_order = sort_order - 1 WHERE plan_id = ?1 AND sort_order > ?2 AND sort_order <= ?3",
                    params![plan_id_str, old_position, new_position],
                )
                .map_err(DbError::Sqlite)?;
        }

        self.conn
            .execute(
                "UPDATE service_items SET sort_order = ?1 WHERE id = ?2",
                params![new_position, item_id.to_string()],
            )
            .map_err(DbError::Sqlite)?;

        let plan_id =
            Uuid::parse_str(&plan_id_str).map_err(|e| DbError::Migration(e.to_string()))?;
        self.touch_plan(&plan_id)?;
        Ok(())
    }

    /// Update an item's notes.
    pub fn update_item_notes(&self, item_id: &Uuid, notes: &str) -> DbResult<()> {
        let affected = self
            .conn
            .execute(
                "UPDATE service_items SET notes = ?1 WHERE id = ?2",
                params![notes, item_id.to_string()],
            )
            .map_err(DbError::Sqlite)?;
        if affected == 0 {
            return Err(DbError::NotFound("Service item not found".to_string()));
        }
        Ok(())
    }

    fn get_items(&self, plan_id: &Uuid) -> DbResult<Vec<ServiceItem>> {
        let mut stmt = self
            .conn
            .prepare(
                "SELECT id, plan_id, item_type, item_id, title, notes, sort_order FROM service_items WHERE plan_id = ?1 ORDER BY sort_order ASC",
            )
            .map_err(DbError::Sqlite)?;
        let rows = stmt
            .query_map(params![plan_id.to_string()], |row| {
                Ok(ItemRow {
                    id: row.get(0)?,
                    plan_id: row.get(1)?,
                    item_type: row.get(2)?,
                    item_id: row.get(3)?,
                    title: row.get(4)?,
                    notes: row.get(5)?,
                    sort_order: row.get(6)?,
                })
            })
            .map_err(DbError::Sqlite)?;
        let mut results = Vec::new();
        for r in rows {
            let r = r.map_err(DbError::Sqlite)?;
            results.push(r.into_item()?);
        }
        Ok(results)
    }

    fn touch_plan(&self, plan_id: &Uuid) -> DbResult<()> {
        let now = Utc::now().to_rfc3339();
        self.conn
            .execute(
                "UPDATE service_plans SET updated_at = ?1 WHERE id = ?2",
                params![now, plan_id.to_string()],
            )
            .map_err(DbError::Sqlite)?;
        Ok(())
    }
}

struct PlanRow {
    id: String,
    name: String,
    description: String,
    service_date: Option<String>,
    created_at: String,
    updated_at: String,
}

struct PlanSummaryRow {
    id: String,
    name: String,
    service_date: Option<String>,
    updated_at: String,
    item_count: usize,
}

struct ItemRow {
    id: String,
    plan_id: String,
    item_type: String,
    item_id: Option<String>,
    title: String,
    notes: String,
    sort_order: i32,
}

impl ItemRow {
    fn into_item(self) -> DbResult<ServiceItem> {
        Ok(ServiceItem {
            id: Uuid::parse_str(&self.id).map_err(|e| DbError::Migration(e.to_string()))?,
            plan_id: Uuid::parse_str(&self.plan_id)
                .map_err(|e| DbError::Migration(e.to_string()))?,
            item_type: self
                .item_type
                .parse::<ServiceItemType>()
                .map_err(DbError::Migration)?,
            item_id: self.item_id,
            title: self.title,
            notes: self.notes,
            sort_order: self.sort_order,
        })
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use worship_db::Database;

    fn setup_db() -> Database {
        Database::open_in_memory().expect("Failed to open in-memory database")
    }

    fn create_test_plan(repo: &PlannerRepository) -> Uuid {
        repo.create_plan(&CreateServicePlan {
            name: "Sunday Morning Service".to_string(),
            description: "Regular Sunday worship".to_string(),
            service_date: Some("2024-12-01".to_string()),
        })
        .unwrap()
    }

    #[test]
    fn test_create_and_get_plan() {
        let db = setup_db();
        let conn = db.conn().unwrap();
        let repo = PlannerRepository::new(&conn);
        let id = create_test_plan(&repo);
        let plan = repo.get_plan(&id).unwrap();
        assert_eq!(plan.name, "Sunday Morning Service");
        assert_eq!(plan.items.len(), 0);
    }

    #[test]
    fn test_update_plan() {
        let db = setup_db();
        let conn = db.conn().unwrap();
        let repo = PlannerRepository::new(&conn);
        let id = create_test_plan(&repo);
        repo.update_plan(&id, "Evening Service", "Changed", Some("2024-12-02"))
            .unwrap();
        let plan = repo.get_plan(&id).unwrap();
        assert_eq!(plan.name, "Evening Service");
        assert_eq!(plan.service_date, Some("2024-12-02".to_string()));
    }

    #[test]
    fn test_delete_plan() {
        let db = setup_db();
        let conn = db.conn().unwrap();
        let repo = PlannerRepository::new(&conn);
        let id = create_test_plan(&repo);
        repo.delete_plan(&id).unwrap();
        assert!(repo.get_plan(&id).is_err());
    }

    #[test]
    fn test_delete_nonexistent_plan() {
        let db = setup_db();
        let conn = db.conn().unwrap();
        let repo = PlannerRepository::new(&conn);
        assert!(repo.delete_plan(&Uuid::new_v4()).is_err());
    }

    #[test]
    fn test_list_plans() {
        let db = setup_db();
        let conn = db.conn().unwrap();
        let repo = PlannerRepository::new(&conn);
        create_test_plan(&repo);
        let plans = repo.list_plans().unwrap();
        assert_eq!(plans.len(), 1);
        assert_eq!(plans[0].name, "Sunday Morning Service");
    }

    #[test]
    fn test_add_items() {
        let db = setup_db();
        let conn = db.conn().unwrap();
        let repo = PlannerRepository::new(&conn);
        let plan_id = create_test_plan(&repo);

        repo.add_item(
            &plan_id,
            &CreateServiceItem {
                item_type: ServiceItemType::Song,
                item_id: Some("song-uuid-1".to_string()),
                title: "Amazing Grace".to_string(),
                notes: "".to_string(),
            },
        )
        .unwrap();

        repo.add_item(
            &plan_id,
            &CreateServiceItem {
                item_type: ServiceItemType::Scripture,
                item_id: None,
                title: "John 3:16".to_string(),
                notes: "Read aloud".to_string(),
            },
        )
        .unwrap();

        let plan = repo.get_plan(&plan_id).unwrap();
        assert_eq!(plan.items.len(), 2);
        assert_eq!(plan.items[0].title, "Amazing Grace");
        assert_eq!(plan.items[0].sort_order, 0);
        assert_eq!(plan.items[1].title, "John 3:16");
        assert_eq!(plan.items[1].sort_order, 1);
    }

    #[test]
    fn test_remove_item() {
        let db = setup_db();
        let conn = db.conn().unwrap();
        let repo = PlannerRepository::new(&conn);
        let plan_id = create_test_plan(&repo);

        let item_id = repo
            .add_item(
                &plan_id,
                &CreateServiceItem {
                    item_type: ServiceItemType::Song,
                    item_id: None,
                    title: "Song to remove".to_string(),
                    notes: "".to_string(),
                },
            )
            .unwrap();

        repo.remove_item(&item_id).unwrap();
        let plan = repo.get_plan(&plan_id).unwrap();
        assert_eq!(plan.items.len(), 0);
    }

    #[test]
    fn test_move_item() {
        let db = setup_db();
        let conn = db.conn().unwrap();
        let repo = PlannerRepository::new(&conn);
        let plan_id = create_test_plan(&repo);

        let id1 = repo
            .add_item(
                &plan_id,
                &CreateServiceItem {
                    item_type: ServiceItemType::Song,
                    item_id: None,
                    title: "First".to_string(),
                    notes: "".to_string(),
                },
            )
            .unwrap();

        repo.add_item(
            &plan_id,
            &CreateServiceItem {
                item_type: ServiceItemType::Song,
                item_id: None,
                title: "Second".to_string(),
                notes: "".to_string(),
            },
        )
        .unwrap();

        repo.add_item(
            &plan_id,
            &CreateServiceItem {
                item_type: ServiceItemType::Song,
                item_id: None,
                title: "Third".to_string(),
                notes: "".to_string(),
            },
        )
        .unwrap();

        // Move first item to position 2 (last)
        repo.move_item(&id1, 2).unwrap();
        let plan = repo.get_plan(&plan_id).unwrap();
        assert_eq!(plan.items[0].title, "Second");
        assert_eq!(plan.items[1].title, "Third");
        assert_eq!(plan.items[2].title, "First");
    }

    #[test]
    fn test_update_item_notes() {
        let db = setup_db();
        let conn = db.conn().unwrap();
        let repo = PlannerRepository::new(&conn);
        let plan_id = create_test_plan(&repo);

        let item_id = repo
            .add_item(
                &plan_id,
                &CreateServiceItem {
                    item_type: ServiceItemType::Header,
                    item_id: None,
                    title: "Welcome".to_string(),
                    notes: "".to_string(),
                },
            )
            .unwrap();

        repo.update_item_notes(&item_id, "Remind about potluck")
            .unwrap();
        let plan = repo.get_plan(&plan_id).unwrap();
        assert_eq!(plan.items[0].notes, "Remind about potluck");
    }

    #[test]
    fn test_cascade_delete() {
        let db = setup_db();
        let conn = db.conn().unwrap();
        let repo = PlannerRepository::new(&conn);
        let plan_id = create_test_plan(&repo);

        repo.add_item(
            &plan_id,
            &CreateServiceItem {
                item_type: ServiceItemType::Song,
                item_id: None,
                title: "Song".to_string(),
                notes: "".to_string(),
            },
        )
        .unwrap();

        repo.delete_plan(&plan_id).unwrap();

        let count: i64 = conn
            .query_row(
                "SELECT COUNT(*) FROM service_items WHERE plan_id = ?1",
                params![plan_id.to_string()],
                |row| row.get(0),
            )
            .unwrap();
        assert_eq!(count, 0);
    }

    #[test]
    fn test_plan_summary_item_count() {
        let db = setup_db();
        let conn = db.conn().unwrap();
        let repo = PlannerRepository::new(&conn);
        let plan_id = create_test_plan(&repo);

        repo.add_item(
            &plan_id,
            &CreateServiceItem {
                item_type: ServiceItemType::Song,
                item_id: None,
                title: "A".to_string(),
                notes: "".to_string(),
            },
        )
        .unwrap();
        repo.add_item(
            &plan_id,
            &CreateServiceItem {
                item_type: ServiceItemType::Scripture,
                item_id: None,
                title: "B".to_string(),
                notes: "".to_string(),
            },
        )
        .unwrap();

        let plans = repo.list_plans().unwrap();
        assert_eq!(plans[0].item_count, 2);
    }
}
