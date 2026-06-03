package domain

import "time"

type TipoFigurinha string

const (
	TipoComum         TipoFigurinha = "comum"
	TipoBrilhante     TipoFigurinha = "brilhante"
	TipoLegendsOuro   TipoFigurinha = "legends_ouro"
	TipoLegendsBronze TipoFigurinha = "legends_bronze"
)

type Posicao string

const (
	PosicaoGoleiro      Posicao = "Goleiro"
	PosicaoZagueiro     Posicao = "Zagueiro"
	PosicaoMeioCampista Posicao = "Meio-campista"
	PosicaoAtacante     Posicao = "Atacante"
)

type Figurinha struct {
	ID        uint          `gorm:"primaryKey" json:"id"`
	Numero    string        `gorm:"not null"   json:"numero"`
	Tipo      TipoFigurinha `gorm:"not null"   json:"tipo"`
	Posicao   Posicao       `gorm:"not null"   json:"posicao"`
	CreatedAt time.Time     `json:"created_at"`
	UpdatedAt time.Time     `json:"updated_at"`
}

type CreateFigureRequest struct {
	Numero  string        `json:"numero"`
	Tipo    TipoFigurinha `json:"tipo"`
	Posicao Posicao       `json:"posicao"`
}

type UpdateFigureRequest struct {
	Numero  *string        `json:"numero"`
	Tipo    *TipoFigurinha `json:"tipo"`
	Posicao *Posicao       `json:"posicao"`
}
