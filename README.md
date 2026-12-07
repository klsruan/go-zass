# go-zass

Protótipo em Go para editar legendas Advanced SubStation Alpha (ASS), inspirado
no fluxo de automação de `dart_ass-main`. Requer Go 1.22 ou superior e usa a
biblioteca padrão no parser. A medição de fontes usa `golang.org/x/image`.

## Pastas do projeto

- A raiz contém a biblioteca `zass` e os testes Go.
- `cmd/zass/` contém a CLI.
- `examples/` contém os exemplos executáveis.
- `testdata/` contém o ASS de demonstração (`test.ass`) e a cópia do exemplo
  original usada pelos testes (`dart-ass-example.ass`). O exemplo original
  vem de `dart_ass-main/example/test.ass`, sob a
  [licença MIT do Dart ASS](testdata/LICENSE-DART-ASS).
- `out/` recebe os ASS gerados localmente e ignora essas saídas no Git.
- `dart_ass-main/` é uma cópia local opcional do código de referência.

`Parse` lê um ASS UTF-8 de um `io.Reader`. `Events` retorna os diálogos e
comentários na ordem do arquivo. `WriteTo` grava em um `io.Writer`, preservando
as demais seções, os campos que não foram editados e as quebras de linha do arquivo.

```go
import (
    "io"
    "strings"
    "time"

    "github.com/klsruan/go-zass"
)

func editarLegenda(entrada io.Reader, saida io.Writer) error {
    doc, err := zass.Parse(entrada)
    if err != nil {
        return err
    }

    _, err = doc.Flow().
        SelectAll(false). // Select dialogue events.
        WhereKaraoke().
        ShiftTime(250 * time.Millisecond).
        MapText(func(texto string) string {
            return strings.ReplaceAll(texto, "Olá", "Oi")
        }).
        Run()
    if err != nil {
        return err
    }
    _, err = doc.WriteTo(saida)
    return err
}
```

Os tempos têm resolução de centissegundos. O filtro de karaokê reconhece
`\k`, `\K`, `\kf` e `\ko` em blocos de tags. A primeira versão cobre
seleção e edição de eventos. Métricas de fonte, layout e geração de efeitos
por sílaba ficam fora do protótipo.

## Inspecionar um arquivo

```powershell
go run ./cmd/zass inspect testdata/test.ass
```

O comando mostra o título e a resolução quando disponíveis, a contagem de
diálogos e comentários e o maior tempo final entre os diálogos. Na biblioteca,
`doc.Info()` fornece o título, o tipo de script e as dimensões de reprodução
declaradas em `[Script Info]`.

O comando também lista os estilos declarados, suas fontes e quantos diálogos
usam cada estilo. Nomes usados em diálogos sem uma declaração com o mesmo nome
aparecem à parte. Use `doc.Styles()` para obter os nomes e as fontes na ordem
em que aparecem no arquivo.

`doc.FindStyle(event.Style)` busca o estilo declarado pelo nome exato.
`style.Typography()` fornece fonte, tamanho, escala, espaçamento, negrito,
itálico, sublinhado e tachado do estilo-base. Tags no texto do evento são
consultadas à parte.

## Dados disponíveis no parser

- `doc.Info()` expõe título, tipo e resoluções. `info.Fields()` inclui
  as demais propriedades de `[Script Info]`, na ordem do arquivo.
- `doc.Styles()` expõe nome e fonte. `style.Fields()` fornece os valores
  das colunas do estilo como texto, incluindo cores e valores numéricos.
- `doc.Events()` fornece diálogos e comentários, com camada, nome, margens,
  tempos, estilo, efeito e texto ASS. O parser reconhece os formatos padrão
  de ASS, ASS2 e SSA v4, além de respeitar as colunas da linha `Format:`.
- `doc.Sections()` fornece o conteúdo das seções, inclusive extensões de
  editores. `doc.Attachments()` identifica fontes e imagens embutidas, e
  `attachment.Decode()` devolve os bytes em memória.

## Ler o texto de uma linha

`event.TextParts()` divide o texto em trechos literais, blocos entre chaves
e escapes ASS (`\N`, `\n` e `\h`). Por exemplo, o texto
`{\k17}Olá\Nmundo` produz um bloco de tags, um trecho de texto, uma quebra
forçada e outro trecho de texto. A propriedade `Raw` conserva a grafia
original, inclusive os delimitadores.

`part.Tags()` retorna o nome, os argumentos e o texto original das tags no
bloco. Argumentos são strings e os comandos internos de `\t(...)` permanecem
no texto do argumento. Para ver os trechos e as tags do primeiro diálogo do
arquivo de exemplo, rode `go run ./examples/textparts testdata/test.ass`.

