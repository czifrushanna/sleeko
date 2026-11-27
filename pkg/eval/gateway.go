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
	"sync"
	"time"
)

// DefaultGatewayCheckInterval is how often a run checks the LLM gateway
// while it waits for it.
const DefaultGatewayCheckInterval = time.Minute

// gatewayGate holds new attempts back while the LLM gateway is unreachable
// (off the network, the VPN session expired), so an outage pauses the run
// instead of turning every remaining attempt into a harness error. One
// goroutine checks the gateway; the attempts wait for it.
type gatewayGate struct {
	mu   sync.Mutex
	down bool
	// back is closed when the gateway answers again; nil while no one
	// checks.
	back chan struct{}
}

// gatewayDown marks the gateway unreachable: the next attempts wait, when
// there is a GatewayCheck to tell when it answers again.
func (r *Runner) gatewayDown() {
	r.gate.mu.Lock()
	r.gate.down = true
	r.gate.mu.Unlock()
}

// waitForGateway returns at once while the gateway is not marked down, and
// otherwise when it answers again, or when ctx ends.
func (r *Runner) waitForGateway(ctx context.Context) error {
	if r.GatewayCheck == nil {
		return nil
	}
	r.gate.mu.Lock()
	if !r.gate.down {
		r.gate.mu.Unlock()
		return nil
	}
	if r.gate.back == nil {
		r.gate.back = make(chan struct{})
		go r.checkGateway(ctx, r.gate.back)
	}
	back := r.gate.back
	r.gate.mu.Unlock()
	select {
	case <-back:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// checkGateway checks the gateway every GatewayCheckInterval until it
// answers, then lets the waiting attempts go on.
func (r *Runner) checkGateway(ctx context.Context, back chan struct{}) {
	interval := r.GatewayCheckInterval
	if interval <= 0 {
		interval = DefaultGatewayCheckInterval
	}
	start := r.now()
	r.logf("LLM gateway unreachable: no new attempt until it answers (checking every %s)", interval)
	for {
		err := r.GatewayCheck(ctx)
		if err == nil {
			r.gate.mu.Lock()
			r.gate.down = false
			r.gate.back = nil
			r.gate.mu.Unlock()
			close(back)
			r.logf("LLM gateway answers again after %s: carrying on", r.now().Sub(start).Round(time.Second))
			return
		}
		select {
		case <-time.After(interval):
		case <-ctx.Done():
			return
		}
	}
}
