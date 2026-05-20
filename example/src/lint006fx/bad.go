package lint006fx

type fakeFX struct{}

func (fakeFX) Provide(...any) {}

var fx fakeFX

func init() {
	fx.Provide(LoadConfig)
}

func LoadConfig() (string, int, bool, error) { return "", 0, false, nil } // ok - used in fx.Provide

func ParseConfig() (string, int, bool, error) { // want `LINT-006: function "ParseConfig" has 4 return values, consider using a ParseConfigResult struct`
	return "", 0, false, nil
}
