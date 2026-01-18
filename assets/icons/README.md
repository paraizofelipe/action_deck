# Font Awesome Icons

Este diretório contém ícones SVG do Font Awesome Free (versão gratuita).

## Ícones Disponíveis

| Arquivo | Descrição | Uso Sugerido |
|---------|-----------|--------------|
| `clock.svg` | Relógio | Eventos de tempo, timer, horário |
| `user.svg` | Usuário | Perfil, login, informações do usuário |
| `arrow-right.svg` | Seta para direita | Navegação, próximo, avançar |
| `arrow-left.svg` | Seta para esquerda | Navegação, voltar, anterior |
| `play.svg` | Play | Executar, iniciar, reproduzir |
| `server.svg` | Servidor | Informações do sistema, uptime, status |
| `folder.svg` | Pasta | Diretórios, arquivos, navegação de pastas |
| `terminal.svg` | Terminal | Comandos, shell, console |
| `microchip.svg` | Microchip | CPU, processador, hardware |
| `memory.svg` | Memória | RAM, memória do sistema |

## Como Usar

No seu arquivo `deck.yaml`, especifique o caminho do ícone:

```yaml
icon:
  src: assets/icons/clock.svg
  size: 48  # tamanho em pixels (opcional, padrão: 48)
```

## Suporte a Formatos

O Action Deck suporta:
- **SVG**: Renderizado vetorialmente (recomendado)
- **PNG**: Imagens raster
- **JPEG**: Imagens raster

## Adicionando Mais Ícones

Para adicionar mais ícones do Font Awesome Free:

1. Acesse https://fontawesome.com/search?m=free&o=r
2. Encontre o ícone desejado (somente versão Free/Solid)
3. Baixe o SVG ou use o link direto:

```bash
curl -sL "https://raw.githubusercontent.com/FortAwesome/Font-Awesome/6.x/svgs/solid/NOME_DO_ICONE.svg" -o assets/icons/NOME_DO_ICONE.svg
```

## Licença

Ícones Font Awesome Free são licenciados sob:
- Icons: CC BY 4.0 License (https://creativecommons.org/licenses/by/4.0/)
- Fonts: SIL OFL 1.1 License
- Code: MIT License

Fonte: https://fontawesome.com/license/free
