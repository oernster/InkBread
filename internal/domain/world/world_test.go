package world

import (
	"slices"
	"testing"
)

// FR-035: customs by their class, by their country and through the year.
func TestCustoms(t *testing.T) {
	t.Parallel()
	of := Customs{{ID: "late", Class: "feast", Day: 1224, Lands: []string{"Serbia", "Croatia"}}, {ID: "early", Class: "feast", Day: 106, Lands: []string{"Mexico"}}, {ID: "welcome", Class: "welcome", Lands: []string{"Serbia"}}}
	if of.One("early") != of[1] || of.One("none") != nil {
		t.Error("a custom is not found by its ID")
	}
	if len(of.Of("feast")) != 2 || len(of.In("Serbia")) != 2 || len(of.In("Peru")) != 0 {
		t.Error("the customs are not counted")
	}
	if year := of.Through(); len(year) != 2 || year[0].ID != "early" {
		t.Errorf("the year has %d customs", len(year))
	}
	if got := of.Lands(); !slices.Equal(got, []string{"Croatia", "Mexico", "Serbia"}) {
		t.Errorf("they are told of in %v", got)
	}
}

// FR-034: protected names by their status and how many countries have one.
func TestNames(t *testing.T) {
	t.Parallel()
	of := Names{{Name: "a", Status: Registered, Lands: []string{"IT"}}, {Name: "b", Status: "applied", Lands: []string{"IT", "FR"}}}
	if len(of.Of(Registered)) != 1 || of.Lands() != 2 {
		t.Errorf("%d registered in %d countries", len(of.Of(Registered)), of.Lands())
	}
}
