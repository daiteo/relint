package lint006

func Good() (int, error) { return 0, nil }

func AlsoGood() (int, string, error) { return 0, "", nil }

func extractCredentials() (int, string, bool, float64, byte, error) { return 0, "", false, 0, 0, nil }

func AlsoBad() (int, string, bool, error) { return 0, "", false, nil } // want `LINT-006: function "AlsoBad" has 4 return values, consider using a AlsoBadResult struct`
