package zabbix

import (
	"encoding/json"
	"errors"
	"testing"
)

func TestMapElementTargets(t *testing.T) {
	t.Parallel()
	const want = `[{"name":"Access","width":800,"height":600,"selements":[
		{"elementtype":0,"elements":[{"hostid":"9007199254740993"}],"iconid_off":"1","selementid":"host","tags":[]},
		{"elementtype":1,"elements":[{"sysmapid":"22"}],"iconid_off":"2"},
		{"elementtype":2,"elements":[{"triggerid":"7"},{"triggerid":"9"}],"iconid_off":"3"},
		{"elementtype":3,"elements":[{"groupid":"5"}],"iconid_off":"4"},
		{"elementtype":4,"iconid_off":"5","selementid":"icon","urls":[],"x":0}
	],"links":[{"selementid1":"host","selementid2":"icon"}]}]`
	for _, version := range []Version{Version74, Version80} {
		client := versionedQueryFixture(t, version, "map.create", want, `{"sysmapids":["31"]}`)
		receipt, err := client.Map().Create(t.Context(), MapCreateParams{
			Name: "Access", Width: 800, Height: 600,
			Selements: []MapElementInput{
				{Target: HostRef{HostID: "9007199254740993"}, IconIDOff: "1", SelementID: new(MapElementID("host")), Tags: []MapElementTagInput{}},
				{Target: &MapRef{SysmapID: "22"}, IconIDOff: "2"},
				{Target: MapTriggers{{TriggerID: "7"}, {TriggerID: "9"}}, IconIDOff: "3"},
				{Target: HostGroupRef{GroupID: "5"}, IconIDOff: "4"},
				{Target: MapImage{}, IconIDOff: "5", SelementID: new(MapElementID("icon")), X: new(0), URLs: []MapElementURLInput{}},
			},
			Links: []MapLinkInput{{SelementID1: "host", SelementID2: "icon"}},
		})
		if err != nil || receipt.Len() != 1 {
			t.Fatalf("%s map.create: %v", version, err)
		}
	}
}

func TestMapTargetRejectsAmbiguousWrites(t *testing.T) {
	t.Parallel()
	type embedded struct{ HostRef }
	client, calls := mockServer(t, func(rpcRequest) (any, *APIError) { return nil, nil })
	for _, target := range []MapElementTarget{nil, (*MapImage)(nil), (*HostGroupRef)(nil), embedded{HostRef{"1"}},
		HostRef{HostID: "x"}, HostGroupRef{}, MapRef{SysmapID: "0"}, MapTriggers{}, MapTriggers{{TriggerID: "1"}, {TriggerID: "bad"}},
	} {
		element := MapElementInput{Target: target, IconIDOff: "1"}
		if _, err := json.Marshal(element); err == nil {
			t.Errorf("encoded invalid %T", target)
		}
		_, err := client.Map().Update(t.Context(), MapUpdateParams{SysmapID: "5", Selements: []MapElementInput{element}})
		assertQueryError(t, err, "map.update", ErrorKindInvalidParams)
	}
	if len(*calls) != 0 {
		t.Fatal("invalid map reached transport")
	}
}

func TestMapWriteLimits(t *testing.T) {
	t.Parallel()
	for _, p := range []writeParams{
		MapLinkInput{SelementID1: "left", SelementID2: "right", LinkTriggers: []MapLinkTriggerInput{{}}},
		MapElementInput{Target: MapImage{}, IconIDOff: "bad"},
		MapElementInput{Target: HostRef{HostID: "1"}, IconIDOff: "2", Tags: []MapElementTagInput{{}}},
		MapElementInput{Target: MapImage{}, IconIDOff: "1", URLs: []MapElementURLInput{{}}},
		MapShapeInput{Type: 2}, MapShapeUpdateInput{FontSize: new(251)},
		MapLineInput{LineWidth: new(-1)}, MapLineUpdateInput{LineType: new(4)},
		MapUserInput{UserID: "4", Permission: PermissionDeny}, MapUserGroupInput{UsrGrpID: "3", Permission: 1},
		MapUpdateParams{SysmapID: "2", Selements: []MapElementInput{}, Links: []MapLinkInput{{SelementID1: "a", SelementID2: "b"}}},
		MapCreateParams{Name: "dup", Width: 80, Height: 80, Selements: []MapElementInput{{Target: MapImage{}, IconIDOff: "1", SelementID: new(MapElementID("a"))}, {Target: MapImage{}, IconIDOff: "1", SelementID: new(MapElementID("a"))}}},
		IconMapUpdateParams{IconMapID: "2", DefaultIconID: new(ImageID("-1"))},
	} {
		if _, ok := errors.AsType[ValidationError](p.validate()); !ok {
			t.Errorf("invalid %T was accepted", p)
		}
	}
	client := queryFixtureClient(t, "map.update", `[{"sysmapid":"5","selements":[],"links":[],"lines":[{"line_width":0}],"shapes":[{"type":0,"border_width":0}]}]`, `{"sysmapids":["5"]}`)
	_, err := client.Map().Update(t.Context(), MapUpdateParams{SysmapID: "5", Selements: []MapElementInput{}, Links: []MapLinkInput{},
		Lines: []MapLineUpdateInput{{LineWidth: new(0)}}, Shapes: []MapShapeUpdateInput{{Type: new(0), BorderWidth: new(0)}}})
	if err != nil {
		t.Fatal(err)
	}
}
