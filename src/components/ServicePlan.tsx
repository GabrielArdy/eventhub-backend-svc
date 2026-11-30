interface ServiceItem {
  id: string;
  title: string;
  itemType: string;
}

interface ServicePlanProps {
  items: ServiceItem[];
  selectedIndex: number;
  onSelectItem: (index: number) => void;
}

export default function ServicePlan({ items, selectedIndex, onSelectItem }: ServicePlanProps) {
  return (
    <div className="service-plan">
      <div className="service-plan-header">
        <h2>Service Plan</h2>
      </div>
      <div className="service-plan-items">
        {items.length === 0 ? (
          <div className="service-plan-empty">
            <p>No items in service</p>
            <p className="placeholder-hint">Add songs and scripture from the library</p>
          </div>
        ) : (
          items.map((item, index) => (
            <div
              key={item.id}
              className={`service-item ${selectedIndex === index ? "selected" : ""}`}
              onClick={() => onSelectItem(index)}
            >
              <span className="service-item-number">{index + 1}</span>
              <div className="service-item-info">
                <div className="service-item-title">{item.title}</div>
                <div className="service-item-type">{item.itemType}</div>
              </div>
            </div>
          ))
        )}
      </div>
    </div>
  );
}
