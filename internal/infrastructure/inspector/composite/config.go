package composite

import (
	"detector/internal/inspector/domain"
)

type ExtraInfoVisitor interface {
	inspector.ExtraInfoVisitor
	VisitCompositeExtra(*ExtraInspectionInfo) error
}

type ExtraInspectionInfo struct {
	Results map[string]inspector.Result
	Config  InspectorConfig
}

func (e *ExtraInspectionInfo) Accept(visitor inspector.ExtraInfoVisitor) error {
	switch t := visitor.(type) {
	case ExtraInfoVisitor:
		err := t.VisitCompositeExtra(e)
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
