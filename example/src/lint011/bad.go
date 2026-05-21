package lint011

func Bad(id int, enabled bool) {
	if err := load().Where("id = ?", id).First().Error; err != nil && // want `LINT-011: if header must be on a single line`
		enabled {
		return
	}

	if enabled {
		return
	} else if err := load().Where("id = ?", id).First().Error; err != nil && // want `LINT-011: if header must be on a single line`
		enabled {
		return
	}

	if enabled {
		return
	}
}

type query struct {
	Error error
}

func load() query {
	return query{}
}

func (q query) Where(_ string, _ int) query {
	return q
}

func (q query) First() query {
	return q
}
