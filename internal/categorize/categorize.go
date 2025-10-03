package categorize

import (
	_ "baa/internal/config"
)

import (
	b "baa/baml_client"
)

func BuildCategories(categories []string) (*b.TypeBuilder, error) {
	tb, err := b.NewTypeBuilder()
	if err != nil {
		return nil, err
	}
	enum, err := tb.Category()
	if err != nil {
		return nil, err
	}
	for _, category := range categories {
		_, err := enum.AddValue(category)
		if err != nil {
			return nil, err
		}
	}
	return tb, nil
}
