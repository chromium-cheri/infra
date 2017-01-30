package analyzer

import (
	"infra/monitoring/messages"
)

// GatekeeperRules implements the rule checks that gatekeeper performs
// on failures to determine if the failure should close the tree.
type GatekeeperRules struct {
	cfgs     []*messages.GatekeeperConfig
	treeCfgs map[string][]messages.TreeMasterConfig
}

// NewGatekeeperRules returns a new instance of GatekeeperRules initialized
// with cfg.
func NewGatekeeperRules(cfgs []*messages.GatekeeperConfig, treeCfgs map[string][]messages.TreeMasterConfig) *GatekeeperRules {
	for _, cfg := range cfgs {
		for master, masterCfgs := range cfg.Masters {
			if len(masterCfgs) != 1 {
				errLog.Printf("Multiple configs for master: %s", master)
			}
		}
	}
	return &GatekeeperRules{cfgs, treeCfgs}
}

func (r *GatekeeperRules) findMaster(master *messages.MasterLocation) ([]messages.MasterConfig, bool) {
	for _, cfg := range r.cfgs {
		if mcs, ok := cfg.Masters[master.String()]; ok {
			return mcs, ok
		}
	}
	return nil, false
}

func (r *GatekeeperRules) getAllowedBuilders(tree string, master *messages.MasterLocation) []string {
	allowed := []string{}

	for _, cfg := range r.treeCfgs[tree] {
		allowed = append(allowed, cfg.Masters[*master]...)
	}

	return allowed
}

// WouldCloseTree returns true if a step failure on given builder/master would
// cause it to close the tree.
func (r *GatekeeperRules) WouldCloseTree(master *messages.MasterLocation, builder, step string) bool {
	mcs, ok := r.findMaster(master)
	if !ok {
		errLog.Printf("Missing master cfg: %s", master)
		return false
	}
	mc := mcs[0]
	bc, ok := mc.Builders[builder]
	if !ok {
		bc, ok = mc.Builders["*"]
		if !ok {
			return false
		}
	}

	// TODO: Check for cfg.Categories
	for _, xstep := range bc.ExcludedSteps {
		if xstep == step {
			return false
		}
	}

	csteps := []string{}
	csteps = append(csteps, bc.ClosingSteps...)
	csteps = append(csteps, bc.ClosingOptional...)

	for _, cs := range csteps {
		if cs == "*" || cs == step {
			return true
		}
	}

	return false
}

func contains(arr []string, s string) bool {
	for _, itm := range arr {
		if itm == s {
			return true
		}
	}

	return false
}

// ExcludeBuilder returns true if a builder should be ignored.
func (r *GatekeeperRules) ExcludeBuilder(tree string, master *messages.MasterLocation, builder string) bool {
	mcs, ok := r.findMaster(master)
	if !ok {
		errLog.Printf("Can't filter unknown master %s (tree %s)", master, tree)
		return false
	}
	mc := mcs[0]

	allowedBuilders := r.getAllowedBuilders(tree, master)
	if !(contains(allowedBuilders, "*") || contains(allowedBuilders, builder)) {
		return true
	}

	for _, ebName := range mc.ExcludedBuilders {
		if ebName == "*" || ebName == builder {
			return true
		}
	}

	return false
}

// ExcludeFailure returns true if a step failure whould be ignored.
func (r *GatekeeperRules) ExcludeFailure(tree string, master *messages.MasterLocation, builder, step string) bool {
	if r.ExcludeBuilder(tree, master, builder) {
		return true
	}

	mcs, ok := r.findMaster(master)
	if !ok {
		errLog.Printf("Can't filter unknown master %s (tree %s)", master, tree)
		return false
	}
	mc := mcs[0]

	for _, ebName := range mc.ExcludedBuilders {
		if ebName == "*" || ebName == builder {
			return true
		}
	}

	// Not clear that builder_alerts even looks at the rest of these conditions
	// even though they're specified in gatekeeper.json
	for _, s := range mc.ExcludedSteps {
		if step == s {
			return true
		}
	}

	bc, ok := mc.Builders[builder]
	if !ok {
		if bc, ok = mc.Builders["*"]; !ok {
			errLog.Printf("Unknown %s builder %s", master, builder)
			return true
		}
	}

	for _, esName := range bc.ExcludedSteps {
		if esName == step || esName == "*" {
			return true
		}
	}

	return false
}

