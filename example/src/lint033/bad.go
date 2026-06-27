package lint033

func Bad() {
	RelintFictitiousRule := true // want `LINT-033: fictitious identifier "RelintFictitiousRule" must not be used`
	_ = RelintFictitiousRule     // want `LINT-033: fictitious identifier "RelintFictitiousRule" must not be used`
}
