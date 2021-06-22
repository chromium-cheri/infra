// Copyright 2021 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package plan provides struts and functionality to use plans and actions.
package plan

import (
	"context"
	"fmt"
	"log"

	"go.chromium.org/luci/common/errors"

	"infra/cros/recovery/internal/plan/execs"
)

// Plan describes a recovery plan, including the verification actions used to determine success.
type Plan struct {
	// Unique name.
	// Can be used only predefined names of plans.
	Name string
	// List of verifiers used to determine success.
	Verifiers []*Action
	// If set true then the plan is allowed to fail without affecting the final result.
	AllowFail bool
}

// Error to request run start-over all verifiers.
// Requested side has to clean cache by itself before request start-over.
var startOver = errors.Reason("request to start over").Err()

// Run runs the recovery plan.
func (p *Plan) Run(ctx context.Context, args *execs.RunArgs) error {
	log.Printf("Plan %q: started.\n%s", p.Name, p.Print())
	c := newRunCache()
	defer c.close()
	for {
		if err := p.runVerifiers(ctx, c, args); err != nil {
			if err == startOver {
				continue
			}
			return errors.Annotate(err, "run plan %q", p.Name).Err()
		}
		break
	}
	log.Printf("Plan %q: finished successfully.", p.Name)
	return nil
}

func (p *Plan) runVerifiers(ctx context.Context, c *runCache, args *execs.RunArgs) error {
	for i, v := range p.Verifiers {
		if r, ok := c.getActionError(v); ok {
			if r == nil {
				log.Printf("Verifier %q: pass (cached).", v.Name)
				continue
			} else if v.AllowFail {
				log.Printf("Verifier %q: fail (cached). Error: %s", v.Name, r)
				if i == len(p.Verifiers)-1 {
					log.Printf("Ignore error as verifier %q is allowed to fail.", v.Name)
				} else {
					log.Printf("Continue to next verifier as %q is allowed to fail.", v.Name)
				}
				continue
			}
			return errors.Annotate(r, "run verifier %q: fail (cached)", v.Name).Err()
		}
		if err := v.run(ctx, c, args); err != nil {
			if err == startOver {
				log.Printf("Verifier %q: start over.", v.Name)
				return err
			}
			if v.AllowFail {
				log.Printf("Verifier %q: fail. Error: %s", v.Name, err)
				if i == len(p.Verifiers)-1 {
					log.Printf("Ignore error as verifier %q is allowed to fail.", v.Name)
				} else {
					log.Printf("Continue to next verifier as %q is allowed to fail.", v.Name)
				}
			} else {
				return errors.Annotate(err, "run verifier %q", v.Name).Err()
			}
		} else {
			// TODO(otabek@): Add logic to reset cache if recovery actions used during running.
			log.Printf("Verifier %q: finished successfully.", v.Name)
		}
	}
	return nil
}

// Print prints the plan with verifiers.
func (p *Plan) Print() string {
	r := fmt.Sprintf("Plan %q, AllowFail: %v ", p.Name, p.AllowFail)
	if len(p.Verifiers) > 0 {
		prefix := "\n "
		r += fmt.Sprintf("%sVerifiers:", prefix)
		for i, a := range p.Verifiers {
			r += fmt.Sprintf("%s %d: %s", prefix, i, a.print(prefix+"  "))
		}
	} else {
		r += "\n No verifiers"
	}
	return r
}
