# Valid D2 fences

A backtick fence may include additional info-string fields.

```d2 title="request flow"
direction: right
client: Client
server: Server
client -> server: Request
```

Other fenced languages are ignored:

```go
fmt.Println("not D2")
```

D2 matching is case-insensitive, and CommonMark tilde fences are supported:

~~~D2
users -> api -> database
~~~
