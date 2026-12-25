# Library cookbook

Use the official module with a pinned, reproducible version:

```sh
go get github.com/harsh-h4x/ConfigTally@v0.3.0
```

The package name is `configtally`. Its main entry points are `Compare`, `ReadPolicy`, `MergeOptions` and `Options.Validate`.

```go
package main

import (
    "encoding/json"
    "fmt"
    "os"
    "strings"

    "github.com/harsh-h4x/ConfigTally"
)

func main() {
    p, err := configtally.ReadPolicy(strings.NewReader(
        `{"version":1,"allow":["/replicas"]}`,
    ))
    if err != nil { panic(err) }

    opts, err := configtally.MergeOptions(p, configtally.Options{
        Ignore: []string{"/metadata"},
    })
    if err != nil { panic(err) }

    report, err := configtally.Compare(
        strings.NewReader(`{"replicas":2,"metadata":1}`),
        strings.NewReader(`{"replicas":3,"metadata":2}`),
        opts,
    )
    if err != nil { panic(err) }

    // Counts has no paths or values; Report may contain sensitive key names.
    if err := json.NewEncoder(os.Stdout).Encode(report.Counts()); err != nil {
        panic(err)
    }
    fmt.Println("unexpected drift:", report.HasUnexpectedChanges())
}
```

Expected output:

```text
{"added":0,"removed":0,"modified":1,"allowed":1,"unallowed":0}
unexpected drift: false
```

The caller must supply readers, handle errors and close owned files. A malformed policy is never interpreted as an empty policy, and a failed comparison does not prove configuration equality. ConfigTally does not provide a schema validator or security certification.
