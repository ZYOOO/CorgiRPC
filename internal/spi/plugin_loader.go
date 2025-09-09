package spi

import (
	"errors"
	"plugin"
)

// PluginLoader handles dynamic plugin loading
type PluginLoader struct {
	plugins map[string]*plugin.Plugin
}

// NewPluginLoader creates a new plugin loader
func NewPluginLoader() *PluginLoader {
	return &PluginLoader{
		plugins: make(map[string]*plugin.Plugin),
	}
}

// LoadPlugin loads a plugin from the given path
func (p *PluginLoader) LoadPlugin(name, path string) error {
	plug, err := plugin.Open(path)
	if err != nil {
		return err
	}
	
	p.plugins[name] = plug
	return nil
}

// GetPlugin retrieves a loaded plugin
func (p *PluginLoader) GetPlugin(name string) (*plugin.Plugin, error) {
	plug, ok := p.plugins[name]
	if !ok {
		return nil, errors.New("plugin not found: " + name)
	}
	return plug, nil
}

// GetSymbol gets a symbol from a plugin
func (p *PluginLoader) GetSymbol(pluginName, symbolName string) (plugin.Symbol, error) {
	plug, err := p.GetPlugin(pluginName)
	if err != nil {
		return nil, err
	}
	
	return plug.Lookup(symbolName)
}