package pubsubalerts

import (
	"testing"

	helper "infra/monitoring/analyzer/test"
)

func TestHandleBuild(t *testing.T) {
	b := &BuildHandler{Store: inMemStore}

	err := b.HandleBuild(nil)
	if err == nil {
		t.Errorf("Should return an error on nil build.")
	}

	bf := helper.NewBuilderFaker("fake.master", "fake.builder").
		Build(0).Times(0, 1).IncludeChanges("http://repo", "refs/heads/master@{#291569}").
		Step("fake_step").Results(2).BuildFaker.
		Step("other step").Results(2).BuilderFaker

	for _, build := range bf.Builds {
		err := b.HandleBuild(build)
		if err != nil {
			t.Errorf("Error handling build: %v", err)
		}
	}

	for sig, alert := range inMemStore.storedAlerts {
		t.Errorf("%s: %v", sig, alert)
	}

}
