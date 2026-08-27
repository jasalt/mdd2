# D2 with an embedded Markdown code block

The outer Markdown fence uses four backticks so the D2 source can contain a
three-backtick Markdown source block.

````d2
markdown: |md
# Example source

```go
fmt.Println("inside Markdown")
```
|
source -> markdown: renders
````

A five-backtick D2 fence is also recognized:

`````d2
left -> right
`````
