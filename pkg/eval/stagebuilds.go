// Copyright Project Harbor Authors
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//    http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package eval

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/czifrushanna/sleeko/pkg/pipeline"
)

// stageBuilds builds the candidates of one attempt's build stage as
// production would: with the item's platform, target and build arguments,
// the harness's build limit, but in a context of placeholders for the
// project's files (pipeline.Placeholders) and without its .dockerignore.
// The image is removed at once: the attempt measures C built for real.
type stageBuilds struct {
	r   *Runner
	it  Item
	rep int
	n   int
}

// Build builds one candidate: nil when it built, a *pipeline.BuildFailed
// with the build's log when it did not, or without one when it took too
// long; any other error (the machine broke the build) the stage cannot
// count against the candidate.
func (b *stageBuilds) Build(ctx context.Context, dockerfile string) error {
	n := b.n
	b.n++
	dir := filepath.Join(b.r.WorkDir, "candidates", b.it.ID, sanitizeTag(b.r.Pipeline), fmt.Sprint(b.rep), fmt.Sprintf("build-%d", n))
	// A resumed attempt builds its rounds again from scratch.
	if err := os.RemoveAll(dir); err != nil {
		return err
	}
	contextDir := filepath.Join(dir, "context")
	if err := pipeline.WritePlaceholderContext(contextDir, dockerfile); err != nil {
		return fmt.Errorf("placeholder context: %w", err)
	}
	file := filepath.Join(dir, "Dockerfile")
	if err := os.WriteFile(file, []byte(dockerfile), 0o644); err != nil {
		return fmt.Errorf("write candidate: %w", err)
	}
	spec := b.r.spec(b.it, "", file, "c-"+sanitizeTag(b.r.Pipeline), fmt.Sprintf("%d-b%d", b.rep, n))
	spec.ContextDir = contextDir
	img, err := b.r.build(ctx, spec)
	var be *BuildError
	var timeout buildTimeout
	switch {
	case err == nil:
		b.r.remove(img)
		return nil
	case machineFailure(err):
		return err
	case errors.As(err, &be):
		// The whole log, next to the candidate, for looking into a failure
		// (the record keeps what the model was shown).
		if werr := os.WriteFile(filepath.Join(dir, "build.log"), []byte(be.Log), 0o644); werr != nil {
			b.r.logf("%s: save build log: %v", b.it.ID, werr)
		}
		return &pipeline.BuildFailed{Log: be.Log, Reason: err.Error()}
	case errors.As(err, &timeout):
		return &pipeline.BuildFailed{Reason: err.Error()}
	default:
		return err
	}
}
