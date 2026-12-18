package methods

import (
	"context"
	"errors"

	"gorm.io/gorm"
)

type mysqlRepository struct {
	db *gorm.DB
}

var _ Repository = (*mysqlRepository)(nil)

func NewMysqlRepository(db *gorm.DB) Repository {
	return &mysqlRepository{
		db: db,
	}
}

func (r *mysqlRepository) FindMethodWithSteps(ctx context.Context, methodID uint) (*Metodo, error) {
	var metodo Metodo

	err := r.db.WithContext(ctx).
		Preload("MetodoEtapas").
		First(&metodo, methodID).Error

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrMethodNotFound
		}
		return nil, WrapError(ErrDatabaseError, err.Error())
	}

	return &metodo, nil
}

func (r *mysqlRepository) FindRoboJogos(ctx context.Context, matchID uint) ([]RoboJogo, error) {
	var jogos []RoboJogo

	err := r.db.WithContext(ctx).
		Where("jogo_id = ?", matchID).
		Find(&jogos).Error

	if err != nil {
		return nil, WrapError(ErrDatabaseError, err.Error())
	}

	return jogos, nil
}

func (r *mysqlRepository) ListMethods(ctx context.Context, methodType *string) ([]Metodo, error) {
	var metodos []Metodo

	query := r.db.WithContext(ctx)
	if methodType != nil {
		query = query.Where("tipo = ?", *methodType)
	}

	err := query.Order("id ASC").Find(&metodos).Error
	if err != nil {
		return nil, WrapError(ErrDatabaseError, err.Error())
	}

	return metodos, nil
}
