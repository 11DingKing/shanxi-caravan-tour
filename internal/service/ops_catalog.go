package service

import (
	"context"
	"fmt"
	"github.com/11DingKing/shanxi-caravan-tour/internal/domain"
	"sort"
	"strings"
	"time"
)

type CatalogItem struct {
	ID, Code, Name, Description, Region string
	Tags                                []string
	PriceCents                          int64
	Capacity                            int
	Active                              bool
	CreatedAt, UpdatedAt                time.Time
}
type Catalog struct {
	Items     map[string]CatalogItem
	UpdatedAt time.Time
}

func NewCatalog() *Catalog { return &Catalog{Items: map[string]CatalogItem{}, UpdatedAt: time.Now()} }
func (c *Catalog) Add(x CatalogItem) error {
	if x.ID == "" || x.Code == "" || strings.TrimSpace(x.Name) == "" {
		return domain.ErrInvalidState
	}
	if _, ok := c.Items[x.ID]; ok {
		return domain.ErrConflict
	}
	if x.PriceCents < 0 || x.Capacity < 0 {
		return domain.ErrInvalidState
	}
	if x.CreatedAt.IsZero() {
		x.CreatedAt = time.Now()
	}
	x.UpdatedAt = x.CreatedAt
	x.Active = true
	c.Items[x.ID] = x
	c.UpdatedAt = time.Now()
	return nil
}
func (c *Catalog) Update(id string, fn func(*CatalogItem) error) error {
	x, ok := c.Items[id]
	if !ok {
		return domain.ErrNotFound
	}
	if e := fn(&x); e != nil {
		return e
	}
	x.UpdatedAt = time.Now()
	c.Items[id] = x
	c.UpdatedAt = time.Now()
	return nil
}
func (c *Catalog) Remove(id string) error {
	if _, ok := c.Items[id]; !ok {
		return domain.ErrNotFound
	}
	delete(c.Items, id)
	c.UpdatedAt = time.Now()
	return nil
}
func (c *Catalog) Get(id string) (CatalogItem, error) {
	x, ok := c.Items[id]
	if !ok {
		return CatalogItem{}, domain.ErrNotFound
	}
	x.Tags = append([]string(nil), x.Tags...)
	return x, nil
}
func (c *Catalog) List(region string, activeOnly bool) []CatalogItem {
	out := []CatalogItem{}
	for _, x := range c.Items {
		if region != "" && x.Region != region {
			continue
		}
		if activeOnly && !x.Active {
			continue
		}
		x.Tags = append([]string(nil), x.Tags...)
		out = append(out, x)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}
func (c *Catalog) Search(term string) []CatalogItem {
	term = strings.ToLower(strings.TrimSpace(term))
	out := []CatalogItem{}
	for _, x := range c.Items {
		if strings.Contains(strings.ToLower(x.Name), term) || strings.Contains(strings.ToLower(x.Description), term) || strings.Contains(strings.ToLower(x.Code), term) {
			out = append(out, x)
		}
	}
	return out
}
func (c *Catalog) ByTag(tag string) []CatalogItem {
	out := []CatalogItem{}
	for _, x := range c.Items {
		for _, t := range x.Tags {
			if strings.EqualFold(t, tag) {
				out = append(out, x)
				break
			}
		}
	}
	return out
}
func (c *Catalog) Price(id string, guests int, nights int) int64 {
	x, e := c.Get(id)
	if e != nil || guests < 1 || nights < 1 {
		return 0
	}
	return x.PriceCents * int64(guests*nights)
}
func (c *Catalog) Capacity(id string) int {
	x, e := c.Get(id)
	if e != nil {
		return 0
	}
	return x.Capacity
}
func (c *Catalog) Activate(id string) error {
	return c.Update(id, func(x *CatalogItem) error { x.Active = true; return nil })
}
func (c *Catalog) Deactivate(id string) error {
	return c.Update(id, func(x *CatalogItem) error { x.Active = false; return nil })
}
func (c *Catalog) SetTags(id string, tags []string) error {
	clean := []string{}
	for _, t := range tags {
		t = strings.TrimSpace(t)
		if t != "" {
			clean = append(clean, t)
		}
	}
	return c.Update(id, func(x *CatalogItem) error { x.Tags = clean; return nil })
}
func (c *Catalog) SetPrice(id string, p int64) error {
	if p < 0 {
		return domain.ErrInvalidState
	}
	return c.Update(id, func(x *CatalogItem) error { x.PriceCents = p; return nil })
}
func (c *Catalog) SetCapacity(id string, n int) error {
	if n < 0 {
		return domain.ErrInvalidState
	}
	return c.Update(id, func(x *CatalogItem) error { x.Capacity = n; return nil })
}
func (c *Catalog) Count(region string) int       { return len(c.List(region, false)) }
func (c *Catalog) ActiveCount(region string) int { return len(c.List(region, true)) }
func (c *Catalog) Regions() []string {
	m := map[string]bool{}
	for _, x := range c.Items {
		m[x.Region] = true
	}
	out := []string{}
	for r := range m {
		out = append(out, r)
	}
	sort.Strings(out)
	return out
}
func (c *Catalog) Codes() []string {
	out := []string{}
	for _, x := range c.Items {
		out = append(out, x.Code)
	}
	sort.Strings(out)
	return out
}
func (c *Catalog) Validate() error {
	for _, x := range c.Items {
		if x.ID == "" || x.Code == "" || x.PriceCents < 0 || x.Capacity < 0 {
			return domain.ErrInvalidState
		}
	}
	return nil
}
func (c *Catalog) Clone() *Catalog {
	n := NewCatalog()
	for id, x := range c.Items {
		x.Tags = append([]string(nil), x.Tags...)
		n.Items[id] = x
	}
	n.UpdatedAt = c.UpdatedAt
	return n
}
func (c *Catalog) Merge(other *Catalog) error {
	for id, x := range other.Items {
		if _, ok := c.Items[id]; ok {
			return fmt.Errorf("duplicate %s: %w", id, domain.ErrConflict)
		}
		x.Tags = append([]string(nil), x.Tags...)
		c.Items[id] = x
	}
	c.UpdatedAt = time.Now()
	return nil
}
func (c *Catalog) Export(ctx context.Context) []CatalogItem {
	select {
	case <-ctx.Done():
		return nil
	default:
		return c.List("", false)
	}
}
func (c *Catalog) Import(ctx context.Context, xs []CatalogItem) error {
	for _, x := range xs {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}
		if e := c.Add(x); e != nil {
			return e
		}
	}
	return nil
}
func (c *Catalog) Filter(fn func(CatalogItem) bool) []CatalogItem {
	out := []CatalogItem{}
	for _, x := range c.Items {
		if fn(x) {
			out = append(out, x)
		}
	}
	return out
}
func (c *Catalog) Map(fn func(CatalogItem) CatalogItem) []CatalogItem {
	out := []CatalogItem{}
	for _, x := range c.Items {
		out = append(out, fn(x))
	}
	return out
}
func (c *Catalog) ReducePrice(percent int64) {
	for id, x := range c.Items {
		x.PriceCents = x.PriceCents * (100 - percent) / 100
		c.Items[id] = x
	}
	c.UpdatedAt = time.Now()
}
func (c *Catalog) RaiseCapacity(delta int) {
	for id, x := range c.Items {
		x.Capacity += delta
		if x.Capacity < 0 {
			x.Capacity = 0
		}
		c.Items[id] = x
	}
	c.UpdatedAt = time.Now()
}
func (c *Catalog) UpdatedSince(at time.Time) []CatalogItem {
	return c.Filter(func(x CatalogItem) bool { return x.UpdatedAt.After(at) })
}
func (c *Catalog) CreatedBetween(start, end time.Time) []CatalogItem {
	return c.Filter(func(x CatalogItem) bool { return !x.CreatedAt.Before(start) && x.CreatedAt.Before(end) })
}
func (c *Catalog) TagCounts() map[string]int {
	out := map[string]int{}
	for _, x := range c.Items {
		for _, t := range x.Tags {
			out[t]++
		}
	}
	return out
}
func (c *Catalog) RegionCounts() map[string]int {
	out := map[string]int{}
	for _, x := range c.Items {
		out[x.Region]++
	}
	return out
}
func (c *Catalog) PriceRange() (int64, int64) {
	var min, max int64
	first := true
	for _, x := range c.Items {
		if first || x.PriceCents < min {
			min = x.PriceCents
		}
		if first || x.PriceCents > max {
			max = x.PriceCents
		}
		first = false
	}
	return min, max
}
func (c *Catalog) CapacityRange() (int, int) {
	var min, max int
	first := true
	for _, x := range c.Items {
		if first || x.Capacity < min {
			min = x.Capacity
		}
		if first || x.Capacity > max {
			max = x.Capacity
		}
		first = false
	}
	return min, max
}
func (c *Catalog) Names() []string {
	out := []string{}
	for _, x := range c.Items {
		out = append(out, x.Name)
	}
	sort.Strings(out)
	return out
}
func (c *Catalog) Contains(id string) bool { _, ok := c.Items[id]; return ok }
func (c *Catalog) Empty() bool             { return len(c.Items) == 0 }
func (c *Catalog) Clear()                  { c.Items = map[string]CatalogItem{}; c.UpdatedAt = time.Now() }
func (c *Catalog) Touch(id string) error {
	return c.Update(id, func(*CatalogItem) error { return nil })
}
func (c *Catalog) SetRegion(id, region string) error {
	if strings.TrimSpace(region) == "" {
		return domain.ErrInvalidState
	}
	return c.Update(id, func(x *CatalogItem) error { x.Region = region; return nil })
}
func (c *Catalog) SetDescription(id, d string) error {
	return c.Update(id, func(x *CatalogItem) error { x.Description = strings.TrimSpace(d); return nil })
}
func (c *Catalog) SetCode(id, code string) error {
	if strings.TrimSpace(code) == "" {
		return domain.ErrInvalidState
	}
	return c.Update(id, func(x *CatalogItem) error { x.Code = code; return nil })
}
func (c *Catalog) SetName(id, name string) error {
	if strings.TrimSpace(name) == "" {
		return domain.ErrInvalidState
	}
	return c.Update(id, func(x *CatalogItem) error { x.Name = strings.TrimSpace(name); return nil })
}
func (c *Catalog) SetActive(id string, active bool) error {
	return c.Update(id, func(x *CatalogItem) error { x.Active = active; return nil })
}
func (c *Catalog) FindCode(code string) (CatalogItem, error) {
	for _, x := range c.Items {
		if x.Code == code {
			return x, nil
		}
	}
	return CatalogItem{}, domain.ErrNotFound
}
func (c *Catalog) FindName(name string) (CatalogItem, error) {
	for _, x := range c.Items {
		if strings.EqualFold(x.Name, name) {
			return x, nil
		}
	}
	return CatalogItem{}, domain.ErrNotFound
}
func (c *Catalog) CloneItem(id string) (CatalogItem, error) { return c.Get(id) }
func (c *Catalog) Replace(id string, x CatalogItem) error {
	if _, ok := c.Items[id]; !ok {
		return domain.ErrNotFound
	}
	if x.ID != id {
		return domain.ErrConflict
	}
	c.Items[id] = x
	c.UpdatedAt = time.Now()
	return nil
}
func (c *Catalog) Upsert(x CatalogItem) error {
	if c.Contains(x.ID) {
		return c.Replace(x.ID, x)
	}
	return c.Add(x)
}
func (c *Catalog) Ensure(id string, fn func() CatalogItem) CatalogItem {
	if x, e := c.Get(id); e == nil {
		return x
	}
	x := fn()
	_ = c.Add(x)
	return x
}
func (c *Catalog) Snapshot() map[string]CatalogItem {
	out := map[string]CatalogItem{}
	for id, x := range c.Items {
		x.Tags = append([]string(nil), x.Tags...)
		out[id] = x
	}
	return out
}
func (c *Catalog) Restore(s map[string]CatalogItem) {
	c.Items = map[string]CatalogItem{}
	for id, x := range s {
		x.Tags = append([]string(nil), x.Tags...)
		c.Items[id] = x
	}
	c.UpdatedAt = time.Now()
}
