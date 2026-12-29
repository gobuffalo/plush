package plush_test

import (
	"sync"
	"testing"

	"github.com/gobuffalo/plush/v5"
	"github.com/stretchr/testify/require"
)

func Test_Template_Exec_Concurrency(t *testing.T) {
	r := require.New(t)
	tmpl, err := plush.NewTemplate(``)
	r.NoError(err)

	const workers = 3
	start := make(chan struct{})
	errs := make(chan error, workers)
	var wg sync.WaitGroup
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			_, _, e := tmpl.Exec(plush.NewContext())
			errs <- e
		}()
	}
	close(start)
	wg.Wait()
	close(errs)
	for err := range errs {
		r.NoError(err)
	}
}
