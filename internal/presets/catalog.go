package presets

import (
	"errors"
	"fmt"
	"sort"
)

type Catalog struct {
	byID map[string]Preset
	ids  []string
}

func NewCatalog(presets ...Preset) (*Catalog, error) {
	c := &Catalog{byID: map[string]Preset{}}
	for _, preset := range presets {
		if preset.ID == "" {
			return nil, fmt.Errorf("preset id is required")
		}
		if _, exists := c.byID[preset.ID]; exists {
			return nil, fmt.Errorf("%w: %s", ErrDuplicatePreset, preset.ID)
		}
		c.byID[preset.ID] = preset
		c.ids = append(c.ids, preset.ID)
	}
	sort.Strings(c.ids)
	return c, nil
}

func MustCatalog(presets ...Preset) *Catalog {
	c, err := NewCatalog(presets...)
	if err != nil {
		panic(err)
	}
	return c
}

func DefaultCatalog() *Catalog {
	return MustCatalog(
		InvoiceAuditPreset(),
		SupportTriagePreset(),
		InventoryReorderPreset(),
	)
}

func (c *Catalog) List() []Preset {
	if c == nil {
		return nil
	}
	out := make([]Preset, 0, len(c.ids))
	for _, id := range c.ids {
		out = append(out, c.byID[id])
	}
	return out
}

func (c *Catalog) Summaries() []PresetSummary {
	presets := c.List()
	out := make([]PresetSummary, 0, len(presets))
	for _, preset := range presets {
		out = append(out, preset.ToSummary())
	}
	return out
}

func (c *Catalog) Get(id string) (Preset, error) {
	if c == nil {
		return Preset{}, fmt.Errorf("%w: %s", ErrPresetNotFound, id)
	}
	preset, ok := c.byID[id]
	if !ok {
		return Preset{}, fmt.Errorf("%w: %s", ErrPresetNotFound, id)
	}
	return preset, nil
}

func IsPresetNotFound(err error) bool {
	return errors.Is(err, ErrPresetNotFound)
}
