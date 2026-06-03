package main

import (
	"log"

	"figurinhas-api/domain"
	"figurinhas-api/handler"
	"figurinhas-api/repository"
	"figurinhas-api/router"
	"figurinhas-api/service"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

func main() {
	db := connectDatabase()

	repo := repository.NewFigurinhaRepository(db)
	svc := service.NewFigurinhaService(repo)
	h := handler.NewFigurinhaHandler(svc)

	r := router.Setup(h)

	log.Println("cecilhuxa colocou o servidor no ar em http://localhost:8080")
	if err := r.Run(":8080"); err != nil {
		log.Fatal("vish... o servidor da cecilhuxa caiu: ", err)
	}
}

func connectDatabase() *gorm.DB {
	db, err := gorm.Open(sqlite.Open("album_da_cecilinda.db"), &gorm.Config{})
	if err != nil {
		log.Fatal("vish... não rolou abrir o album da cecilinda: ", err)
	}
	if err := db.AutoMigrate(&domain.Figurinha{}); err != nil {
		log.Fatal("vish... a migração não foi dessa vez: ", err)
	}
	seedDatabase(db)
	return db
}

func seedDatabase(db *gorm.DB) {
	var count int64
	db.Model(&domain.Figurinha{}).Count(&count)
	if count > 0 {
		return
	}
	figs := []domain.Figurinha{
		{Numero: "DIV", Tipo: domain.TipoLegendsOuro, Posicao: domain.PosicaoAtacante},
		{Numero: "HUSTLA", Tipo: domain.TipoLegendsBronze, Posicao: domain.PosicaoMeioCampista},
		{Numero: "PURR", Tipo: domain.TipoBrilhante, Posicao: domain.PosicaoGoleiro},
		{Numero: "BOOTS", Tipo: domain.TipoComum, Posicao: domain.PosicaoZagueiro},
		{Numero: "GAG", Tipo: domain.TipoBrilhante, Posicao: domain.PosicaoAtacante},
	}
	db.Create(&figs)
}
