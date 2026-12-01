package store

import (
	"context"
	"reflect"
	"testing"

	"github.com/drtyrsa/lbstatz/internal/listenbrainz"
)

func TestNewOnlyUsesRankingIdentity(t *testing.T) {
	s := seed(t)
	ctx := context.Background()
	if _, err := s.UpsertListens(ctx, []listenbrainz.Listen{
		mk(base+9, "old", "BJöRK", "ARMY OF ME", "POST", "", "", ""),
		mk(base+80, "alias", "radioHEAD", "Alias", "Reissue", "", recKP, albOK),
		mk(base+90, "cover", "Guest", "Army of Me", "Post", "", "", ""),
	}); err != nil {
		t.Fatal(err)
	}
	filter := Filter{From: base + 30, NewOnly: true}

	for _, tc := range []struct {
		entity Entity
		want   map[string]int64
	}{
		{Artists, map[string]int64{"Guest": 1}},
		{Albums, map[string]int64{"Kid A": 3, "Post": 1}},
		{Tracks, map[string]int64{"No Surprises": 1, "Idioteque": 3, "Army of Me": 1}},
	} {
		rows, err := s.Top(ctx, tc.entity, filter, 0)
		if err != nil {
			t.Fatal(err)
		}
		got := make(map[string]int64)
		for _, row := range rows {
			got[row.Name] = row.Count
		}
		if !reflect.DeepEqual(got, tc.want) {
			t.Errorf("top %v = %v, want %v", tc.entity, got, tc.want)
		}
	}

	filter.To = base + 90
	rows, err := s.Listens(ctx, filter, 0)
	if err != nil {
		t.Fatal(err)
	}
	var times []int64
	for _, row := range rows {
		times = append(times, row.ListenedAt)
	}
	if want := []int64{base + 60, base + 50, base + 40, base + 30}; !reflect.DeepEqual(times, want) {
		t.Errorf("listens = %v, want %v", times, want)
	}

	// This release name appears only in the window, but the recording was heard earlier.
	filter.Album = "Reissue"
	if rows, err := s.Listens(ctx, filter, 1); err != nil || len(rows) != 0 {
		t.Errorf("listens on reissue = %+v, %v, want none", rows, err)
	}
}

func TestNewOnlyMetadata(t *testing.T) {
	s := seed(t)
	enrich(t, s)
	ctx := context.Background()
	if _, err := s.UpsertListens(ctx, []listenbrainz.Listen{
		mk(base+40, "guest", "Björk", "Guest Track", "Kid A", bjrk, "", albKA),
	}); err != nil {
		t.Fatal(err)
	}
	if err := s.SaveArtists(ctx, []string{bjrk}, map[string]listenbrainz.ArtistMeta{
		bjrk: {MBID: bjrk, Name: "Björk"},
	}); err != nil {
		t.Fatal(err)
	}
	if err := s.SaveCountries(ctx, []string{bjrk}, map[string]string{bjrk: "IS"}); err != nil {
		t.Fatal(err)
	}
	filter := Filter{From: base + 30, NewOnly: true, Album: "Kid A"}
	rows, cov, err := s.TopCountries(ctx, filter, 1)
	if err != nil || len(rows) != 1 || rows[0].Code != "IS" || rows[0].Count != 1 {
		t.Fatalf("countries = %+v, %v, want IS with one listen", rows, err)
	}
	if cov != (Coverage{Total: 4, Covered: 4}) {
		t.Errorf("country coverage = %+v, want 4 of 4", cov)
	}
	rows, _, err = s.TopGenres(ctx, filter, 1, 0)
	if err != nil || len(rows) != 1 || rows[0].Name != "alternative rock" || rows[0].Count != 3 {
		t.Fatalf("genres = %+v, %v, want alternative rock with three listens", rows, err)
	}
	// At ten votes, earlier plays of Karma Police fall back to alternative rock too.
	rows, cov, err = s.TopGenres(ctx, filter, 10, 0)
	if err != nil || len(rows) != 0 || cov != (Coverage{Total: 4, Covered: 3}) {
		t.Errorf("genres at ten votes = %+v, coverage %+v, %v, want no rows and 3 of 4 covered", rows, cov, err)
	}
}
