# export-image

Utilitário em Go para processar imagens em Data URL dentro de HTML no formato CSS `url(...)`.

## O que este projeto faz

- Localiza trechos como `url(data:image/...;base64,...)` no HTML.
- Decodifica e exporta as imagens para arquivos locais `imagem_N.ext`.
- Comprime JPEG e PNG.
- Redimensiona imagens maiores para caber em `1240x1754` mantendo proporção.
- Pode gerar um novo HTML substituindo Data URLs por links (`-url`) ou removendo essas imagens (`-remove`).

## Requisitos

- Go 1.26 ou superior

## Instalação

```bash
go mod download
go build -o main .
```

## Uso

```bash
./main arquivo.html
./main arquivo.html -url
./main arquivo.html -url "https://exemplo.com/imagem_{n}.{ext}"
./main arquivo.html -remove
```

## Modos

### 1. Sem modo extra

```bash
./main arquivo.html
```

- Exporta e comprime imagens encontradas.
- Não altera o HTML.

### 2. Modo -url

```bash
./main arquivo.html -url
```

- Exporta e comprime imagens.
- Gera `resultado.html` substituindo cada Data URL por `url("imagem_N.ext")`.

Também aceita uma URL de destino para replace:

```bash
./main arquivo.html -url "https://cdn.exemplo.com/preview/imagem_{n}.{ext}"
```

Placeholders suportados na URL:

- `{n}`: índice da imagem (1, 2, 3...)
- `{ext}`: extensão detectada (`jpg`, `png`, `webp`, `gif`, `avif`, `svg`)

Exemplo com URL fixa (sem placeholders):

```bash
./main arquivo.html -url "https://cdn.exemplo.com/preview/capa.png"
```

Neste caso, todas as ocorrências serão substituídas pela mesma URL.

### 3. Modo -remove

```bash
./main arquivo.html -remove
```

- Gera `resultado.html` substituindo cada `url(data:image...)` por `none`.
- Não exporta arquivos de imagem.

## Saída gerada

- `imagem_1.ext`, `imagem_2.ext`, etc. (quando há exportação)
- `resultado.html` (nos modos `-url` e `-remove`)

## Observações

- Se não houver Data URLs no HTML, o programa informa no terminal.
- Nos modos `-url` e `-remove`, `resultado.html` ainda é gerado mesmo sem imagens encontradas.
