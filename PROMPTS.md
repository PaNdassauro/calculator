# Session Prompts

## Other AI Tooling

I used Claude as a reviewer between commits ("review the repo") and to adapt my existing design system into `DESIGN.md`. Its review findings became prompts 9, 12, 14, and 15.

All prompts sent during this session, in chronological order:

## Prompt 1

```text
Craque, new project.
We gonna do a simple calculator, basic design, lets make it work first.
Do it on React Typescript.
For the Backend we gonna go with Go.

Lets start with this later we gonna do an REST API and set it all up via Docker

The operations on the calculator we gonna start with are the 4 basic ones (Addition, Subtraction, Multiplication, Division) and Exponentiation, Square Root, Percentage.
```

## Prompt 2

```text
Remember make it the frontend call the backend for the calculations. 
No calculations must be done on the front
```

## Prompt 3

```text
Put it on the DESIGN.md terms.
```

## Prompt 4

```text
just show the calculating... state when the answer takes above 150 ms.
```

## Prompt 5

```text
also add a history on the right side as a collapsible, 20 steps history
```

## Prompt 6

```text
for some results the calculator is getting smaller or bigger keep the calculator and numbers always the same size.
```

## Prompt 7

```text
alright commit it and send it to git in a new repo.
```

## Prompt 8

```text
Now the backend,
we gonna treat invalid inputs, and edge cases like division.
separate in diferent errors, do not treat all as the same, and make friendly error messages.
```

## Prompt 9

```text
Also the backend working as REST API must be returning as JSON format the results.
The error feedback is not accurate (-8) ^ 0.5 answers "invalid number". The input is valid; the result is not real.
put it all ERROR: (explain it)
```

## Prompt 10

```text
Alright commit n push again
```

## Prompt 11

```text
Ok, lets now expose the API.
and do the API Docs. do it on cUrl
Allow: Post
```

## Prompt 12

```text
Change the percentage logic,
200 + 10% = 220
not 200.1
```

## Prompt 13

```text
commit it n push
```

## Prompt 14

```text
Fix the failed to fetch errors, change to ERROR: friendly errors.
```

## Prompt 15

```text
In the Read.ME we must do an Design decisions and assumptions.
Also in go.mod go to 1.22
add @vitest/coverage-v8 test:coverage and the read me numbers about it.
```

## Prompt 16

```text
Add in the read.me that this gemini.md is the global one for every project that i do on gemini.
and for the final add all the prompts we ve had in this session to PROMPTS.md
```

## Prompt 17

```text
also add in the read that in case of money value use decimal no float 64.
```

## Prompt 18

```text
Pack it all on a dockerfile easy to deploy to any machine pls.
```

## Prompt 19

```text
commit n push it all.
```

## Prompt 20

```text
Add prerequisites to README.md.
API_DOCS.md, line 68, is still wrong. It says b is "optional/ignored" for percent, but b changes the result. And sqrt with b is still silently accepted.

Also add "Other AI tooling. I used Claude as a reviewer between commits ("review the repo") and to adapt my existing design system into DESIGN.md. Its review findings became prompts 9, 12, 14 and 15." to PROMPTS.md.
```

## Prompt 21

```text
commit n push
```

## Prompt 22

```text
Add a "Known limitations / With more time" section in README.md: the large useCalculator hook, main() coverage, and open CORS by default.
```
