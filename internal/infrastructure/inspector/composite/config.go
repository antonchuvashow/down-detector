package composite

import (
	"detector/internal/inspector/domain"
	"fmt"
	"strings"
)

type ExtraInfoVisitor interface {
	inspector.ExtraInfoVisitor
	VisitCompositeExtra(ExtraInspectionInfo, inspector.Result) error
}

type ExtraInspectionInfo struct {
	Results map[string]inspector.Result
	Config  InspectorConfig
}

func (e ExtraInspectionInfo) Accept(visitor inspector.ExtraInfoVisitor, result inspector.Result) error {
	switch t := visitor.(type) {
	case ExtraInfoVisitor:
		err := t.VisitCompositeExtra(e, result)
		if err != nil {
			return err
		}
		return nil
	default:
		return inspector.ErrVisitorNotFound
	}
}

type InspectorConfig struct {
	Inspectors map[string]inspector.Inspector
}

func (c InspectorConfig) Validate() error {
	if len(c.Inspectors) == 0 {
		return fmt.Errorf("composite must contain at least one inspector")
	}
	for name, child := range c.Inspectors {
		if strings.TrimSpace(name) == "" || child == nil {
			return fmt.Errorf("composite inspectors must have a name and an instance")
		}
	}
	return nil
}
