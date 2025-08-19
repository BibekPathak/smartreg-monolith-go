package resources

import "embed"

//go:embed *.yml
var embeddedResources embed.FS

func GetResource(name string) ([]byte, error) {
	return embeddedResources.ReadFile(name)
}
