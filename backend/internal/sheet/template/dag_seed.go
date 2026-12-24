package template

import (
	"strings"

	"legnaris/backend/shared/maputils"
)

func (d *DAG) withSeedsLocked(data map[string]any) map[string]any {
	filled := maputils.DeepCopy(data)
	for _, node := range d.nodes {
		if !node.hasSeed {
			continue
		}
		if _, ok := maputils.Get(filled, node.Path); ok {
			continue
		}
		_ = maputils.Set(filled, node.Path, node.seed)
	}
	for listPath, list := range d.lists {
		raw, ok := maputils.Get(filled, strings.Split(listPath, "."))
		if !ok {
			continue
		}
		records, isMap := raw.(map[string]any)
		if !isMap {
			continue
		}
		for _, rawRecord := range records {
			record, isRecord := rawRecord.(map[string]any)
			if !isRecord {
				continue
			}
			for field, shape := range list.Shape {
				if !shape.IsLeaf() || shape.Schema == nil || shape.Schema.Formula != "" {
					continue
				}
				if _, present := record[field]; !present {
					record[field] = shape.Schema.SeedValue()
				}
			}
		}
	}
	return filled
}
