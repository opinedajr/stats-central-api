package methods

import "context"

type Repository interface {
	FindMethodWithSteps(ctx context.Context, methodID uint) (*Metodo, error)
	FindRoboJogos(ctx context.Context, matchID uint) ([]RoboJogo, error)
	ListMethods(ctx context.Context, methodType *string) ([]Metodo, error)
}
