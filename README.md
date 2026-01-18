# Action Deck

Aplicação em Golang para gerenciar e controlar um Stream Deck via USB, utilizando um arquivo YAML como única fonte de configuração.

## Características

- ✅ **Comunicação USB Real**: Suporte completo para dispositivos Elgato Stream Deck via USB/HID
- ✅ **Execução de Comandos**: Execute comandos do sistema ao pressionar teclas
- ✅ **Eventos Recorrentes**: Execute comandos automaticamente em intervalos definidos
- ✅ **Navegação entre Boards**: Organize teclas em múltiplos boards e navegue entre eles
- ✅ **Renderização Dinâmica**: Exiba ícones, labels e output de comandos nas teclas
- ✅ **Modo Stub**: Teste sem dispositivo físico conectado

## Instalação

```bash
# Clone o repositório
git clone <repo-url>
cd action_deck

# Instale dependências
go mod download

# Compile
go build -o action_deck ./cmd/action_deck
```

## Uso

### Modo Real (com Stream Deck conectado)

```bash
./action_deck examples/deck.yaml
```

### Modo Stub (sem dispositivo físico)

```bash
./action_deck --stub examples/deck.yaml
```

## Configuração

Crie um arquivo `deck.yaml` com a seguinte estrutura:

```yaml
deck:
  boards:
    - name: Applications
      order: 1
      keys:
        # Tecla com ação press (executa ao pressionar)
        - icon:
            src: /path/to/icon.png
            size: 20
          label:
            text: Chrome
            location: bottom  # top, center, ou bottom
          action:
            type: press
            cmd: /usr/bin/google-chrome

        # Tecla com evento (executa automaticamente)
        - label:
            text: CPU
            location: top
          action:
            type: event
            cmd: cat /proc/loadavg
            time: 5        # intervalo em segundos
            output: true   # exibe output na tecla

        # Tecla de navegação
        - label:
            text: Settings
            location: center
          action:
            type: navigation
            board: 1       # índice do board de destino
```

## Ícones

O projeto inclui uma coleção de ícones Font Awesome Free (gratuitos) em formato SVG no diretório `assets/icons/`.

### Ícones Disponíveis

- `clock.svg` - Relógio/tempo
- `user.svg` - Usuário/perfil
- `arrow-right.svg` - Seta direita/próximo
- `arrow-left.svg` - Seta esquerda/voltar
- `play.svg` - Play/executar
- `server.svg` - Servidor/sistema
- `folder.svg` - Pasta/diretórios
- `terminal.svg` - Terminal/console
- `microchip.svg` - CPU/processador
- `memory.svg` - Memória RAM

### Como Usar Ícones

```yaml
icon:
  src: assets/icons/clock.svg
  size: 48  # tamanho em pixels (padrão: 48)
```

O Action Deck suporta:
- **SVG** (recomendado) - renderizado vetorialmente
- **PNG** - imagens raster
- **JPEG** - imagens raster

## Tipos de Action

### 1. Press
Executa um comando quando a tecla é pressionada.

```yaml
action:
  type: press
  cmd: /usr/bin/command --args
```

### 2. Event
Executa um comando automaticamente em intervalos regulares.

```yaml
action:
  type: event
  cmd: date +%H:%M:%S
  time: 10         # segundos
  output: true     # mostra output na tecla
```

### 3. Navigation
Navega para outro board ao pressionar a tecla.

```yaml
action:
  type: navigation
  board: 2         # índice do board (0-based)
```

## Arquitetura

### Estrutura de Diretórios

```
action_deck/
├── cmd/action_deck/        # Ponto de entrada
├── internal/
│   ├── domain/            # Modelos de domínio
│   ├── config/            # Parsing e validação YAML
│   ├── service/           # Serviços de aplicação
│   └── infrastructure/    # Integrações externas
│       ├── executor/      # Execução de comandos
│       ├── streamdeck/    # Comunicação USB
│       └── renderer/      # Renderização de imagens
└── examples/              # Exemplos de configuração
```

### Componentes Principais

- **DeckService**: Orquestração principal, gerencia boards e actions
- **EventManager**: Gerencia eventos recorrentes usando goroutines
- **RealExecutor**: Executa comandos do sistema com timeout
- **RealStreamDeck**: Comunicação USB/HID com Stream Deck
- **ImageRenderer**: Renderiza ícones e texto nas teclas

## Dependências

- [rafaelmartins.com/p/streamdeck](https://rafaelmartins.com/p/streamdeck) - Biblioteca Pure Go para Stream Deck
- [gopkg.in/yaml.v3](https://gopkg.in/yaml.v3) - Parser YAML
- [golang.org/x/image](https://golang.org/x/image) - Manipulação de imagens

## Dispositivos Suportados

- Stream Deck Mini (6 teclas)
- Stream Deck V2 (15 teclas)
- Stream Deck MK.2 (15 teclas)
- Stream Deck Plus (8 teclas + 4 dials)
- Stream Deck Neo (8 teclas + 2 touch points)

## Exemplos

### Controle de Mídia

```yaml
deck:
  boards:
    - name: Media Controls
      order: 1
      keys:
        - icon:
            src: /icons/play.png
            size: 24
          action:
            type: press
            cmd: playerctl play-pause

        - icon:
            src: /icons/next.png
            size: 20
          action:
            type: press
            cmd: playerctl next
```

### Monitoramento do Sistema

```yaml
deck:
  boards:
    - name: System Monitor
      order: 1
      keys:
        - label:
            text: CPU
            location: top
          action:
            type: event
            cmd: cat /proc/loadavg
            time: 5
            output: true

        - label:
            text: Memory
            location: top
          action:
            type: event
            cmd: free -h | grep Mem | awk '{print $3}'
            time: 10
            output: true
```

## Desenvolvimento

```bash
# Formatar código
go fmt ./...

# Verificar código
go vet ./...

# Executar testes
go test ./...

# Build
go build -o action_deck ./cmd/action_deck
```

## Logs

A aplicação fornece logs detalhados para:
- Inicialização do dispositivo
- Carregamento e validação do YAML
- Execução de actions (press, event, navigation)
- Erros e falhas (não encerram a aplicação)

## Requisitos

- Go 1.25+
- Linux (requisito da aplicação)
- Stream Deck conectado via USB (ou modo --stub para testes)

## Licença

[Sua licença aqui]
