package data

import "database/sql"

type ModelsFactory struct {
	model Models
}

func NewModelsFactory(db *sql.DB) *ModelsFactory {
	return &ModelsFactory{
		model: NewModels(db),
	}
}
