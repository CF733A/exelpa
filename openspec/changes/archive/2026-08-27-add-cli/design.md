# Design: Console CLI

## In-memory storage

Owners entered during the session are kept in a simple slice in memory:

```go
var owners []models.Owner
```

No persistence — data is lost when the application exits. Logic will need 
to be extended only when the database change is added later (swap the 
in-memory slice for real DB calls).ope