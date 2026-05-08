# EmotiCode - Analisador Lexico

EmotiCode e uma linguagem imperativa onde palavras-chave sao emojis Unicode. Este projeto entrega um analisador lexico com interface grafica para identificar tokens e relatar erros com linha e coluna.

## Tokens reconhecidos
- Identificadores: letras ou `_` seguidos de letras, digitos ou `_`.
- Numeros: inteiros ou decimais (ex.: `10`, `3.14`).
- Strings: entre aspas duplas `"..."`.
- Chars: entre aspas simples `'a'`.
- Operadores e pontuacao: `(` `)` `,` `;` `+` `-` `*` `/` `=` `==` `!=` `<` `<=` `>` `>=`.
- Emojis (palavras-chave):
  - `❓` Se
  - `🔁` Enquanto
  - `📢` Imprimir
  - `🧮` Variavel
  - `📌` Constante
  - `🧩` Funcao
  - `↩️` Retorno

## Comentarios
Comentarios sao delimitados por `{` e `}` e sao ignorados pelo analisador.

## Formato de saida
Cada token gera:
`Linha: xx - Coluna xx - Token:<Token,Lexema>`

Erros geram:
`Linha: xx - Coluna xx - Erro: Mensagem`

## Erros detectaveis
- Simbolo nao pertencente ao conjunto de simbolos terminais.
- Identificador mal formado (ex.: `j@`, `1a`).
- Tamanho do identificador excedido (maximo: 20 caracteres).
- Numero mal formado (ex.: `2.a3`).
- Tamanho excessivo do numero (maximo: 15 digitos).
- Comentario nao fechado (ex.: `{ ...` no fim do arquivo).
- Char ou string mal formados (aspas abertas sem fechamento).

## Exemplo
Abra `examples/exemplo.emj` na interface grafica e clique em **Analisar**.