// def check_builds(master_builds, master_jsons, gatekeeper_config):

func (r *GatekeeperRules) CheckBuilds(tree string, master *messages.MasterLocation, builder, step string) bool {
	return false
}

/*
  """Given a gatekeeper configuration, see which builds have failed."""
  succeeded_builds = []
  failed_builds = []

  # Sort by buildnumber, highest first.
  sorted_builds = sorted(master_builds, key=lambda x: x[3], reverse=True)
  successful_builder_steps = defaultdict(lambda: defaultdict(set))
  current_builds_successful = True

  for build_json, master_url, builder, buildnum in sorted_builds:
    gatekeeper_sections = gatekeeper_config.get(master_url, [])
    for gatekeeper_section in gatekeeper_sections:
      section_hash = gatekeeper_ng_config.gatekeeper_section_hash(
          gatekeeper_section)

      gatekeeper = get_builder_section(
          gatekeeper_section, build_json['builderName'])
      if not gatekeeper:
        succeeded_builds.append((master_url, builder, buildnum))
        continue

      steps = build_json['steps']
      excluded_steps = set(gatekeeper.get('excluded_steps', []))
      forgiving_optional = (
          set(gatekeeper.get('forgiving_optional', [])) - excluded_steps)
      closing_optional = (
          (set(gatekeeper.get('closing_optional', [])) | forgiving_optional) -
          excluded_steps
      )
      tree_notify = set(gatekeeper.get('tree_notify', []))
      sheriff_classes = set(gatekeeper.get('sheriff_classes', []))
      status_template = gatekeeper.get(
          'status_template', gatekeeper_ng_config.DEFAULTS['status_template'])
      subject_template = gatekeeper.get(
          'subject_template', gatekeeper_ng_config.DEFAULTS[
             'subject_template'])
      finished = [s for s in steps if s.get('isFinished')]
      close_tree = gatekeeper.get('close_tree', True)
      respect_build_status = gatekeeper.get('respect_build_status', False)

      # We ignore EXCEPTION and RETRY here since those are usually
      # infrastructure-related instead of actual test errors.
      successful_steps = set(s['name'] for s in finished
                             if s.get('results', [FAILURE])[0] != FAILURE)

      successful_builder_steps[master_url][builder].update(successful_steps)

      finished_steps = set(s['name'] for s in finished)

      if '*' in forgiving_optional:
        forgiving_optional = (finished_steps - excluded_steps)
      if '*' in closing_optional:
        closing_optional = (finished_steps - excluded_steps)

      failed_steps = finished_steps - successful_steps
      unsatisfied_steps = failed_steps & closing_optional

      # Build is not yet finished, don't penalize on unstarted/unfinished steps.
      if build_json.get('results', None) is None:
        unsatisfied_steps &= finished_steps

      # If the entire build failed.
      if (not unsatisfied_steps and 'results' in build_json and
          build_json['results'] == FAILURE and respect_build_status):
        unsatisfied_steps.add('[overall build status]')

      buildbot_url = master_jsons[master_url]['project']['buildbotURL']
      project_name = master_jsons[master_url]['project']['title']

      if unsatisfied_steps:
        failed_builds.append(({'base_url': buildbot_url,
                               'build': build_json,
                               'close_tree': close_tree,
                               'forgiving_steps': forgiving_optional,
                               'project_name': project_name,
                               'sheriff_classes': sheriff_classes,
                               'subject_template': subject_template,
                               'status_template': status_template,
                               'tree_notify': tree_notify,
                               'unsatisfied': unsatisfied_steps,
                              },
                              master_url,
                              builder,
                              buildnum,
                              section_hash))
        # If there is a failing step that a newer builder hasn't succeeded on,
        # don't open the tree.
        still_failing_steps = (
            unsatisfied_steps - successful_builder_steps[master_url][builder])
        if still_failing_steps:
          logging.debug('%s failed on %s, not yet resolved.',
              ','.join(still_failing_steps),
              generate_build_url(failed_builds[-1][0]))
          current_builds_successful = False
      else:
        succeeded_builds.append((master_url, builder, buildnum))

  return (list(reversed(failed_builds)), list(reversed(succeeded_builds)),
      successful_builder_steps, current_builds_successful)
*/
