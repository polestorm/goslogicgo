# The types of slogic

<!-- Written by go test ./check -run TestTypeRulesPage -rules.update from docs/types.rules. Change that file, not this one. -->

A trial: the values, variables, operators and conditions of the simple types. The source is [types.rules](types.rules), which is easier to
read for a programmer; this page says the same in the notation of mathematics. The tests compare the source with the check of types.

Above the line stand the conditions, below it what follows from them. Γ holds the names known in this place, with their types.

| Sign | Meaning |
|---|---|
| Γ ⊢ a : T | with the names of Γ, a has the type T |
| Γ ⊢ b | with the names of Γ, the command b is right |
| (x : T) ∈ Γ | the name x is known and has the type T |
| x ∉ Γ with the index block | the name x is not declared yet in this block |
| ⇒ Γ, x : T | from here on x is known too |
| S ⇝ T | a value of type S may be put where T is expected |
| S ∼ T | the two may be compared |
| S ⊔ T = U | a value that is either S or T has the type U |

## Types

The types are text, int, decimal, bool, date, datetime, file, null, unknown.

| Group | Types |
|---|---|
| empty | null, unknown |
| number | int, decimal |
| counted | int, decimal, null, unknown |
| logical | bool, null, unknown |
| ordered | text, int, decimal, date, datetime, null, unknown |
| value | text, int, decimal, bool, date, datetime, file |
| typed | text, int, decimal, bool, date, datetime, file, unknown |

## Relations

### S fits T

```math
\begin{gathered}
S \rightsquigarrow T \quad \text{when one of these holds:} \\[1ex]
S \rightsquigarrow S \\
\text{int} \rightsquigarrow \text{decimal} \\
\text{date} \rightsquigarrow \text{datetime} \\
\text{empty} \rightsquigarrow T \\
S \rightsquigarrow \text{unknown} \\
\end{gathered}
```

### S compares with T

```math
\begin{gathered}
S \sim T \quad \text{when one of these holds:} \\[1ex]
S \sim S \\
\text{number} \sim \text{number} \\
\text{date} \sim \text{datetime} \\
\text{datetime} \sim \text{date} \\
\text{empty} \sim T \\
S \sim \text{empty} \\
\end{gathered}
```

### S or T gives U

```math
\begin{gathered}
S \sqcup T = U \quad \text{when one of these holds:} \\[1ex]
S \sqcup S = S \\
\text{int} \sqcup \text{decimal} = \text{decimal} \\
\text{decimal} \sqcup \text{int} = \text{decimal} \\
\text{date} \sqcup \text{datetime} = \text{datetime} \\
\text{datetime} \sqcup \text{date} = \text{datetime} \\
\text{empty} \sqcup T = T \\
S \sqcup \text{empty} = S \quad (S \in \text{value}) \\
\end{gathered}
```

## Rules

### Whole number

```math
\dfrac{n\text{ is Integer}}{\Gamma \vdash n : \text{int}}
```

### Decimal number

```math
\dfrac{n\text{ is Decimal}}{\Gamma \vdash n : \text{decimal}}
```

### Text

```math
\dfrac{t\text{ is Text}}{\Gamma \vdash t : \text{text}}
```

### True and false

```math
\dfrac{}{\Gamma \vdash \mathtt{true} : \text{bool} \qquad \Gamma \vdash \mathtt{false} : \text{bool}}
```

### Null

```math
\dfrac{}{\Gamma \vdash \mathtt{null} : \text{null}}
```

### Variable

```math
\dfrac{(x : T) \in \Gamma}{\Gamma \vdash x : T}
```

### Parentheses

```math
\dfrac{\Gamma \vdash a : T}{\Gamma \vdash \mathtt{(}a\mathtt{)} : T}
```

### Arithmetic

```math
\dfrac{\Gamma \vdash a : \text{number} \qquad \Gamma \vdash b : \text{number} \qquad \Gamma \vdash a : S \qquad \Gamma \vdash b : T \qquad S \sqcup T = U}{\Gamma \vdash a\ \mathtt{+}\ b : U \qquad \Gamma \vdash a\ \mathtt{-}\ b : U \qquad \Gamma \vdash a\ \mathtt{*}\ b : U}
```

### Arithmetic with empty on the left

```math
\dfrac{\Gamma \vdash a : \text{empty} \qquad \Gamma \vdash b : \text{counted}}{\Gamma \vdash a\ \mathtt{+}\ b : \text{unknown} \qquad \Gamma \vdash a\ \mathtt{-}\ b : \text{unknown} \qquad \Gamma \vdash a\ \mathtt{*}\ b : \text{unknown}}
```

### Arithmetic with empty on the right

```math
\dfrac{\Gamma \vdash a : \text{counted} \qquad \Gamma \vdash b : \text{empty}}{\Gamma \vdash a\ \mathtt{+}\ b : \text{unknown} \qquad \Gamma \vdash a\ \mathtt{-}\ b : \text{unknown} \qquad \Gamma \vdash a\ \mathtt{*}\ b : \text{unknown}}
```

