import { useState, useEffect, useCallback } from "react";
import { invoke } from "@tauri-apps/api/core";

interface ServicePlanSummary {
  id: string;
  name: string;
  service_date: string | null;
  item_count: number;
  updated_at: string;
}

interface ServiceItemData {
  id: string;
  plan_id: string;
  item_type: string;
  item_id: string | null;
  title: string;
  notes: string;
  sort_order: number;
}

interface ServicePlanData {
  id: string;
  name: string;
  description: string;
  service_date: string | null;
  items: ServiceItemData[];
  created_at: string;
  updated_at: string;
}

interface ServicePlanProps {
  activePlanId: string | null;
  onSelectPlan: (id: string) => void;
  onAddItem?: (planId: string, title: string, itemType: string, itemId?: string) => void;
  refreshTrigger: number;
}

export default function ServicePlan({
  activePlanId,
  onSelectPlan,
  refreshTrigger,
}: ServicePlanProps) {
  const [plans, setPlans] = useState<ServicePlanSummary[]>([]);
  const [activePlan, setActivePlan] = useState<ServicePlanData | null>(null);
  const [showNewPlan, setShowNewPlan] = useState(false);
  const [newPlanName, setNewPlanName] = useState("");
  const [newPlanDate, setNewPlanDate] = useState("");

  const loadPlans = useCallback(async () => {
    try {
      const result = await invoke<ServicePlanSummary[]>("list_service_plans");
      setPlans(result);
    } catch (err) {
      console.error("Failed to load plans:", err);
    }
  }, []);

  const loadActivePlan = useCallback(async () => {
    if (!activePlanId) {
      setActivePlan(null);
      return;
    }
    try {
      const result = await invoke<ServicePlanData>("get_service_plan", { id: activePlanId });
      setActivePlan(result);
    } catch (err) {
      console.error("Failed to load plan:", err);
    }
  }, [activePlanId]);

  useEffect(() => {
    loadPlans();
  }, [loadPlans, refreshTrigger]);

  useEffect(() => {
    loadActivePlan();
  }, [loadActivePlan, refreshTrigger]);

  async function handleCreatePlan() {
    if (!newPlanName.trim()) return;
    try {
      const id = await invoke<string>("create_service_plan", {
        plan: {
          name: newPlanName.trim(),
          description: "",
          service_date: newPlanDate || null,
        },
      });
      setNewPlanName("");
      setNewPlanDate("");
      setShowNewPlan(false);
      await loadPlans();
      onSelectPlan(id);
    } catch (err) {
      console.error("Failed to create plan:", err);
    }
  }

  async function handleDeletePlan() {
    if (!activePlanId) return;
    try {
      await invoke("delete_service_plan", { id: activePlanId });
      onSelectPlan("");
      await loadPlans();
    } catch (err) {
      console.error("Failed to delete plan:", err);
    }
  }

  async function handleRemoveItem(itemId: string) {
    try {
      await invoke("remove_service_item", { itemId });
      await loadActivePlan();
      await loadPlans();
    } catch (err) {
      console.error("Failed to remove item:", err);
    }
  }

  async function handleMoveItem(itemId: string, newPosition: number) {
    try {
      await invoke("move_service_item", { itemId, newPosition });
      await loadActivePlan();
    } catch (err) {
      console.error("Failed to move item:", err);
    }
  }

  if (showNewPlan) {
    return (
      <div className="service-plan">
        <div className="service-plan-header">
          <h2>New Service Plan</h2>
        </div>
        <div className="service-plan-form">
          <input
            type="text"
            placeholder="Plan name"
            value={newPlanName}
            onChange={(e) => setNewPlanName(e.target.value)}
            onKeyDown={(e) => e.key === "Enter" && handleCreatePlan()}
            autoFocus
          />
          <input
            type="date"
            value={newPlanDate}
            onChange={(e) => setNewPlanDate(e.target.value)}
          />
          <div className="service-plan-form-actions">
            <button className="btn-primary" onClick={handleCreatePlan}>
              Create
            </button>
            <button className="btn-secondary" onClick={() => setShowNewPlan(false)}>
              Cancel
            </button>
          </div>
        </div>
      </div>
    );
  }

  if (activePlan) {
    return (
      <div className="service-plan">
        <div className="service-plan-header">
          <h2>{activePlan.name}</h2>
          <div className="service-plan-actions">
            <button
              className="btn-icon"
              onClick={() => onSelectPlan("")}
              title="Back to plans"
            >
              &larr;
            </button>
            <button
              className="btn-icon btn-danger"
              onClick={handleDeletePlan}
              title="Delete plan"
            >
              &times;
            </button>
          </div>
        </div>
        {activePlan.service_date && (
          <div className="service-plan-date">{activePlan.service_date}</div>
        )}
        <div className="service-plan-items">
          {activePlan.items.length === 0 ? (
            <div className="service-plan-empty">
              <p>No items in service</p>
              <p className="placeholder-hint">Add songs and scripture from the library</p>
            </div>
          ) : (
            activePlan.items.map((item, index) => (
              <div key={item.id} className="service-item">
                <span className="service-item-number">{index + 1}</span>
                <div className="service-item-info">
                  <div className="service-item-title">{item.title}</div>
                  <div className="service-item-type">{item.item_type}</div>
                </div>
                <div className="service-item-controls">
                  {index > 0 && (
                    <button
                      className="btn-icon-sm"
                      onClick={() => handleMoveItem(item.id, item.sort_order - 1)}
                      title="Move up"
                    >
                      &#9650;
                    </button>
                  )}
                  {index < activePlan.items.length - 1 && (
                    <button
                      className="btn-icon-sm"
                      onClick={() => handleMoveItem(item.id, item.sort_order + 1)}
                      title="Move down"
                    >
                      &#9660;
                    </button>
                  )}
                  <button
                    className="btn-icon-sm btn-danger"
                    onClick={() => handleRemoveItem(item.id)}
                    title="Remove"
                  >
                    &times;
                  </button>
                </div>
              </div>
            ))
          )}
        </div>
      </div>
    );
  }

  return (
    <div className="service-plan">
      <div className="service-plan-header">
        <h2>Service Plans</h2>
        <button className="btn-icon" onClick={() => setShowNewPlan(true)} title="New plan">
          +
        </button>
      </div>
      <div className="service-plan-items">
        {plans.length === 0 ? (
          <div className="service-plan-empty">
            <p>No service plans</p>
            <p className="placeholder-hint">Create a new plan to get started</p>
          </div>
        ) : (
          plans.map((plan) => (
            <div
              key={plan.id}
              className="service-item"
              onClick={() => onSelectPlan(plan.id)}
            >
              <div className="service-item-info">
                <div className="service-item-title">{plan.name}</div>
                <div className="service-item-type">
                  {plan.item_count} items
                  {plan.service_date ? ` · ${plan.service_date}` : ""}
                </div>
              </div>
            </div>
          ))
        )}
      </div>
    </div>
  );
}
