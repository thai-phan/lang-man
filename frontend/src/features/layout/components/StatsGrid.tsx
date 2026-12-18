import type { Stats } from '../../idioms/types';

interface StatsGridProps {
  stats: Stats;
}

export function StatsGrid({ stats }: StatsGridProps) {
  return (
    <section className="component-box" aria-label="Learning statistics" style={{ marginBottom: 24 }}>
      <span className="component-tag component-corner-tag">StatsGrid</span>
      <div className="stats-grid">
        <div className="stat-card">
          <div className="stat-label">Total Idioms</div>
          <div className="stat-value">{stats.total_idioms}</div>
          <div className="stat-sub">{stats.new_count} new</div>
        </div>
        <div className="stat-card">
          <div className="stat-label">Mastered</div>
          <div className="stat-value mastered">{stats.mastered_count}</div>
          <div className="stat-sub">{stats.learning_count} learning</div>
        </div>
        <div className="stat-card">
          <div className="stat-label">Due Today</div>
          <div className="stat-value due">{stats.due_count}</div>
          <div className="stat-sub">{stats.favorite_count} favorites</div>
        </div>
        <div className="stat-card">
          <div className="stat-label">Accuracy</div>
          <div className="stat-value">{stats.accuracy_rate}%</div>
          <div className="stat-sub">{stats.total_reviews} total reviews</div>
        </div>
      </div>
    </section>
  );
}
