export interface ModelGroup {
  group: string;
  models: string[];
  freeCount: number;
}

export function isFreeModel(modelId: string): boolean {
  return modelId.trim().toLowerCase().endsWith(':free');
}

export function getModelGroup(modelId: string): string {
  const idx = modelId.indexOf('/');
  if (idx > 0) {
    return modelId.slice(0, idx).toLowerCase();
  }
  return 'other';
}

export function groupModels(models: string[]): ModelGroup[] {
  const map = new Map<string, { models: string[]; freeCount: number }>();

  for (const m of models) {
    const g = getModelGroup(m);
    let bucket = map.get(g);
    if (!bucket) {
      bucket = { models: [], freeCount: 0 };
      map.set(g, bucket);
    }
    bucket.models.push(m);
    if (isFreeModel(m)) {
      bucket.freeCount++;
    }
  }

  return Array.from(map.entries())
    .sort(([a], [b]) => {
      if (a === 'other') return 1;
      if (b === 'other') return -1;
      return a.localeCompare(b);
    })
    .map(([group, data]) => ({
      group,
      models: data.models,
      freeCount: data.freeCount,
    }));
}
