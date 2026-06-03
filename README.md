# API de Figurinhas da Copa do Mundo 2026


> Atividade Ponderada 3 — Backend para Mobile.


&emsp;Bom dia Querido Orientador Murilo, título que utilizo não para puxar saco (longe de mim), mas para rememorar um momento recente numa reunião e juntamente com o elogio do meu querido orientador, atestar a minha autoria desse texto, pois não existe AI que saberia quão querido é Murilo, e quão bem ele dança.

&emsp;Bem, comecei a atividade chegando sob o efeito de 2 medicações para gripe e 3 horas de sono, mas preparada para enfrentar qualquer dragão que fosse posto no meu caminho. E quando li a atividade pela primeira vez já sabia o que deveria fazer!

&emsp;Mentira, primeiramente eu afirmei para Murilo o Magnânimo que eu odiava todas as linguagens, e pedi uma indicação de qual usar, ele sugeriu python e eu disse OK! E acabei não usando python... MAS TEM UM MOTIVO! Quando fui realmente começar a fazer lembrei das atividades e dos estudos em clean code que haviam sido passados posteriormente (ontem), logo a decisão que era simples se tornou mais simples, preferi usar uma linguagem e uma estrutura que estava fresca na memória e com bons exemplos e uma boa documentação que eu pudesse consultar para me basear.

&emsp;Bom, a partir daí, tendo escolhido o meu stack, comecei o desenvolvimento, instalei GO (de novo), defini as estruturas das pastas, resolvi as dependências, tentei rodar pra medir se eu conseguiria entregar e... acabei encontrando o meu primeiro problema com o driver do SQL. Ia seguir com o exemplo do link de fogo do professor Pokemon Murilo, mas meu computador infelizmente é desprovido de qualquer felicidade e luz na vida dele, e logo, toma como missão divina trazer essa melancolia para mim também! (Como ele é atencioso <3). OU SEJA, ele não quis rodar no compilador de c. Depois de tentar por uns 10 minutos acabei decidindo mudar de caminho, e me despir das camadas desnecessárias e seguir apenas com Go puro mesmo, sem seu pequeno invólucro que o faria mais veloz, mas ao mesmo tempo, assassinaria a sangue frio a minha paciência.

&emsp;Depois disso o meu veleiro encontrou *por um tempo* o vasto céu azul, eu sabia quais eram os próximos passos, comecei a implementação com o domain, defini a entidade figurinha (depois de erroneamente invocar 6 entidades diferentes com o sacrifício do meu primogênito, só pra rescindir o contrato pois eu tinha pago a caução). Defini o Tipo, a posição, seu create, update... E percebi agora que se eu for realmente passar por cada ponto vou enrolar muito, por isso agora vou passar mais rapidamente pelas fases.
Criei o repositório ONDE depois de uma conversa com meu professor na sala fui lembrada que ele não consegue lidar com Json. E que realmente, o que fazia mais sentido era fazer a deserialização na interface. Well, eu organizei service (defini erros), handler, router, main e finalmente o test.go! Pois numa ponderada do Mestre e futuro Doutor Murilo eu não poderia simplesmente fazer o mínimo.... Por isso fui além com algo muito complexo! E desenvolvi 2 testes! UAU, eu sei. Muito impressionante.

&emsp;Bem, depois disso resolvi todas as dependências, tentei go build várias vezes, recebi uns errinhos e verifiquei coisinhas com meus testes. Finalmente fiz um teste com o servidor real e yupi! Já é meio dia tenho que ir para o trabalho! GOD.

&emsp;Adicionei o db no gitignore, lembrei que era pra comittar ele e removi ele rapidamente do git ignore. Escrevi essa documentação e voilà! Le magik du programation!

---

## Como rodar localmente

Pré-requisito: [Go 1.21+](https://go.dev/dl/).

```bash
go mod tidy
go run .
```

O servidor sobe em **http://localhost:8080**. O banco é criado/carregado automaticamente. (Mas deixei ele ai pra vc n precisar rodar :) )

Para rodar os testes:

```bash
go test ./service/ -v
```
