package composite

import (
	"encoding/json"
	"fmt"

	"detector/internal/inspector/domain"
)

type inspectorConfigJSON struct {
	Inspectors map[string]factoryConfigJSON `json:"inspectors"`
}

type factoryConfigJSON struct {
	FactoryKey string `json:"factory_key"`
	Config     string `json:"config"`
}

type InspectorFactory struct {
}

func (c *InspectorFactory) Marshal(registry *inspector.FactoryRegistry, object inspector.Inspector) (inspector.SerializedConfig, error) {
	obj, ok := object.(*Inspector)
	if !ok {
		return nil, fmt.Errorf("composite inspector factory: invalid object of type %T", object)
	}
	configJSON := inspectorConfigJSON{
		Inspectors: make(map[string]factoryConfigJSON),
	}

	for name, instance := range obj.config.Inspectors {
		factoryKey, err := registry.Find(instance)
		if err != nil {
			return nil, fmt.Errorf("composite inspector factory: could not find factory key for type %T", instance)
		}
		factory, err := registry.Get(factoryKey)
		if err != nil {
			return nil, fmt.Errorf("composite inspector factory: could not find factory for key %s", factoryKey)
		}
		marshal, err := factory.Marshal(registry, instance)
		if err != nil {
			return nil, fmt.Errorf("composite inspector factory: could not marshal inspector of type %T", instance)
		}
		configJSON.Inspectors[name] = factoryConfigJSON{
			FactoryKey: string(factoryKey),
			Config:     string(marshal),
		}
	}

	marshal, err := json.Marshal(configJSON)
	if err != nil {
		return nil, fmt.Errorf("ping inspector factory: failed to marshal config: %w", err)
	}

	return marshal, nil
}

func (c *InspectorFactory) Unmarshal(registry *inspector.FactoryRegistry, data inspector.SerializedConfig) (inspector.Inspector, error) {
	var configJSON inspectorConfigJSON
	err := json.Unmarshal(data, &configJSON)
	if err != nil {
		return nil, fmt.Errorf("composite inspector factory: failed to unmarshal config: %w", err)
	}
	config := InspectorConfig{
		Inspectors: make(map[string]inspector.Inspector),
	}

	for name, fcJSON := range configJSON.Inspectors {
		factory, err := registry.Get(inspector.FactoryKey(fcJSON.FactoryKey))
		if err != nil {
			return nil, fmt.Errorf("composite inspector factory: could not find factory for key %s: %w", fcJSON.FactoryKey, err)
		}
		instance, err := factory.Unmarshal(registry, []byte(fcJSON.Config))
		if err != nil {
			return nil, fmt.Errorf("composite inspector factory: could not unmarshal config: %w", err)
		}
		config.Inspectors[name] = instance
	}

	if err := config.Validate(); err != nil {
		return nil, fmt.Errorf("composite inspector factory: %w", err)
	}
	return NewInspector(config), nil
}
