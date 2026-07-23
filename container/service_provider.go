package container

// ServiceProvider registers and boots services into a Container.
// Framework modules implement this so vormia-go can wire drivers without
// hard-coding constructors in main.
type ServiceProvider interface {
	// Register binds services into the container. Called before Boot.
	Register(c *Container) error
	// Boot runs after all providers have Register'd. Use for post-wiring setup.
	Boot(c *Container) error
}

// RegisterProviders runs Register on every provider, then Boot on every provider.
// Stops at the first error.
func RegisterProviders(c *Container, providers ...ServiceProvider) error {
	for _, p := range providers {
		if err := p.Register(c); err != nil {
			return err
		}
	}
	for _, p := range providers {
		if err := p.Boot(c); err != nil {
			return err
		}
	}
	return nil
}
