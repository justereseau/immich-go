package upload

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/simulot/immich-go/app"
	"github.com/simulot/immich-go/internal/assets"
	"github.com/simulot/immich-go/internal/fileevent"
	"golang.org/x/sync/errgroup"
)

func (uc *UpCmd) runNoUI(ctx context.Context, app *app.Application) error {
	ctx, cancel := context.WithCancelCause(ctx)
	lock := sync.RWMutex{}
	defer cancel(nil)

	// Without the UI, send the log to stdout too (it's still written to the log file)
	app.FileProcessor().Logger().SetLogger(app.Log().SetLogWriter(os.Stdout))
	defer app.FileProcessor().Logger().SetLogger(app.Log().SetLogWriter(nil))

	var preparationDone atomic.Bool

	stopProgress := make(chan any)
	var maxImmich, currImmich int

	immichUpdate := func(value, total int) {
		lock.Lock()
		currImmich, maxImmich = value, total
		lock.Unlock()
	}

	progressString := func() string {
		counts := app.FileProcessor().Logger().GetCounts()
		lock.Lock()
		immichPct := 0
		if maxImmich > 0 {
			immichPct = 100 * currImmich / maxImmich
		} else {
			immichPct = 100
		}
		lock.Unlock()

		// A full line, not a "\r" status line: the log is interleaved on stdout
		return fmt.Sprintf("--- progress: Immich read %d%%, assets found: %d, uploaded: %d, upload errors: %d", immichPct, app.FileProcessor().Logger().TotalAssets(), counts[fileevent.ProcessedUploadSuccess], counts[fileevent.ErrorServerError])
	}
	uiGrp := errgroup.Group{}

	uiGrp.Go(func() error {
		ticker := time.NewTicker(10 * time.Second)
		defer func() {
			ticker.Stop()
			fmt.Println(progressString())
		}()
		for {
			select {
			case <-stopProgress:
				return nil
			case <-ctx.Done():
				return ctx.Err()
			case <-ticker.C:
				fmt.Println(progressString())
			}
		}
	})

	uiGrp.Go(func() error {
		processGrp := errgroup.Group{}
		var groupChan chan *assets.Group
		var err error

		processGrp.Go(func() error {
			// Get immich asset
			err := uc.getImmichAssets(ctx, immichUpdate)
			if err != nil {
				cancel(err)
			}
			return err
		})
		processGrp.Go(func() error {
			return uc.getImmichAlbums(ctx)
		})
		processGrp.Go(func() error {
			// Run Prepare
			groupChan = uc.adapter.Browse(ctx)
			return err
		})
		err = processGrp.Wait()
		if err != nil {
			err := context.Cause(ctx)
			if err != nil {
				cancel(err)
				return err
			}
		}
		preparationDone.Store(true)
		err = uc.uploadLoop(ctx, groupChan)
		if err != nil {
			cancel(err)
		}

		counts := app.FileProcessor().Logger().GetCounts()
		messages := strings.Builder{}
		if counts[fileevent.ErrorUploadFailed]+counts[fileevent.ErrorServerError]+counts[fileevent.ErrorFileAccess]+counts[fileevent.ErrorIncomplete] > 0 {
			messages.WriteString("Some errors have occurred. Look at the log file for details\n")
		}

		if messages.Len() > 0 {
			cancel(errors.New(messages.String()))
		}
		err = errors.Join(err, uc.finishing(ctx))
		close(stopProgress)
		return err
	})

	err := uiGrp.Wait()
	if err != nil {
		err = context.Cause(ctx)
	}
	return err
}
