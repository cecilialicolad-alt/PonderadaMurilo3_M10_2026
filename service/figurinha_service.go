package service

import (
	"errors"
	"strings"

	"figurinhas-api/domain"
	"figurinhas-api/repository"

	"gorm.io/gorm"
)

var (
	ErrFigurinhaNotFound = errors.New("figurinha não encontrado")
	ErrCampoObrigatorio  = errors.New("vish... errou... faltou preencher numero, tipo e posicao (são todos obrigatórios)")
	ErrTipoInvalido      = errors.New("vish... errou... esse tipo não existe, use comum, brilhante, legends_ouro ou legends_bronze")
	ErrPosicaoInvalida   = errors.New("vish... errou... essa posicao não existe, use Goleiro, Zagueiro, Meio-campista ou Atacante")
)

type FigurinhaService interface {
	CreateFigurinha(req domain.CreateFigureRequest) (*domain.Figurinha, error)
	ListFigurinhas(tipo, posicao string) ([]domain.Figurinha, error)
	GetFigurinha(id uint) (*domain.Figurinha, error)
	UpdateFigurinha(id uint, req domain.UpdateFigureRequest) (*domain.Figurinha, error)
	DeleteFigurinha(id uint) error
}

type figurinhaServiceImpl struct {
	repo repository.FigurinhaRepository
}

func NewFigurinhaService(repo repository.FigurinhaRepository) FigurinhaService {
	return &figurinhaServiceImpl{repo: repo}
}

func tipoValido(t domain.TipoFigurinha) bool {
	switch t {
	case domain.TipoComum, domain.TipoBrilhante, domain.TipoLegendsOuro, domain.TipoLegendsBronze:
		return true
	}
	return false
}

func posicaoValida(p domain.Posicao) bool {
	switch p {
	case domain.PosicaoGoleiro, domain.PosicaoZagueiro, domain.PosicaoMeioCampista, domain.PosicaoAtacante:
		return true
	}
	return false
}

func (s *figurinhaServiceImpl) CreateFigurinha(req domain.CreateFigureRequest) (*domain.Figurinha, error) {
	if strings.TrimSpace(req.Numero) == "" || req.Tipo == "" || req.Posicao == "" {
		return nil, ErrCampoObrigatorio
	}
	if !tipoValido(req.Tipo) {
		return nil, ErrTipoInvalido
	}
	if !posicaoValida(req.Posicao) {
		return nil, ErrPosicaoInvalida
	}
	f := &domain.Figurinha{
		Numero:  req.Numero,
		Tipo:    req.Tipo,
		Posicao: req.Posicao,
	}
	if err := s.repo.Create(f); err != nil {
		return nil, err
	}
	return f, nil
}

func (s *figurinhaServiceImpl) ListFigurinhas(tipo, posicao string) ([]domain.Figurinha, error) {
	if tipo != "" && !tipoValido(domain.TipoFigurinha(tipo)) {
		return nil, ErrTipoInvalido
	}
	if posicao != "" && !posicaoValida(domain.Posicao(posicao)) {
		return nil, ErrPosicaoInvalida
	}
	return s.repo.FindAll(tipo, posicao)
}

func (s *figurinhaServiceImpl) GetFigurinha(id uint) (*domain.Figurinha, error) {
	f, err := s.repo.FindByID(id)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrFigurinhaNotFound
	}
	return f, err
}

func (s *figurinhaServiceImpl) UpdateFigurinha(id uint, req domain.UpdateFigureRequest) (*domain.Figurinha, error) {
	f, err := s.GetFigurinha(id)
	if err != nil {
		return nil, err
	}
	if req.Numero != nil {
		if strings.TrimSpace(*req.Numero) == "" {
			return nil, ErrCampoObrigatorio
		}
		f.Numero = *req.Numero
	}
	if req.Tipo != nil {
		if !tipoValido(*req.Tipo) {
			return nil, ErrTipoInvalido
		}
		f.Tipo = *req.Tipo
	}
	if req.Posicao != nil {
		if !posicaoValida(*req.Posicao) {
			return nil, ErrPosicaoInvalida
		}
		f.Posicao = *req.Posicao
	}
	if err := s.repo.Update(f); err != nil {
		return nil, err
	}
	return f, nil
}

func (s *figurinhaServiceImpl) DeleteFigurinha(id uint) error {
	if _, err := s.GetFigurinha(id); err != nil {
		return err
	}
	return s.repo.Delete(id)
}
