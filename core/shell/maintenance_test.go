package shell

import (
	"testing"
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

func TestDuplicateUserEntry(t *testing.T) {
	mustID := func(hex string) primitive.ObjectID {
		id, err := primitive.ObjectIDFromHex(hex)
		if err != nil {
			t.Fatalf("bad test ObjectID %q: %v", hex, err)
		}
		return id
	}

	cases := []struct {
		name      string
		index     int
		id        primitive.ObjectID
		username  string
		slug      string
		created   time.Time
		validated bool
		swords    int
		level     int
		want      string
	}{
		{
			name:      "validated user with slug",
			index:     0,
			id:        mustID("5a1b2c3d4e5f60718293a4b5"),
			username:  "Ana Maria",
			slug:      "ana-maria",
			created:   time.Date(2019, time.March, 4, 15, 30, 0, 0, time.UTC),
			validated: true,
			swords:    120,
			level:     7,
			want: "0) 5a1b2c3d4e5f60718293a4b5::Ana Maria (ana-maria) \n" +
				" Created: 2019-03-04 15:30:00 +0000 UTC\n" +
				" Validated: true\n" +
				" Swords: 120\n" +
				" Level: 7\n" +
				"--------\n",
		},
		{
			name:      "unvalidated user with empty slug",
			index:     1,
			id:        mustID("000000000000000000000001"),
			username:  "ana",
			slug:      "",
			created:   time.Date(2021, time.December, 31, 23, 59, 59, 0, time.UTC),
			validated: false,
			swords:    3,
			level:     1,
			want: "1) 000000000000000000000001::ana () \n" +
				" Created: 2021-12-31 23:59:59 +0000 UTC\n" +
				" Validated: false\n" +
				" Swords: 3\n" +
				" Level: 1\n" +
				"--------\n",
		},
		{
			name:      "double-digit index and zero gaming",
			index:     12,
			id:        mustID("ffffffffffffffffffffffff"),
			username:  "zed",
			slug:      "zed",
			created:   time.Date(2015, time.January, 2, 3, 4, 5, 0, time.UTC),
			validated: true,
			swords:    0,
			level:     0,
			want: "12) ffffffffffffffffffffffff::zed (zed) \n" +
				" Created: 2015-01-02 03:04:05 +0000 UTC\n" +
				" Validated: true\n" +
				" Swords: 0\n" +
				" Level: 0\n" +
				"--------\n",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := duplicateUserEntry(tc.index, tc.id, tc.username, tc.slug, tc.created, tc.validated, tc.swords, tc.level)
			if got != tc.want {
				t.Errorf("duplicateUserEntry() text differs\nexpected:\n%q\nactual:\n%q", tc.want, got)
			}
		})
	}
}
