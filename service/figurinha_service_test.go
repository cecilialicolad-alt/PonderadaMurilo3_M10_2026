package service

import (
	"errors"
	"testing"

	"figurinhas-api/domain"

	"gorm.io/gorm"
)

type fakeRepo struct {
	figs   map[uint]domain.Figurinha
	nextID uint
}

func newFakeRepo() *fakeRepo {
	return &fakeRepo{figs: make(map[uint]domain.Figurinha), nextID: 1}
}

func (f *fakeRepo) Create(fig *domain.Figurinha) error {
	fig.ID = f.nextID
	f.nextID++
	f.figs[fig.ID] = *fig
	return nil
}

func (f *fakeRepo) FindAll(tipo, posicao string) ([]domain.Figurinha, error) {
	var out []domain.Figurinha
	for _, v := range f.figs {
		out = append(out, v)
	}
	return out, nil
}

func (f *fakeRepo) FindByID(id uint) (*domain.Figurinha, error) {
	v, ok := f.figs[id]
	if !ok {
		return nil, gorm.ErrRecordNotFound
	}
	return &v, nil
}

func (f *fakeRepo) Update(fig *domain.Figurinha) error {
	f.figs[fig.ID] = *fig
	return nil
}

func (f *fakeRepo) Delete(id uint) error {
	delete(f.figs, id)
	return nil
}

func TestCreateFigurinha_TipoInvalido(t *testing.T) {
	svc := NewFigurinhaService(newFakeRepo())

	_, err := svc.CreateFigurinha(domain.CreateFigureRequest{
		Numero:  "BRA 15",
		Tipo:    "ouro_falso",
		Posicao: domain.PosicaoAtacante,
	})

	if !errors.Is(err, ErrTipoInvalido) {
		t.Errorf("esperava ErrTipoInvalido, recebeu: %v", err)
	}
}

func TestGetFigurinha_NaoEncontrada(t *testing.T) {
	svc := NewFigurinhaService(newFakeRepo())

	_, err := svc.GetFigurinha(999)

	if !errors.Is(err, ErrFigurinhaNotFound) {
		t.Errorf("esperava ErrFigurinhaNotFound, recebeu: %v", err)
	}
}