`event.KaraokeSyllables()` retorna as sílabas com texto e tempos relativos
ao início do diálogo. As tags `\k`, `\K`, `\kf` e `\ko` informam a duração
em centissegundos. `\kt` define o início da próxima sílaba. Escapes como
`\N` são preservados. O comando acima também imprime a lista de sílabas
e seus intervalos em milissegundos.

`event.LogicalLines()` separa o diálogo pelas quebras forçadas `\N`. Cada
linha preserva seus trechos e guarda o separador em `BreakAfter`. As quebras
suaves `\n` continuam nos trechos. Essa divisão é independente dos tempos de
karaokê, então uma sílaba pode atravessar duas linhas.

`event.KaraokeFragments()` relaciona os trechos não vazios de karaokê a
`LogicalLines()` e `KaraokeSyllables()`. Os índices `LineIndex` e
`SyllableIndex` começam em zero. Quando uma quebra forçada divide uma
sílaba, os dois trechos têm o mesmo índice de sílaba e seus tempos podem ser
consultados nessa mesma sílaba.

`doc.StyledRuns(event)` associa cada trecho de texto ou escape à sua linha
lógica e à tipografia ativa. A API interpreta as mudanças estáticas de fonte,
tamanho, escala, espaçamento, negrito, itálico, sublinhado e tachado.
`\r` restaura o estilo do diálogo e `\rNome` seleciona um estilo declarado.
Transformações animadas continuam disponíveis pela API de tags. Os tempos
de karaokê seguem disponíveis separadamente em `event.KaraokeSyllables()`.

## Medir as linhas de um diálogo

`zass.ParseFont(data)` carrega uma fonte TrueType ou OpenType fornecida pela
aplicação. Em seguida, `doc.MeasureLines(event, resolve)` recebe uma função
que escolhe a fonte para cada configuração tipográfica e retorna largura,
ascendente e descendente por linha lógica.

No Windows, este exemplo usa o arquivo Arial fornecido para todos os trechos
do primeiro diálogo, inclusive os que pedem outra família.

```powershell
go run ./examples/measure testdata/test.ass "$env:WINDIR/Fonts/arial.ttf"
```

A medição usa avanços de glifos, kerning, espaçamento e escala. Trata
`\n` como espaço e ignora os trechos em modo de desenho vetorial. A composição
de texto complexo e a quebra automática por largura ficam fora desta etapa.

`doc.LayoutEvent(event, resolve)` usa essas métricas para calcular a âncora,
a caixa do bloco e a posição e linha de base de cada linha. O alinhamento
do estilo pode ser sobrescrito por `\an`. A âncora vem de `\pos` ou da
resolução `PlayResX` × `PlayResY` em conjunto com as margens. Margens de
evento com valor zero herdam as do estilo. O comando acima também mostra o
posicionamento. Movimento e resolução de colisões ficam fora desta etapa.

`doc.LayoutKaraoke(event, resolve)` retorna o layout e, na mesma medição,
o X, a largura e a linha de base dos fragmentos de karaokê. As coordenadas
usam unidades do script. Os tempos continuam relativos ao início do diálogo,
inclusive quando uma sílaba ocupa duas linhas. O exemplo de medição imprime
esses valores junto com o layout.
Para posicionar um efeito sobre o texto da sílaba, use `CoreX` e
`CoreWidth`. Esses valores excluem os espaços nas pontas do fragmento.
`X` e `Width` incluem o avanço desses espaços, que continua fazendo parte
da largura da linha.

Para exportar um ASS v4.00+ com um evento por sílaba, execute:

```powershell
go run ./examples/karaoke-syllables testdata/test.ass out/test-silabas.ass
```

Cada evento mantém o texto completo e as quebras do diálogo para que o
renderizador calcule o layout. Apenas a sílaba ativa fica visível no seu
intervalo absoluto, limitado ao fim do diálogo. O exemplo é voltado a
diálogos de karaokê com posicionamento e estilo estáticos.

Para gerar eventos com somente o texto da sílaba e uma posição explícita
`\pos(x,y)` em cada evento, use o modo `-positions`:

```powershell
go run ./examples/karaoke-syllables -positions "$env:WINDIR/Fonts/arial.ttf" -bold-font "$env:WINDIR/Fonts/arialbd.ttf" testdata/test.ass out/test-silabas-fontes.ass
```

Uma sílaba que atravessa duas linhas gera dois eventos com o mesmo intervalo,
cada um em sua própria posição. As coordenadas são medidas com a fonte
informada. Use `-bold-font` para medir trechos em negrito com a mesma variante
usada pelo renderizador. No exemplo, o libass usa Arial Bold como fonte
alternativa para C059 em negrito. Diferenças de fonte e de composição de
glifos podem afetar o alinhamento em relação ao diálogo inteiro.

O tamanho ASS é convertido usando a ascensão e a descida da fonte para
medir os glifos na escala correta. A origem vertical do fragmento é sua
linha de base menos a ascensão do próprio texto.

Execute os testes com `go test ./...`.
