package eino

import (
	"context"
	"reflect"
	"sort"
	"testing"

	"zbot/zh/domain"
)

// The research plane derives its roster from the capability registry (15)
// and its prompt's roster section from exactly that roster. With a
// registry, the adapter's construction-time provider is NOT consulted
// (the "legacy" tool below is in it and must not be offered), and a
// capability for another plane is not offered either.
func TestResearchRosterComesFromTheRegistryAndAdvertisesWhatItOffers(t *testing.T) {
	legacy := rosterTool{"legacy"}
	chatOnly := rosterTool{"chat_only"}
	memory := rosterTool{"memory_remember"}
	builtin := rosterTool{"clock.now"}
	reg := domain.NewCapabilityRegistry()
	reg.Publish(domain.Capability{Name: "builtin", Title: "builtin", Provider: rosterProvider{[]domain.Tool{builtin}}})
	reg.Publish(domain.Capability{Name: "memory", Title: "memory (alaya)", Provider: rosterProvider{[]domain.Tool{memory}}, Descriptions: map[string]string{"memory_remember": "store a durable fact"}})
	reg.Publish(domain.Capability{Name: "chat-only", Title: "chat only", Planes: []string{domain.PlaneChat}, Provider: rosterProvider{[]domain.Tool{chatOnly}}})

	a := New(nil, nil, nil, rosterProvider{[]domain.Tool{legacy, builtin}}, nil) // the pre-registry base: includes `legacy`
	a.SetCapabilities(reg)
	kept, dropped, collided := a.inventory(context.Background(), make(chan domain.TimelineEvent, 4), runInput{})
	names := rosterNamesOf(kept)
	if !reflect.DeepEqual(names, []string{"clock.now", "memory_remember"}) {
		t.Fatalf("the research roster %v (dropped %v, collided %v) — want the registry's research plane only", names, rosterNamesOf(dropped), collided)
	}
	prompt := domain.WithRoster("persona\n"+domain.ToolRosterMarker+"\nrest", kept, reg.For(domain.PlaneResearch))
	if got := domain.RosterNames(prompt); !reflect.DeepEqual(got, []string{"clock.now", "memory_remember"}) {
		t.Fatalf("the prompt's roster %v != the offered %v", got, names)
	}
	if !rosterContains(prompt, "store a durable fact") || rosterContains(prompt, domain.ToolRosterMarker) {
		t.Fatalf("the memory capability's text or the marker is wrong:\n%s", prompt)
	}
}

type rosterTool struct{ name string }

func (n rosterTool) Def() domain.Def {
	return domain.Def{Name: n.name, Description: "the " + n.name + " tool"}
}
func (n rosterTool) Exec(context.Context, string) domain.Result {
	return domain.Result{}
}

type rosterProvider struct{ tools []domain.Tool }

func (l rosterProvider) Tools() []domain.Tool { return l.tools }

func rosterNamesOf(tools []domain.Tool) []string {
	out := make([]string, 0, len(tools))
	for _, x := range tools {
		out = append(out, x.Def().Name)
	}
	sort.Strings(out)
	return out
}

func rosterContains(s, sub string) bool {
	return len(s) >= len(sub) && (func() bool {
		for i := 0; i+len(sub) <= len(s); i++ {
			if s[i:i+len(sub)] == sub {
				return true
			}
		}
		return false
	})()
}