### Division

```math
\dfrac{\Gamma \vdash a : \text{counted} \qquad \Gamma \vdash b : \text{counted}}{\Gamma \vdash a\ \mathtt{/}\ b : \text{decimal}}
```

### Joining texts

```math
\dfrac{\Gamma \vdash a : \text{text} \qquad \Gamma \vdash b : \text{text}}{\Gamma \vdash a\ \mathtt{+}\ b : \text{text}}
```

### Joining a text with empty

```math
\dfrac{\Gamma \vdash a : \text{text} \qquad \Gamma \vdash b : \text{empty}}{\Gamma \vdash a\ \mathtt{+}\ b : \text{text}}
```

### Joining empty with a text

```math
\dfrac{\Gamma \vdash a : \text{empty} \qquad \Gamma \vdash b : \text{text}}{\Gamma \vdash a\ \mathtt{+}\ b : \text{text}}
```

### Minus

```math
\dfrac{\Gamma \vdash a : \text{counted} \qquad \Gamma \vdash a : T}{\Gamma \vdash \mathtt{-}a : T}
```

### Equal

```math
\dfrac{\Gamma \vdash a : S \qquad \Gamma \vdash b : T \qquad S \sim T}{\Gamma \vdash a\ \mathtt{==}\ b : \text{bool} \qquad \Gamma \vdash a\ \mathtt{!=}\ b : \text{bool}}
```

### Order

```math
\dfrac{\Gamma \vdash a : \text{ordered} \qquad \Gamma \vdash b : \text{ordered} \qquad \Gamma \vdash a : S \qquad \Gamma \vdash b : T \qquad S \sim T}{\Gamma \vdash a\ \mathtt{<}\ b : \text{bool} \qquad \Gamma \vdash a\ \mathtt{<=}\ b : \text{bool} \qquad \Gamma \vdash a\ \mathtt{>}\ b : \text{bool} \qquad \Gamma \vdash a\ \mathtt{>=}\ b : \text{bool}}
```

### And, or

```math
\dfrac{\Gamma \vdash a : \text{logical} \qquad \Gamma \vdash b : \text{logical}}{\Gamma \vdash a\ \mathtt{and}\ b : \text{bool} \qquad \Gamma \vdash a\ \mathtt{or}\ b : \text{bool}}
```

### Not

```math
\dfrac{\Gamma \vdash a : \text{logical}}{\Gamma \vdash \mathtt{not}\ a : \text{bool}}
```

### Fallback

```math
\dfrac{\Gamma \vdash a : S \qquad \Gamma \vdash b : T \qquad S \sqcup T = U}{\Gamma \vdash a\ \mathtt{??}\ b : U}
```

### Choice

```math
\dfrac{\Gamma \vdash c : \text{logical} \qquad \Gamma \vdash a : S \qquad \Gamma \vdash b : T \qquad S \sqcup T = U}{\Gamma \vdash \mathtt{if}\ c\ \mathtt{\{}\ a\ \mathtt{\}}\ \mathtt{else}\ \mathtt{\{}\ b\ \mathtt{\}} : U}
```

### Let with a type

```math
\dfrac{\Gamma \vdash e : S \qquad S \rightsquigarrow T \qquad x \notin \Gamma_{\text{block}}}{\Gamma \vdash \mathtt{let}\ x\mathtt{:}\ T\ \mathtt{=}\ e\mathtt{;} \;\Rightarrow\; \Gamma,\ x : T}
```

### Let

```math
\dfrac{\Gamma \vdash e : S \qquad \Gamma \vdash e : \text{typed} \qquad x \notin \Gamma_{\text{block}}}{\Gamma \vdash \mathtt{let}\ x\ \mathtt{=}\ e\mathtt{;} \;\Rightarrow\; \Gamma,\ x : S}
```

### Assignment

```math
\dfrac{(x : T) \in \Gamma \qquad \Gamma \vdash e : S \qquad S \rightsquigarrow T}{\Gamma \vdash x\ \mathtt{=}\ e\mathtt{;}}
```

### If

```math
\dfrac{\Gamma \vdash c : \text{logical} \qquad \Gamma \vdash b}{\Gamma \vdash \mathtt{if}\ c\ b}
```

### If and else

```math
\dfrac{\Gamma \vdash c : \text{logical} \qquad \Gamma \vdash b \qquad \Gamma \vdash d}{\Gamma \vdash \mathtt{if}\ c\ b\ \mathtt{else}\ d}
```

### If and else if

```math
\dfrac{\Gamma \vdash c : \text{logical} \qquad \Gamma \vdash b \qquad \Gamma \vdash d}{\Gamma \vdash \mathtt{if}\ c\ b\ \mathtt{else}\ d}
```
