# user-ad-validate

Aplicação em Go para validar credenciais de usuários em um Active Directory via LDAP/LDAPS.

## Pré-requisitos

- Go 1.24+ (compatível com o `go.mod` do projeto)
- Acesso de rede ao servidor LDAP/LDAPS
- Arquivo JSON com usuários e senhas

## Formato do arquivo de usuários

Crie um arquivo `users.json` (ou outro nome) com uma lista de objetos no formato abaixo:

```json
[
  {
    "username": "usuario1",
    "password": "senha1"
  },
  {
    "username": "usuario2",
    "password": "senha2"
  }
]
```

## Como executar o `main.go`

### Com arquivo padrão (`users.json`)

```bash
go run main.go -ldap "ldaps://dc01.empresa.local:636" -domain "empresa.local"
```

### Informando arquivo customizado

```bash
go run main.go -ldap "ldaps://dc01.empresa.local:636" -domain "empresa.local" -file "usuarios.json"
```

## Como gerar o build

Na raiz do projeto, execute:

```bash
go build -o user-ad-validate main.go
```

Isso irá gerar o binário `user-ad-validate`.

## Como executar o binário gerado

```bash
./user-ad-validate -ldap "ldaps://dc01.empresa.local:636" -domain "empresa.local" -file "usuarios.json"
```

## Parâmetros disponíveis

- `-ldap` (obrigatório): endereço do servidor LDAP/LDAPS
  - Exemplo: `ldaps://dc01.empresa.local:636`
- `-domain` (obrigatório): domínio AD
  - Exemplo: `empresa.local`
- `-file` (opcional): caminho do arquivo JSON de usuários
  - Padrão: `users.json`

## Códigos de saída

- `0`: todas as autenticações foram validadas com sucesso
- `1`: erro de execução (ex.: flags obrigatórias ausentes, erro de leitura do arquivo, ou ao menos um usuário falhou na validação)
