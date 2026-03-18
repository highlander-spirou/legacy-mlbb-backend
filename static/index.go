package static

import (
	_ "embed"
	"encoding/json"
	"sync"

	"github.com/rs/zerolog/log"
)

//go:embed important_items.json
var rawJSON []byte

type payload struct {
	IDs []int64 `json:"ids"`
}

var (
	once    sync.Once
	itemSet map[int64]struct{}
)

func LoadImportantItems() map[int64]struct{} {
	once.Do(
		func() {
			var p payload
			if err := json.Unmarshal(rawJSON, &p); err != nil {
				log.Fatal().Err(err).Msg("failed to load static payload")
				return
			}

			criticalSet := make(map[int64]struct{}, len(p.IDs))
			for _, id := range p.IDs {
				criticalSet[id] = struct{}{}
			}
			itemSet = criticalSet
		},
	)

	return itemSet
}

var (
	FixedKeys = []string{"gold", "roam", "mid", "jgl", "exp"}
)
