package workflow

type Context struct{}

type Future interface {
	Get(Context, any) error
}

func ExecuteActivity(Context, any, ...any) Future {
	return nil
}
