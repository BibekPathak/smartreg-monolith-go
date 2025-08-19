# Resources

This package can read various files(resources) and provide them wherever needed.

This uses the [embed](https://pkg.go.dev/embed) library from golang's stdlib to include files of certain types into the binary.

## Example

```go
import "embed"

//go:embed *.yml *.json
//          ^^^^^^^^^^^ -----> includes all the files that match above patterns into the binary
var resourcesFS embed.FS

// you can access the resources embedded using `resourcesFS`
configYAML, err := resourcesFS.ReadFile("config.yaml")
if err != nil {
    // ....
}
```