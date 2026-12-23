<p align="center">
  <img src="./docs/images/icon.png" width="128" alt="fakebr">
</p>

# fakebr
fakebr é um gerador de mock-ups focado em códigos, identificadores e validações usadas no Brasil. Ele pode ser utilizado como CLI ou API Rest e é voltado apenas para testes sem uso para aplicações reais 

## Features
### Geração
- CNPJ numérico e alfanumérico
- CPF
- IE (Inscrição estadual)

## Uso
### CLI
Esse projeto pode ser utilizado como CLI para todas as funcionalidades
```bash
# Exemplo CNPJ
fakebr.exe cnpj
```

```bash
# Resultado
74955162911570
```
Quando utilizando como CLI, você pode mudar o output para gravar o resultado na área de transferência adicionando `--output clipboard` ou `-o cp` ao final do comando

```bash
fakebr.exe cnpj --output clipboard # -o cp
```

### API
Esse projeto pode ser disponibilizado também como uma API Rest e as requisições feitas via POST
```bash
fakebr.exe api # :8080
```
```bash
Server running on :8080
```
Request
```bash
# Exemplo CPF
curl -X POST https://localhost:8080/cpf  
```
Response
```json
{
  "cpf": "82404779842"
}
```

## Build
### Dependências
- Go 1.27+
- go-task

### Rode o comando
Ao rodar o comando abaixo serão gerados dois arquivos `.exe`, o arquivo `fakebrw.exe` é uma versão do programa que não abre nenhum prompt de comando quando executado no Windows

```bash
task build # gera os arquivos fakebr.exe e fakebrw.exe
```